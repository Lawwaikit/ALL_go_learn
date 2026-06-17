package matching

import (
	"fmt"
	"testing"
)

func testSetupOrderBook() *OrderBook {
	ob := NewOrderBook(testBtcUsdtSymbol)
	return ob
}

func TestOrderBook_Match_BuyTakesMultipleSells(t *testing.T) {
	ob := testSetupOrderBook()

	// 添加多个卖单（低价优先）
	ob.AddOrder(newTestOrder("U1", testBtcUsdtSymbol, Sell, 98, 3))
	ob.AddOrder(newTestOrder("U2", testBtcUsdtSymbol, Sell, 99, 4))

	// 下买单，希望买5个，价格比卖方高
	buy := newTestOrder("U3", testBtcUsdtSymbol, Buy, 101, 5)
	trades := ob.Match(buy)

	if len(trades) != 2 {
		t.Fatalf("Expected 2 trades, got %d", len(trades))
	}

	totalQty := 0.0
	for i, trade := range trades {
		fmt.Printf("Trade %d: Buy %s, Sell %s, Price %.2f, Qty %.2f\n",
			i, trade.BuyOrderID, trade.SellOrderID, trade.Price.Float64(), trade.Quantity.Float64())
		totalQty += trade.Quantity.Float64()
	}

	if totalQty != 5 {
		t.Errorf("Expected total trade quantity 5, got %.2f", totalQty)
	}

	if !buy.Remaining().IsZero() {
		t.Errorf("Expected buy order to be fully filled, remaining amount: %.2f", buy.Amount.Float64())
	}
}

func TestOrderBook_Match_SellPartialToBuy(t *testing.T) {
	ob := testSetupOrderBook()
	// 添加一个买单
	newTestOrder("U1", testBtcUsdtSymbol, Sell, 98, 3)
	ob.AddOrder(newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 2))

	// 下一个大于买单价格的卖单
	sell := newTestOrder("U2", testBtcUsdtSymbol, Sell, 99, 5)
	trades := ob.Match(sell)

	if len(trades) != 1 {
		t.Fatalf("Expected 1 trade, got %d", len(trades))
	}

	if trades[0].Quantity.Float64() != 2 {
		t.Errorf("Expected traded qty 2, got %.2f", trades[0].Quantity.Float64())
	}

	if sell.Remaining().Float64() != 3 {
		t.Errorf("Expected remaining sell amount 3, got %.2f", sell.Amount.Float64())
	}
}
