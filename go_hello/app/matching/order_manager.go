package matching

import "sync"

type OrderManager struct {
	orders  map[string]*Order   // 所有订单,订单ID->订单
	userMap map[string][]*Order // 用户ID -> 订单列表

	mu sync.RWMutex
}

func NewOrderManager() *OrderManager {
	return &OrderManager{
		orders:  make(map[string]*Order),
		userMap: make(map[string][]*Order),
	}
}

// AddOrder 保存订单信息
func (om *OrderManager) AddOrder(order *Order) {
	om.mu.Lock()
	defer om.mu.Unlock()

	om.orders[order.OrderID] = order
	om.userMap[order.UserID] = append(om.userMap[order.UserID], order)
}

// GetOrder 根据订单ID获取订单
func (om *OrderManager) GetOrder(orderID string) *Order {
	om.mu.RLock()
	defer om.mu.RUnlock()

	return om.orders[orderID]
}

// GetUserOrders 查询用户所有订单
func (om *OrderManager) GetUserOrders(userID string) []*Order {
	om.mu.RLock()
	defer om.mu.RUnlock()

	return om.userMap[userID]
}

// GetUserOrdersByStatus 查询用户的订单（按状态过滤）
func (om *OrderManager) GetUserOrdersByStatus(userID string, status OrderStatus) []*Order {
	om.mu.RLock()
	defer om.mu.RUnlock()

	orders := make([]*Order, 0)
	for _, o := range om.userMap[userID] {
		if o.GetStatus() == status {
			orders = append(orders, o)
		}
	}
	return orders
}
