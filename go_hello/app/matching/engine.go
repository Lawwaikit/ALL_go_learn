package matching

// MatchingEngine 交易系统
type MatchingEngine struct {
	accountManager *AccountManager
	orderBooks     map[string]*OrderBook
	orderManager   *OrderManager
	tradeManager   *TradeManager
	marketConfig   *MarketConfig
}

func NewMatchingEngine() *MatchingEngine {
	e := &MatchingEngine{
		accountManager: NewAccountManager(),
		orderBooks:     make(map[string]*OrderBook),
		orderManager:   NewOrderManager(),
		tradeManager:   NewTradeManager(),
		//marketConfig:   NewMarketConfig(),
		marketConfig: globalMarket,
	}
	symbols := e.marketConfig.GetAllSymbols()
	for _, symbol := range symbols {
		key := MakeSymbolKey(symbol.Base, symbol.Quote)
		e.orderBooks[key] = NewOrderBook(symbol)
	}
	return e
}

// SubmitOrder 提交订单
func (m *MatchingEngine) SubmitOrder(order *Order) bool {
	//1.冻结资金
	if !m.accountManager.CheckAndFreeze(order) {
		return false
	}
	symbol := order.Symbol
	//2.通知OrderManager保存订单信息
	m.orderManager.AddOrder(order)
	//3.撮合订单,获取交易记录(如有)
	tradeRecords := m.orderBooks[symbol.Key()].Match(order)
	//4.处理交易记录,资金过户
	for _, record := range tradeRecords {
		buyOrder := m.orderManager.GetOrder(record.BuyOrderID)
		sellOrder := m.orderManager.GetOrder(record.SellOrderID)
		//应用资金变更
		m.accountManager.ApplyTrade(record, buyOrder, sellOrder)
		//通知TradeManager保存交易记录
		m.tradeManager.AddTrade(record)
	}
	//5.如果订单未全部交易,添加到挂单簿
	if order.Remaining().IsPositive() {
		m.orderBooks[symbol.Key()].AddOrder(order)
	}
	return true
}

// CancelOrder 用户撤单
func (m *MatchingEngine) CancelOrder(userID, orderID string) bool {
	order := m.orderManager.GetOrder(orderID)
	if order == nil || order.GetStatus() == Filled || order.GetStatus() == Cancelled || order.UserID != userID {
		return false
	}
	//1.通知orderBook取消订单  2.订单解冻到余额
	result := m.orderBooks[order.Symbol.Key()].CancelOrder(orderID) && m.accountManager.CancelUnfreeze(order)
	if result {
		order.SetStatus(Cancelled)
	}
	return result
}

// GetBalance 获取某用户某资产余额
func (m *MatchingEngine) GetBalance(userID, asset string) *AssetBalance {
	return m.accountManager.GetBalance(userID, asset)
}

// Deposit 给用户充值某种资产
func (m *MatchingEngine) Deposit(userID string, asset string, amount Amount) error {
	return m.accountManager.Deposit(userID, asset, amount)
}

// GetOrderBookSnapshot 获取买卖订单快照
func (m *MatchingEngine) GetOrderBookSnapshot(symbol Symbol) (buys, sells []Order) {
	buys = make([]Order, 0)
	sells = make([]Order, 0)
	book := m.orderBooks[symbol.Key()]
	for _, order := range book.ListBuyOrders() {
		buys = append(buys, *order)
	}
	for _, order := range book.ListSellOrders() {
		sells = append(sells, *order)
	}
	return
}

// GetTradeHistorySnapshot 获取交易记录快照
func (m *MatchingEngine) GetTradeHistorySnapshot() []TradeRecord {
	trades := m.tradeManager.GetAllTrades()
	tradeHistory := make([]TradeRecord, 0)
	for _, trade := range trades {
		tradeHistory = append(tradeHistory, *trade)
	}
	return tradeHistory
}
