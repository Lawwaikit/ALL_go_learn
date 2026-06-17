package matching

import (
	"fmt"
	"hello/pkg/container/tree"
	"strings"
	"sync"
	"time"
)

// PriceLevel 价格 & 此价格的订单FIFO队列
type PriceLevel struct {
	price  Amount
	orders []*Order // FIFO：时间优先
}

func (l *PriceLevel) push(order *Order) {
	l.orders = append(l.orders, order)
}

func (l *PriceLevel) pop() *Order {
	if len(l.orders) == 0 {
		return nil
	}
	first := l.orders[0]
	l.orders = l.orders[1:]
	return first
}

func (l *PriceLevel) peek() *Order {
	if len(l.orders) == 0 {
		return nil
	}
	return l.orders[0]
}

func (l *PriceLevel) orderNum() int {
	return len(l.orders)
}

func (l *PriceLevel) removeOrder(order *Order) bool {
	if len(l.orders) == 0 {
		return false
	}
	//查找订单
	for i, o := range l.orders {
		if o == order {
			l.orders = append(l.orders[:i], l.orders[i+1:]...)
			return true
		}
	}
	return false
}

// checkAndPop 检查Orders队列头的订单是否完全交易(剩余量=0),是的话弹出
func (l *PriceLevel) checkAndPop() *Order {
	first := l.peek()
	if first != nil && (first.GetStatus() == Filled || first.Remaining().IsZero()) {
		return l.pop()
	}
	return nil
}

// PriceTree 维护价格排序,内部实现用AVLTree,树的根节点总是最优价格
type PriceTree struct {
	*tree.AVLTree[Amount]
}

func NewPriceTree(less func(a, b Amount) bool) *PriceTree {
	return &PriceTree{
		AVLTree: tree.NewAVLTree[Amount](less),
	}
}

// topPrice 获取最优价格
func (t *PriceTree) topPrice() Amount {
	if t.AVLTree.Root() == nil {
		return Amount{}
	}
	return t.AVLTree.InOrderTraversal()[0]
}

// PriceLevelQueue 买单簿 or 卖单簿 的结构
type PriceLevelQueue struct {
	priceMap  map[Amount]*PriceLevel // 价格 → PriceLevel
	priceTree *PriceTree             // 用于维护排序顺序（最优价格在头部）
	isBuy     bool                   // 买单 or 卖单（决定排序方向）
}

func NewPriceLevelQueue(side OrderSide) *PriceLevelQueue {
	var lessFunc func(a, b Amount) bool
	var isBuy bool
	if side == Buy {
		lessFunc = func(a, b Amount) bool { return a.GreaterThan(b) }
		isBuy = true
	} else if side == Sell {
		lessFunc = func(a, b Amount) bool { return a.LessThan(b) }
	}
	return &PriceLevelQueue{
		priceMap:  make(map[Amount]*PriceLevel),
		priceTree: NewPriceTree(lessFunc),
		isBuy:     isBuy,
	}
}

// push 增加level
func (q *PriceLevelQueue) push(level *PriceLevel) {
	price := level.price
	q.priceMap[price] = level
	q.priceTree.Insert(price)
}

// pop 移除最优价格的level(交易或撤单时用)
func (q *PriceLevelQueue) pop() *PriceLevel {
	topLevel := q.peek()
	if topLevel == nil {
		return nil
	}
	//删除对应数据
	delete(q.priceMap, topLevel.price)
	q.priceTree.Delete(topLevel.price)

	return topLevel
}

// peek 获取最优价格的level
func (q *PriceLevelQueue) peek() *PriceLevel {
	price := q.priceTree.topPrice()
	return q.priceMap[price]
}

// removeLevel 移除指定的level(撤单时用)
func (q *PriceLevelQueue) removeLevel(level *PriceLevel) bool {
	delete(q.priceMap, level.price)
	flag := q.priceTree.Delete(level.price)
	return flag
}

// findOrderByOrderID 根据订单ID查找订单,返回所在PriceLevel和订单信息
func (q *PriceLevelQueue) findOrderByOrderID(orderID string) (*PriceLevel, *Order) {
	for _, level := range q.priceMap {
		for _, order := range level.orders {
			if order.OrderID == orderID {
				return level, order
			}
		}
	}
	return nil, nil
}

// checkAndPop 检查当前价格是否没有订单了,是的话弹出level
func (q *PriceLevelQueue) checkAndPop() *PriceLevel {
	first := q.peek()
	if first != nil && first.orderNum() == 0 {
		return q.pop()
	}
	return nil
}

type OrderBook struct {
	symbol Symbol           //交易对
	buys   *PriceLevelQueue // buy orders: max-heap
	sells  *PriceLevelQueue // sell orders: min-heap

	mu sync.RWMutex
}

func NewOrderBook(symbol Symbol) *OrderBook {
	return &OrderBook{
		symbol: symbol,
		buys:   NewPriceLevelQueue(Buy),
		sells:  NewPriceLevelQueue(Sell),
	}
}

// AddOrder 添加新订单（不会撮合，只是入队）
func (ob *OrderBook) AddOrder(order *Order) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	queue := ob.getQueueBySide(order.Side)

	for price, level := range queue.priceMap {
		if price.Equal(order.Price) {
			//当前价格已有挂单,加入订单
			level.push(order)
			return
		}
	}
	//当前价格没有挂单,创建新的level加入到簿
	queue.push(&PriceLevel{
		price:  order.Price,
		orders: []*Order{order},
	})
}

// BestBuy 获取最优买价订单
func (ob *OrderBook) BestBuy() *Order {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	level := ob.buys.peek()
	if level == nil {
		return nil
	}
	return level.peek()
}

// BestSell 获取最优卖价订单
func (ob *OrderBook) BestSell() *Order {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	level := ob.sells.peek()
	if level == nil {
		return nil
	}
	return level.peek()
}

// Match 撮合订单（由 MatchingEngine 调用）
func (ob *OrderBook) Match(order *Order) []*TradeRecord {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	records := make([]*TradeRecord, 0)
	//1.根据撮合方的订单类型获取被撮合方的队列
	var queue *PriceLevelQueue
	if order.Side == Buy {
		queue = ob.getQueueBySide(Sell)
	} else {
		queue = ob.getQueueBySide(Buy)
	}
	//2.开始尝试撮合
	for {
		// 一些检查
		level := queue.peek()
		if level == nil || order.GetStatus() == Filled {
			//被撮合方没有单可以撮合了 或者 撮合方订单已经全部交易
			break
		}
		var buyOrder, sellOrder, restingOrder *Order
		if order.Side == Buy {
			buyOrder = order         //买单,撮合方
			sellOrder = level.peek() //卖单,被撮合方
			restingOrder = sellOrder //被撮合方
		} else {
			sellOrder = order       //卖单,撮合方
			buyOrder = level.peek() //买单,被撮合方
			restingOrder = buyOrder //被撮合方
		}
		if buyOrder.Price.LessThan(sellOrder.Price) {
			//买单价格小于卖单,不能撮合
			break
		}
		//3.双方符合撮合条件,开始撮合
		now := time.Now()                                                    //记录成交时间
		tradeMount := MinAmount(buyOrder.Remaining(), sellOrder.Remaining()) //成交数量为两个单的剩余量的最小值
		buyOrder.AddFilled(tradeMount)
		sellOrder.AddFilled(tradeMount)

		//创建一次交易记录
		rec := &TradeRecord{
			BuyOrderID:  buyOrder.OrderID,
			BuyUserID:   buyOrder.UserID,
			SellOrderID: sellOrder.OrderID,
			SellUserID:  sellOrder.UserID,
			Price:       restingOrder.Price,
			Quantity:    tradeMount,
			Symbol:      order.Symbol,
			Timestamp:   now,
		}
		records = append(records, rec)

		//通知买卖订单更新状态
		buyOrder.UpdateStatusByRemaining()
		sellOrder.UpdateStatusByRemaining()

		//订单簿刷新最优订单
		ob.refresh(queue)
	}
	return records
}

// CancelOrder 撤单,已撮合的订单不能撤销
func (ob *OrderBook) CancelOrder(orderID string) bool {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	//OrderBook 内部结构需支持查找并删除某个订单
	order, queue, level := ob.findOrderByOrderIDNoLock(orderID)
	if order == nil {
		//查不到可能是已经成交
		return false
	}

	//若该订单是某个价格下的一个挂单，需要从 PriceLevelQueue 的队列中删除
	level.removeOrder(order)
	//若该价格下没有挂单了，则删除该价格节点（保持订单簿简洁）
	if level.orderNum() == 0 {
		queue.removeLevel(level)
	}
	//返回是否成功（例如已撮合的订单不能撤销）
	return true
}

// findOrderByOrderIDNoLock 根据订单ID查找订单,返回订单信息,以及所在的簿和level(内部方法不加锁)
func (ob *OrderBook) findOrderByOrderIDNoLock(orderID string) (*Order, *PriceLevelQueue, *PriceLevel) {
	queue := ob.buys
	level, order := queue.findOrderByOrderID(orderID)
	if level == nil || order == nil {
		queue = ob.sells
		level, order = queue.findOrderByOrderID(orderID)
	}
	if level == nil || order == nil {
		return nil, nil, nil
	}
	return order, queue, level
}

func (ob *OrderBook) getQueueBySide(side OrderSide) *PriceLevelQueue {
	if side == Buy {
		return ob.buys
	}
	return ob.sells
}

// refresh 刷新指定簿的最优订单
func (ob *OrderBook) refresh(queue *PriceLevelQueue) {
	level := queue.peek()
	level.checkAndPop() //检查被撮合方当前价格的Order队列头的 订单是否还有余量可交易
	queue.checkAndPop() //检查被撮合方当前价格是否还有订单
}

// 查看全部挂单（测试用）
func (ob *OrderBook) ListBuyOrders() []*Order {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	queue := ob.buys
	//ob.DebugPrintQueue(queue, "买单")

	result := make([]*Order, 0)
	for _, level := range queue.priceMap {
		result = append(result, level.orders...)
	}
	return result
}

func (ob *OrderBook) ListSellOrders() []*Order {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	queue := ob.sells
	//ob.DebugPrintQueue(queue, "卖单")

	result := make([]*Order, 0)
	for _, level := range queue.priceMap {
		result = append(result, level.orders...)
	}
	return result
}

// DebugPrintQueue 调试打印queue
func (ob *OrderBook) DebugPrintQueue(queue *PriceLevelQueue, prefix string) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s:\n", prefix))
	for _, level := range queue.priceMap {
		sb.WriteString(fmt.Sprintf("价格:%.2f, 单子:[", level.price.Float64()))
		for _, order := range level.orders {
			sb.WriteString(fmt.Sprintf("(ID:%s,qty:%.2f),", order.OrderID, order.Amount.Float64()))
		}
		sb.WriteString("]\n")
	}
	fmt.Println(sb.String())
}
