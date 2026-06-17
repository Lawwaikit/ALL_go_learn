package matching

import (
	"sync"
	"testing"
)

// 基准测试：全局锁
func BenchmarkGlobalLock(b *testing.B) {
	var balance int
	var mu sync.Mutex

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			mu.Lock()
			balance++
			mu.Unlock()
		}
	})
}

// 基准测试：LockManager 单用户单资产
func BenchmarkLockManagerSingleKey(b *testing.B) {
	lm := &LockManager{}
	var balance int

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			lm.WithLocks([]string{"U1|USDT"}, func() {
				balance++
			})
		}
	})
}

// 基准测试：LockManager 多用户多资产（高并发可伸缩性）
func BenchmarkLockManagerMultiKey(b *testing.B) {
	lm := &LockManager{}
	var balances sync.Map

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		// 每个 goroutine 随机访问不同 key（简单用 i 代替）
		for i := 0; pb.Next(); i++ {
			key := "U" + string(rune('A'+(i%100))) + "|ASSET" // 100 个不同 key
			lm.WithLocks([]string{key}, func() {
				val, _ := balances.LoadOrStore(key, 0)
				balances.Store(key, val.(int)+1)
			})
		}
	})
}
