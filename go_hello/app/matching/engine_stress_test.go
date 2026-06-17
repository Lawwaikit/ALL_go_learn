package matching

import (
	"testing"
)

func testSetupEngineWithInitUser() *MatchingEngine {
	engine := testSetupMatchingEngine()
	engine.Deposit("buyer", USDT, quickAmount(1_000_000, USDT))
	engine.Deposit("seller", BTC, quickAmount(1_000, BTC))
	return engine
}

// Benchmark: 高频多单撮合性能
func BenchmarkHighFrequencyMatching(b *testing.B) {
	engine := testSetupEngineWithInitUser()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		buyOrder := newTestOrder("buyer", testBtcUsdtSymbol, Buy, 50000, 0.01)
		engine.SubmitOrder(buyOrder)

		sellOrder := newTestOrder("seller", testBtcUsdtSymbol, Sell, 50000, 0.01)
		engine.SubmitOrder(sellOrder)
	}
}

// Test: 资金不足下单
func TestStress_InsufficientFunds(t *testing.T) {
	engine := testSetupEngineWithInitUser()
	engine.Deposit("poorBuyer", USDT, quickAmount(10, USDT)) // 资金极少

	order := newTestOrder("poorBuyer", testBtcUsdtSymbol, Buy, 50000, 1)
	if ok := engine.accountManager.CheckAndFreeze(order); ok {
		t.Errorf("Expected insufficient funds rejection, but order was accepted")
	}
}

// Test: 高频撤单
func TestStress_HighFrequencyCancel(t *testing.T) {
	engine := testSetupEngineWithInitUser()

	for i := 0; i < 1000; i++ {
		order := newTestOrder("buyer", testBtcUsdtSymbol, Buy, 50000, 0.01)
		engine.SubmitOrder(order)
		engine.CancelOrder("buyer", order.OrderID)
	}

	if len(engine.orderManager.GetUserOrders("buyer")) != 1000 {
		t.Errorf("Expected 1000 orders recorded, got %d", len(engine.orderManager.GetUserOrders("buyer")))
	}
}

// Test: 极端价格
func TestStress_ExtremePrices(t *testing.T) {
	engine := testSetupEngineWithInitUser()
	// 超高价格
	orderHigh := newTestOrder("buyer", testBtcUsdtSymbol, Buy, 1e12, 0.01)
	engine.SubmitOrder(orderHigh)

	// 超低价格
	orderLow := newTestOrder("buyer", testBtcUsdtSymbol, Sell, 0.0001, 0.01)
	engine.SubmitOrder(orderLow)
}

// Test: 同价批量挂单
func TestStress_SamePriceOrders(t *testing.T) {
	engine := testSetupEngineWithInitUser()

	price := 50000.0
	for i := 0; i < 100; i++ {
		order := newTestOrder("buyer", testBtcUsdtSymbol, Buy, price, 0.01)
		engine.SubmitOrder(order)
	}

	for i := 0; i < 100; i++ {
		order := newTestOrder("seller", testBtcUsdtSymbol, Sell, price, 0.01)
		engine.SubmitOrder(order)
	}
}

// Test: 大量未成交订单堆积
func TestStress_UnmatchedOrdersPile(t *testing.T) {
	engine := testSetupEngineWithInitUser()
	engine.Deposit("buyer", USDT, quickAmount(1_000_000, USDT))
	// 全是买单，无卖单
	for i := 0; i < 5000; i++ {
		order := newTestOrder("buyer", testBtcUsdtSymbol, Buy, 40000, 0.01)
		engine.SubmitOrder(order)
	}

	if len(engine.orderManager.orders) != 5000 {
		t.Errorf("Expected 5000 unmatched orders, got %d", len(engine.orderManager.orders))
	}
}
