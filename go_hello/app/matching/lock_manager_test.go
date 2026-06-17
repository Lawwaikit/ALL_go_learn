package matching

import (
	"sync"
	"testing"
)

// Test 1: 单锁复用
func TestSingleLockReuse(t *testing.T) {
	lm := &LockManager{}
	l1 := lm.Get(lm.MakeKey("U1", USDT))
	l2 := lm.Get(lm.MakeKey("U1", USDT))
	if l1 != l2 {
		t.Fatal("expected same lock object for same key")
	}
}

// Test 2: 并发安全修改余额
func TestConcurrentBalanceUpdate(t *testing.T) {
	lm := &LockManager{}
	var balance int
	const N = 1000

	wg := sync.WaitGroup{}
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lm.WithLocks([]string{"U1|USDT"}, func() {
				balance += 1
			})
		}()
	}
	wg.Wait()

	if balance != N {
		t.Fatalf("expected %d, got %d", N, balance)
	}
}

// Test 3: 死锁避免
func TestDeadlockAvoidance(t *testing.T) {
	lm := &LockManager{}
	var balance int

	wg := sync.WaitGroup{}
	wg.Add(2)

	// Goroutine 1
	go func() {
		defer wg.Done()
		keys := []string{"U1|USDT", "U2|BTC"}
		lm.WithLocks(keys, func() {
			balance += 1
		})
	}()

	// Goroutine 2（顺序反过来，但不会死锁）
	go func() {
		defer wg.Done()
		keys := []string{"U2|BTC", "U1|USDT"}
		lm.WithLocks(keys, func() {
			balance += 1
		})
	}()

	wg.Wait()

	if balance != 2 {
		t.Fatalf("expected 2, got %d", balance)
	}
}
