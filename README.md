# my_distlock

## 简单的基于redis实现的分布式锁

函数
- 调用distlock.InitRedis(addr, pwd) 初始化
- 调用distlock.Close() 关闭连接
- 调用distlock.NewLock(lockname) *Lock 创建锁

方法
- lock.TryLock() (bool, error) 尝试加锁
- lock.TryUnlock() (bool, error) 尝试解锁

## 使用注意

实现分布式锁的效果，在争夺锁的多个程序中需要使用同一个锁名