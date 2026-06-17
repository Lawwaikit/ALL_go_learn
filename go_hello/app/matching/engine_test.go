package matching

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

func testSetupMatchingEngine() *MatchingEngine {
	engine := NewMatchingEngine()

	engine.marketConfig = testMarketConfig
	globalMarket = testMarketConfig

	symbols := testMarketConfig.GetAllSymbols()
	for _, symbol := range symbols {
		engine.orderBooks[symbol.Key()] = NewOrderBook(symbol)
	}
	return engine
}

func TestMatchingEngine_SubmitOrder_BuyMatch(t *testing.T) {
	me := testSetupMatchingEngine()

	me.accountManager.Deposit("U1", BTC, quickAmount(100, BTC))
	me.accountManager.Deposit("U2", BTC, quickAmount(100, BTC))
	me.accountManager.Deposit("U3", USDT, quickAmount(10000, USDT))

	// 挂两个卖单
	s1 := newTestOrder("U1", testBtcUsdtSymbol, Sell, 98, 3)
	s2 := newTestOrder("U2", testBtcUsdtSymbol, Sell, 99, 4)
	me.SubmitOrder(s1)
	me.SubmitOrder(s2)

	buyOrder := newTestOrder("U3", testBtcUsdtSymbol, Buy, 101, 5)
	me.SubmitOrder(buyOrder)

	trades := me.GetTradeHistorySnapshot()
	if len(trades) != 2 {
		t.Fatalf("Expected 2 trades, got %d", len(trades))
	}

	for i, tr := range trades {
		fmt.Printf("Trade %d: Buy %s, Sell %s, Price %.2f, Qty %.2f\n",
			i, tr.BuyOrderID, tr.SellOrderID, tr.Price.Float64(), tr.Quantity.Float64())
	}

	buys, sells := me.GetOrderBookSnapshot(testBtcUsdtSymbol)
	if len(buys) != 0 {
		t.Errorf("Expected 0 buy orders left, got %d", len(buys))
	}
	if len(sells) != 1 {
		t.Errorf("Expected 1 sell order remaining, got %d", len(sells))
	}
	if sells[0].Remaining().Float64() != 2 {
		t.Errorf("Expected remaining sell amount 2, got %.2f", sells[0].Remaining().Float64())
	}

}

func TestMatchingEngine_SubmitOrder_SellPartial(t *testing.T) {
	me := testSetupMatchingEngine()

	me.accountManager.Deposit("U1", USDT, quickAmount(10000, USDT))
	me.accountManager.Deposit("U2", BTC, quickAmount(100, BTC))

	// 买单先挂单
	b1 := newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 2)
	me.SubmitOrder(b1)

	// 卖单可以部分成交
	sellOrder := newTestOrder("U2", testBtcUsdtSymbol, Sell, 99, 5)
	me.SubmitOrder(sellOrder)

	trades := me.GetTradeHistorySnapshot()
	if len(trades) != 1 {
		t.Fatalf("Expected 1 trade, got %d", len(trades))
	}
	if trades[0].Quantity.Float64() != 2 {
		t.Errorf("Expected trade quantity 2, got %.2f", trades[0].Quantity.Float64())
	}

	_, sells := me.GetOrderBookSnapshot(testBtcUsdtSymbol)
	if len(sells) != 1 {
		t.Errorf("Expected remaining sell order, got %d", len(sells))
	}
	if sells[0].Remaining().Float64() != 3 {
		t.Errorf("Expected 3 remaining in sell, got %.2f", sells[0].Amount.Float64())
	}
}

func TestMatchingEngine_SettlementAfterTrade(t *testing.T) {
	me := testSetupMatchingEngine()

	// 假设交易对是 BTC/USDT
	// 买家充值 USDT，卖家充值 BTC
	me.Deposit("buyer", USDT, quickAmount(10000, USDT))
	me.Deposit("seller", BTC, quickAmount(2.0, BTC))

	// 卖家挂单：卖 0.5 BTC @ 9500
	sell := newTestOrder("seller", testBtcUsdtSymbol, Sell, 9500, 0.5)
	me.SubmitOrder(sell)

	// 买家挂单：买 0.5 BTC @ 9600（立刻成交）
	buy := newTestOrder("buyer", testBtcUsdtSymbol, Buy, 9600, 0.5)
	me.SubmitOrder(buy)

	// 成交记录检查
	trades := me.GetTradeHistorySnapshot()
	if len(trades) != 1 {
		t.Fatalf("Expected 1 trade, got %d", len(trades))
	}
	trade := trades[0]
	if trade.Price.Float64() != 9500 || trade.Quantity.Float64() != 0.5 {
		t.Errorf("Trade detail mismatch: %+v", trade)
	}

	// 账户检查
	assertAvailable(t, me.accountManager, "buyer", USDT, 10000-9500*0.5)
	assertAvailable(t, me.accountManager, "buyer", BTC, 0.5)

	assertAvailable(t, me.accountManager, "seller", BTC, 2.0-0.5)
	assertAvailable(t, me.accountManager, "seller", USDT, 9500*0.5)
}

func TestMatchingEngine_CancelOrder(t *testing.T) {
	me := testSetupMatchingEngine()
	me.accountManager.Deposit("user1", USDT, quickAmount(10000, USDT))

	order := newTestOrder("user1", testBtcUsdtSymbol, Buy, 9500, 1)
	// 用户挂买单
	me.SubmitOrder(order)

	// 检查挂单是否存在
	buys := me.orderBooks[testBtcUsdtSymbol.Key()].ListBuyOrders()
	if len(buys) != 1 {
		t.Fatalf("Expected 1 buy order, got %d", len(buys))
	}

	// 用户取消订单
	success := me.CancelOrder("user1", order.OrderID)
	if !success {
		t.Errorf("Expected cancel success, but got failure")
	}

	// 再次查看挂单是否已被移除
	buys = me.orderBooks[testBtcUsdtSymbol.Key()].ListBuyOrders()
	if len(buys) != 0 {
		t.Errorf("Expected no buy orders after cancel, but got %d", len(buys))
	}
}

func TestMatchingEngine_CancelOrder_ByOtherUser_ShouldFail(t *testing.T) {
	me := testSetupMatchingEngine()

	me.accountManager.Deposit("user1", USDT, quickAmount(10000, USDT))

	order := newTestOrder("user1", testBtcUsdtSymbol, Buy, 9600, 1)
	me.SubmitOrder(order)

	// 用错误的用户ID尝试撤销
	success := me.CancelOrder("hackerUser", "B200")
	if success {
		t.Errorf("Expected cancel to fail by unauthorized user, but it succeeded")
	}

	// 订单应仍然存在
	buys := me.orderBooks[testBtcUsdtSymbol.Key()].ListBuyOrders()
	if len(buys) != 1 {
		t.Errorf("Expected order to remain after failed cancel, but it was gone")
	}
}

func TestMatchingEngine_CancelOrder_AfterMatch_ShouldFail(t *testing.T) {
	me := testSetupMatchingEngine()

	me.accountManager.Deposit("buyer", USDT, quickAmount(10000, USDT))
	me.accountManager.Deposit("seller", BTC, quickAmount(2, BTC))

	// 卖家挂卖单
	sell := newTestOrder("seller", testBtcUsdtSymbol, Sell, 9500, 1)
	fmt.Println(me.SubmitOrder(sell))

	// 买家立即匹配买单
	buy := newTestOrder("buyer", testBtcUsdtSymbol, Buy, 9600, 1)
	fmt.Println(me.SubmitOrder(buy))

	// 此时应已成交
	trades := me.GetTradeHistorySnapshot()
	if len(trades) != 1 {
		t.Fatalf("Expected 1 trade, got %d", len(trades))
	}

	// 尝试撤销买单（应已撮合，撤销失败）
	success := me.CancelOrder("buyer", buy.OrderID)
	if success {
		t.Errorf("Expected cancel to fail after match, but it succeeded")
	}

	// 挂单簿应无订单
	buys := me.orderBooks[testBtcUsdtSymbol.Key()].ListBuyOrders()
	if len(buys) != 0 {
		t.Errorf("Expected no buy orders after match, got %d", len(buys))
	}
}

func TestSubmitOrder_BalanceNotEnough_ShouldFail(t *testing.T) {
	me := testSetupMatchingEngine()
	me.accountManager.Deposit("U1", USDT, quickAmount(50, USDT))

	order := newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 1)
	me.SubmitOrder(order)

	if order := me.orderManager.GetOrder("B1"); order != nil {
		t.Errorf("Order should have failed due to insufficient balance")
	}
}

func TestUnfreeze_ReturnsOnlyRemaining(t *testing.T) {
	me := testSetupMatchingEngine()
	me.accountManager.Deposit("U1", USDT, quickAmount(1000, USDT))
	me.accountManager.Deposit("U2", BTC, quickAmount(10, BTC))

	// 卖单:成交 1
	s1 := newTestOrder("U2", testBtcUsdtSymbol, Sell, 90, 1)
	me.SubmitOrder(s1)

	// 买单:成交 1 剩余 1
	o1 := newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 2)
	me.SubmitOrder(o1)

	assertAvailable(t, me.accountManager, "U1", USDT, 810)
	assertFrozen(t, me.accountManager, "U1", USDT, 100)
	assertAvailable(t, me.accountManager, "U1", BTC, 1)

}

func TestCancelOrder_RefundsBalance(t *testing.T) {
	me := testSetupMatchingEngine()
	me.accountManager.Deposit("U1", USDT, quickAmount(1000, USDT))

	b1 := newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 3)
	me.SubmitOrder(b1)

	ok := me.CancelOrder("U1", b1.OrderID)
	if !ok {
		t.Fatalf("Failed to cancel order")
	}

	assertAvailable(t, me.accountManager, "U1", USDT, 1000)
}

func TestMatchingEngine_FullTradeFlow(t *testing.T) {
	engine := testSetupMatchingEngine()

	// === 场景 1: 全额成交 ===
	engine.accountManager.Deposit("buyer", USDT, quickAmount(1000, USDT))
	engine.accountManager.Deposit("seller", BTC, quickAmount(2, BTC))

	buyOrder := newTestOrder("buyer", testBtcUsdtSymbol, Buy, 500, 1) // 买 1 BTC @ 500
	engine.SubmitOrder(buyOrder)

	sellOrder := newTestOrder("seller", testBtcUsdtSymbol, Sell, 500, 1) // 卖 1 BTC @ 500
	engine.SubmitOrder(sellOrder)

	// 检查账户
	assertAvailable(t, engine.accountManager, "buyer", USDT, 500)
	assertAvailable(t, engine.accountManager, "buyer", BTC, 1)

	assertAvailable(t, engine.accountManager, "seller", BTC, 1)
	assertAvailable(t, engine.accountManager, "seller", USDT, 500)

	trades := engine.tradeManager.GetAllTrades()
	assert.Len(t, trades, 1)
	assert.Equal(t, 500.0, trades[0].Price.Float64())
	assert.Equal(t, 1.0, trades[0].Quantity.Float64())

	// === 场景 2: 部分成交 ===
	engine.accountManager.Deposit("buyer2", USDT, quickAmount(1000, USDT))
	buyOrder2 := newTestOrder("buyer2", testBtcUsdtSymbol, Buy, 500, 2) // 买 1 BTC @ 500
	engine.SubmitOrder(buyOrder2)

	sellOrder2 := newTestOrder("seller", testBtcUsdtSymbol, Sell, 500, 1) // 卖 1 BTC @ 500
	engine.SubmitOrder(sellOrder2)

	// 检查买家冻结资金
	assertAvailable(t, engine.accountManager, "buyer2", USDT, 0)
	assertFrozen(t, engine.accountManager, "buyer2", USDT, 500)

	trades2 := engine.tradeManager.GetTradesByOrder(buyOrder2.OrderID)
	assert.Len(t, trades2, 1)
	assert.Equal(t, 1.0, trades2[0].Quantity.Float64())

	// === 场景 3: 多笔成交累积到同一订单 ===
	engine.accountManager.Deposit("seller", BTC, quickAmount(1, BTC))

	sellOrder3 := newTestOrder("seller", testBtcUsdtSymbol, Sell, 500, 0.5) // 卖 0.5 BTC @ 500
	engine.SubmitOrder(sellOrder3)
	sellOrder4 := newTestOrder("seller", testBtcUsdtSymbol, Sell, 500, 0.5) // 卖 0.5 BTC @ 500
	engine.SubmitOrder(sellOrder4)

	trades3 := engine.tradeManager.GetTradesByOrder(buyOrder2.OrderID)
	assert.Len(t, trades3, 3) // 之前 1 笔 + 新的 2 笔
	totalQty := 0.0
	for _, tr := range trades3 {
		totalQty += tr.Quantity.Float64()
	}
	assert.Equal(t, 2.0, totalQty) // 最终完全成交

	// === 场景 4: 部分成交后撤单 ===
	engine.accountManager.Deposit("buyer3", USDT, quickAmount(1000, USDT))
	engine.accountManager.Deposit("seller", BTC, quickAmount(1, BTC))
	buyOrder3 := newTestOrder("buyer3", testBtcUsdtSymbol, Buy, 500, 2) // 买 2 BTC @ 500
	engine.SubmitOrder(buyOrder3)

	sellOrder5 := newTestOrder("seller", testBtcUsdtSymbol, Sell, 500, 1) // 卖 1 BTC @ 500
	engine.SubmitOrder(sellOrder5)                                        // 部分成交

	engine.CancelOrder("buyer3", buyOrder3.OrderID) // 撤掉剩余挂单

	assertAvailable(t, engine.accountManager, "buyer3", USDT, 500)
	assertFrozen(t, engine.accountManager, "buyer3", USDT, 0)

	// === 场景 5: 异常下单 - 余额不足 ===
	poorOrder := newTestOrder("poorUser", testBtcUsdtSymbol, Buy, 1000, 1)
	engine.SubmitOrder(poorOrder)

	// === 场景 6: 异常下单 - 持仓不足 ===
	badSell := newTestOrder("poorUser", testBtcUsdtSymbol, Sell, 1000, 500)
	engine.SubmitOrder(badSell)
}

func TestMatchingEngine_FullFlow(t *testing.T) {
	m := testSetupMatchingEngine()

	// ===== 1. 充值账户 =====
	m.Deposit("U1", USDT, quickAmount(1000, USDT)) // 买家
	m.Deposit("U2", BTC, quickAmount(5, BTC))      // 卖家

	// ===== 2. 提交卖单（1 BTC @ 100 USDT）=====
	sellOrder := newTestOrder("U2", testBtcUsdtSymbol, Sell, 100, 1)
	m.SubmitOrder(sellOrder)

	assertAvailable(t, m.accountManager, "U2", BTC, 4)

	// ===== 3. 提交买单（1 BTC @ 100 USDT）完全成交 =====
	buyOrder := newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 1)
	m.SubmitOrder(buyOrder)

	// 成交后余额检查
	assertAvailable(t, m.accountManager, "U1", BTC, 1)
	assertAvailable(t, m.accountManager, "U2", USDT, 100)

	// 订单状态检查
	if buyOrder.Status != Filled || sellOrder.Status != Filled {
		t.Errorf("订单状态错误: buy=%v sell=%v", buyOrder.Status, sellOrder.Status)
	}

	// ===== 4. 部分成交场景 =====
	m.Deposit("u1", USDT, quickAmount(500, USDT))
	m.Deposit("u2", BTC, quickAmount(3, BTC))

	sellOrder2 := newTestOrder("u2", testBtcUsdtSymbol, Sell, 90, 2)
	m.SubmitOrder(sellOrder2)

	buyOrder2 := newTestOrder("u1", testBtcUsdtSymbol, Buy, 90, 1)
	m.SubmitOrder(buyOrder2)

	if sellOrder2.Status != PartialFilled {
		t.Errorf("部分成交卖单状态应为 PartiallyFilled, got=%v", sellOrder2.Status)
	}

	// ===== 5. 余额不足下单 =====
	failOrder := newTestOrder("u1", testBtcUsdtSymbol, Buy, 100, 9999)
	m.SubmitOrder(failOrder)
	if failOrder.Status != Pending {
		t.Errorf("余额不足订单应被拒绝, got=%v", failOrder.Status)
	}

	// ===== 6. 撤单场景 =====
	m.Deposit("u3", BTC, quickAmount(1, BTC))
	orderCancel := newTestOrder("u3", testBtcUsdtSymbol, Sell, 200, 1)
	m.SubmitOrder(orderCancel)
	if ok := m.CancelOrder("u3", orderCancel.OrderID); !ok {
		t.Errorf("撤单失败")
	}
	assertAvailable(t, m.accountManager, "u3", BTC, 1)
}
