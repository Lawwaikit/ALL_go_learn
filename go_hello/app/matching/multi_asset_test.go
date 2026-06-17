package matching

import (
	"math/rand"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestMultiSymbolTrading(t *testing.T) {
	m := testSetupMatchingEngine()

	// ===== Step 2: BTC/USDT 撮合 =====
	m.Deposit("U1", USDT, quickAmount(20000, USDT)) // U1 有 20000 USDT
	m.Deposit("U2", BTC, quickAmount(2, BTC))       // U2 有 2 BTC
	buyBTC := newTestOrder("U1", testBtcUsdtSymbol, Buy, 30000, 0.5)
	sellBTC := newTestOrder("U2", testBtcUsdtSymbol, Sell, 30000, 0.5)
	m.SubmitOrder(buyBTC)
	m.SubmitOrder(sellBTC)

	assertAvailable(t, m.accountManager, "U1", USDT, 5000)
	assertAvailable(t, m.accountManager, "U1", BTC, 0.5)
	assertAvailable(t, m.accountManager, "U2", USDT, 15000)
	assertAvailable(t, m.accountManager, "U2", BTC, 1.5)

	// ===== Step 3: ETH/USDT 撮合 =====
	m.Deposit("U3", USDT, quickAmount(5000, USDT)) // U3 有 5000 USDT
	m.Deposit("U4", ETH, quickAmount(5, ETH))      // U4 有 5 ETH

	buyETH := newTestOrder("U3", testEthUsdtSymbol, Buy, 2000, 1)
	sellETH := newTestOrder("U4", testEthUsdtSymbol, Sell, 2000, 1)
	m.SubmitOrder(buyETH)
	m.SubmitOrder(sellETH)

	assertAvailable(t, m.accountManager, "U3", USDT, 3000)
	assertAvailable(t, m.accountManager, "U3", ETH, 1)
	assertAvailable(t, m.accountManager, "U4", USDT, 2000)
	assertAvailable(t, m.accountManager, "U4", ETH, 4)

	// ===== Step 4: 撤单测试（跨币种）=====
	// U1 下一个买 ETH 的单，但不撮合
	before := m.GetBalance("U1", USDT).Available

	pendingBuy := newTestOrder("U1", testEthUsdtSymbol, Buy, 1900, 2)
	m.SubmitOrder(pendingBuy)

	// 撤销订单
	if ok := m.CancelOrder("U1", pendingBuy.OrderID); !ok {
		t.Errorf("CancelOrder failed for O5")
	}
	// 检查 USDT 解冻
	assertAvailable(t, m.accountManager, "U1", USDT, before.Float64())

	// ===== Step 5: 异常测试 - 余额不足 =====
	before = m.GetBalance("U3", USDT).Available
	lowBalanceOrder := newTestOrder("U3", testBtcUsdtSymbol, Buy, 40000, 1)
	m.SubmitOrder(lowBalanceOrder) // 应该被拒绝，不冻结资金

	assertAvailable(t, m.accountManager, "U3", USDT, before.Float64())
}

func TestConcurrentMultiSymbolMatching(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	symbols := []Symbol{
		{Base: BTC, Quote: USDT},
		{Base: ETH, Quote: USDT},
	}
	m := testSetupMatchingEngine()

	// 用户初始化
	userCount := 20
	for i := 1; i <= userCount; i++ {
		uid := getUID(i)
		if i%2 == 0 {
			m.Deposit(uid, USDT, quickAmount(100000, USDT)) // 买方充足USDT
		} else {
			m.Deposit(uid, BTC, quickAmount(10, BTC))  // 卖方充足BTC
			m.Deposit(uid, ETH, quickAmount(200, ETH)) // 卖方充足ETH
		}
	}

	var wg sync.WaitGroup
	orderCount := 200 // 总订单数

	for i := 0; i < orderCount; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			uid := getUID(rand.Intn(userCount) + 1)
			symbol := symbols[rand.Intn(len(symbols))]

			side := Buy
			if rand.Intn(2) == 0 {
				side = Sell
			}

			price := randomPrice(symbol.Base)
			amount := randomAmount(symbol.Base)

			order := newTestOrder(uid, symbol, side, price, amount)
			m.SubmitOrder(order)
		}(i)
	}

	wg.Wait()

	// 验证无负余额
	for i := 1; i <= userCount; i++ {
		uid := getUID(i)
		for _, asset := range []string{USDT, BTC, ETH} {
			bal := m.GetBalance(uid, asset)
			if bal.Available.IsNegative() || bal.Frozen.IsNegative() {
				t.Errorf("Negative balance detected for %s in %s: %+v", uid, asset, bal)
			}
		}
	}

	// 检查成交记录至少有一条
	hasTrade := false
	for _, symbol := range symbols {
		trades := m.tradeManager.GetAllTradesBySymbol(symbol)
		if len(trades) > 0 {
			hasTrade = true
			break
		}
	}
	if !hasTrade {
		t.Errorf("No trades executed in concurrent test")
	}
}

func getUID(i int) string {
	return "U" + strconv.Itoa(i)
}

func randomPrice(base string) float64 {
	switch base {
	case BTC:
		return 25000 + rand.Float64()*10000
	case ETH:
		return 1500 + rand.Float64()*500
	default:
		return 100
	}
}

func randomAmount(base string) float64 {
	switch base {
	case BTC:
		return 0.1 + rand.Float64()*0.5
	case ETH:
		return 1 + rand.Float64()*10
	default:
		return 1
	}
}
