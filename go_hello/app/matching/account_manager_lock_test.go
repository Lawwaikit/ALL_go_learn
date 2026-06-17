package matching

import (
	"os"
	"sync"
	"testing"
)

func TestMain(m *testing.M) {
	globalMarket = testMarketConfig

	// 运行所有测试
	code := m.Run()
	// 退出
	os.Exit(code)
}

func TestConcurrentDepositWithdraw(t *testing.T) {
	am := NewAccountManager()

	userID := "U1"

	// 先给账户充值 100000
	err := am.Deposit(userID, USDT, quickAmount(100_000, USDT))
	if err != nil {
		t.Fatalf("initial deposit failed: %v", err)
	}

	var wg sync.WaitGroup
	goroutines := 100
	opsPerGoroutine := 1000
	wg.Add(goroutines * 2)
	//input data
	depositAmount := 10.0
	withdrawAmount := 5.0

	// 并发 Deposit
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				if err := am.Deposit(userID, USDT, quickAmount(depositAmount, USDT)); err != nil {
					t.Errorf("deposit failed: %v", err)
				}
			}
		}()
	}

	// 并发 Withdraw
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				if err := am.Withdraw(userID, USDT, quickAmount(withdrawAmount, USDT)); err != nil {
					t.Errorf("withdraw failed: %v", err)
				}
			}
		}()
	}

	wg.Wait()

	// 验证余额
	bal := am.GetBalance(userID, USDT)
	expected := 100000 + float64(goroutines*opsPerGoroutine)*depositAmount - float64(goroutines*opsPerGoroutine)*withdrawAmount
	expectedAmount := quickAmount(expected, USDT)

	if bal.Available.NotEqual(expectedAmount) {
		t.Fatalf("balance mismatch: expected %.2f, got %.2f", expectedAmount.Float64(), bal.Available.Float64())
	}
}

func TestConcurrentMultiUserMultiAsset(t *testing.T) {
	am := NewAccountManager()

	users := []string{"U1", "U2", "U3"}
	assets := []string{BTC, ETH, USDT}

	// 初始化每个用户每个资产余额
	for _, u := range users {
		for _, a := range assets {
			if err := am.Deposit(u, a, quickAmount(100000, a)); err != nil {
				t.Fatalf("initial deposit failed for %s:%s", u, a)
			}
		}
	}

	var wg sync.WaitGroup
	goroutinesPerUser := 50
	opsPerGoroutine := 500
	depositAmount := 10.0
	withdrawAmount := 5.0

	for _, u := range users {
		for _, a := range assets {
			for i := 0; i < goroutinesPerUser; i++ {
				// 并发 Deposit
				wg.Add(1)
				go func(userID, asset string) {
					defer wg.Done()
					for j := 0; j < opsPerGoroutine; j++ {
						if err := am.Deposit(userID, asset, quickAmount(depositAmount, a)); err != nil {
							t.Errorf("deposit failed for %s:%s: %v", userID, asset, err)
						}
					}
				}(u, a)

				// 并发 Withdraw
				wg.Add(1)
				go func(userID, asset string) {
					defer wg.Done()
					for j := 0; j < opsPerGoroutine; j++ {
						if err := am.Withdraw(userID, asset, quickAmount(withdrawAmount, a)); err != nil {
							t.Errorf("withdraw failed for %s:%s: %v", userID, asset, err)
						}
					}
				}(u, a)
			}
		}
	}

	wg.Wait()

	// 校验余额是否符合理论值
	for _, u := range users {
		for _, a := range assets {
			bal := am.GetBalance(u, a)
			expected := 100000 + float64(goroutinesPerUser*opsPerGoroutine)*(depositAmount-withdrawAmount)
			expectedAmount := quickAmount(expected, a)

			if !bal.Available.Equal(expectedAmount) {
				t.Errorf("balance mismatch for %s:%s, expected %.2f, got %.2f",
					u, a, expectedAmount.Float64(), bal.Available.Float64())
			}
		}
	}
}
