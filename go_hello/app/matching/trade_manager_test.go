package matching

import (
	"github.com/shopspring/decimal"
	"testing"
	"time"
)

func newTestTrade(buyOrderID, buyUserID, sellOrderID, sellUserID string, price, qty float64) *TradeRecord {
	symbol, _ := testMarketConfig.GetSymbol(BTC, USDT)
	return &TradeRecord{
		BuyOrderID:  buyOrderID,
		BuyUserID:   buyUserID,
		SellOrderID: sellOrderID,
		SellUserID:  sellUserID,
		Price:       NewAmount(decimal.NewFromFloat(price), symbol.QuoteScale, RoundHalfUp),
		Quantity:    NewAmount(decimal.NewFromFloat(qty), symbol.QuoteScale, RoundHalfUp),
		Symbol:      symbol,
		Timestamp:   time.Now(),
	}
}

func TestTradeManager_AddAndGetTrades(t *testing.T) {
	tm := NewTradeManager()

	trade1 := newTestTrade("o1", "u1", "o2", "u2", 100.0, 1.0)
	trade2 := newTestTrade("o1", "u1", "o3", "u3", 101.0, 2.0)

	tm.AddTrade(trade1)
	tm.AddTrade(trade2)

	// 1. 测试 GetAllTrades
	all := tm.GetAllTrades()
	if len(all) != 2 {
		t.Errorf("expected 2 trades, got %d", len(all))
	}

	// 2. 测试 GetTradesByUser（买方 u1）
	u1Trades := tm.GetTradesByUser("u1")
	if len(u1Trades) != 2 {
		t.Errorf("expected 2 trades for u1, got %d", len(u1Trades))
	}

	// 3. 测试 GetTradesByUser（卖方 u2）
	u2Trades := tm.GetTradesByUser("u2")
	if len(u2Trades) != 1 {
		t.Errorf("expected 1 trade for u2, got %d", len(u2Trades))
	}

	// 4. 测试 GetTradesByOrder（买方订单 o1）
	o1Trades := tm.GetTradesByOrder("o1")
	if len(o1Trades) != 2 {
		t.Errorf("expected 2 trades for order o1, got %d", len(o1Trades))
	}

	// 5. 测试 GetTradesByOrder（卖方订单 o3）
	o3Trades := tm.GetTradesByOrder("o3")
	if len(o3Trades) != 1 {
		t.Errorf("expected 1 trade for order o3, got %d", len(o3Trades))
	}

	// 6. 查询不存在的用户
	noneUser := tm.GetTradesByUser("uX")
	if len(noneUser) != 0 {
		t.Errorf("expected 0 trades for non-existent user, got %d", len(noneUser))
	}

	// 7. 查询不存在的订单
	noneOrder := tm.GetTradesByOrder("oX")
	if len(noneOrder) != 0 {
		t.Errorf("expected 0 trades for non-existent order, got %d", len(noneOrder))
	}
}
