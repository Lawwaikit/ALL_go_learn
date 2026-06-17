package matching

import (
	"sync"
	"time"
)

type TradeRecord struct {
	BuyOrderID  string
	BuyUserID   string
	SellOrderID string
	SellUserID  string
	Price       Amount    //成交价
	Quantity    Amount    //成交数量
	Symbol      Symbol    //交易对标识
	Timestamp   time.Time //成交时间
}

type TradeManager struct {
	trades  []*TradeRecord            // 全部成交记录
	byUser  map[string][]*TradeRecord // 用户ID -> 成交记录
	byOrder map[string][]*TradeRecord // 订单ID -> 成交记录

	mu sync.RWMutex // 并发安全
}

func NewTradeManager() *TradeManager {
	return &TradeManager{
		trades:  make([]*TradeRecord, 0),
		byUser:  make(map[string][]*TradeRecord),
		byOrder: make(map[string][]*TradeRecord),
	}
}

func (tm *TradeManager) AddTrade(trade *TradeRecord) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.trades = append(tm.trades, trade)

	// 按买卖双方用户ID索引
	tm.byUser[trade.BuyUserID] = append(tm.byUser[trade.BuyUserID], trade)
	tm.byUser[trade.SellUserID] = append(tm.byUser[trade.SellUserID], trade)

	// 按买卖双方订单ID索引
	tm.byOrder[trade.BuyOrderID] = append(tm.byOrder[trade.BuyOrderID], trade)
	tm.byOrder[trade.SellOrderID] = append(tm.byOrder[trade.SellOrderID], trade)
}

// GetAllTrades 返回所有成交记录
func (tm *TradeManager) GetAllTrades() []*TradeRecord {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.trades
}

// GetAllTradesBySymbol 获取某个交易对的所有成交记录
func (tm *TradeManager) GetAllTradesBySymbol(symbol Symbol) []*TradeRecord {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	trades := make([]*TradeRecord, 0)
	for _, tr := range tm.trades { // 假设 tm.records 存放所有成交记录
		if tr.Symbol == symbol {
			trades = append(trades, tr)
		}
	}
	return trades
}

// GetTradesByUser 查询用户参与的所有成交
func (tm *TradeManager) GetTradesByUser(userID string) []*TradeRecord {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.byUser[userID]
}

// GetTradesByOrder 查询某订单的所有成交
func (tm *TradeManager) GetTradesByOrder(orderID string) []*TradeRecord {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.byOrder[orderID]
}
