package distlock

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	redis "github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func RedisInit(addr string, password string) error {
	rdb = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
	})
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("module distlock: %w", err)
	}
	return nil
}

func RedisClose() error {
	if rdb == nil {
		return errors.New("module distlock: redis client is not initialized")
	}
	if err := rdb.Close(); err != nil {
		return fmt.Errorf("module distlock: %w", err)
	}
	rdb = nil
	return nil
}

type Lock struct {
	lockname string
	token string
}

// 解锁lua脚本，参数1为锁名，参数2为token，只有当锁存在且token匹配时才会删除锁返回1，否则返回0
const unlockScript = `
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("DEL", KEYS[1])
	else
		return 0
	end
`

func NewLock(lockname string) *Lock {
	return &Lock{lockname: lockname, token: generateToken(16)}
}

func (l *Lock) Token() string {
	return l.token
}

// 尝试加锁，ttl锁过期时间，单位为time.Duration，使用setnx命令实现，如果锁已存在则返回false，如果加锁成功则返回true
func (l *Lock) TryLock(ctx context.Context, ttl time.Duration) (bool, error) {
	if rdb == nil {
		return false, errors.New("module distlock: redis client is not initialized")
	}
	if ttl <= 0 {
		return false, errors.New("module distlock: ttl must be greater than 0")
	}
	result, err := rdb.SetArgs(ctx, l.lockname, l.token, redis.SetArgs{
		Mode: "NX",
		TTL:  ttl,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) { // 锁已存在
			return false, nil
		}
		return false, fmt.Errorf("module distlock: %w", err)
	}
	if result != "OK" {
		return false, nil
	} else {
		return true, nil
	}
}

// 尝试解锁，使用lua脚本保证原子性，只有当锁存在且token匹配时才会删除锁，否则返回false
func (l *Lock) TryUnlock(ctx context.Context) (bool, error) {
	if rdb == nil {
		return false, errors.New("module distlock: redis client is not initialized")
	}

	script := redis.NewScript(unlockScript)
	result, err := script.Eval(ctx, rdb, []string{l.lockname}, l.token).Int64()
	if err != nil {
		return false, fmt.Errorf("module distlock: %w", err)
	}
	if result == 0 {
		return false, nil
	} else {
		return true, nil
	}
}

// 生成一个随机的token，长度为n字节，返回一个16进制字符串，如果生成随机数失败则返回当前时间的RFC3339Nano格式字符串
func generateToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format(time.RFC3339Nano)
	}
	return hex.EncodeToString(b)
}
