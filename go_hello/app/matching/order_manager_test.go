// order_manager_test.go
package matching

import (
	"fmt"
	"github.com/shopspring/decimal"
	"sync"
	"testing"
	"time"
)

// 生成测试用 Order
func newTestOrder(userID string, symbol Symbol, side OrderSide, price, amount float64) *Order {
	return &Order{
		OrderID:       generateTestOrderID(),
		UserID:        userID,
		Symbol:        symbol,
		Side:          side,
		Price:         NewAmount(decimal.NewFromFloat(price), symbol.PriceScale, RoundHalfUp),
		Amount:        NewAmount(decimal.NewFromFloat(amount), symbol.AmountScale, RoundHalfUp),
		Filled:        NewAmount(decimal.NewFromFloat(0), symbol.AmountScale, RoundHalfUp),
		TimeStamp:     time.Now(),
		Status:        Pending,
		FrozenBalance: NewAmount(decimal.NewFromFloat(0), symbol.QuoteScale, RoundDown),
	}
}

// 生成测试用 OrderID（简化）
var orderIDSeq int64
var orderIDMutex sync.Mutex

func generateTestOrderID() string {
	orderIDMutex.Lock()
	defer orderIDMutex.Unlock()

	orderIDSeq++
	return "TORD" + fmt.Sprint(orderIDSeq)
}

func TestOrderManager_AddAndGetOrder(t *testing.T) {
	om := NewOrderManager()
	order := newTestOrder("u1", testBtcUsdtSymbol, Buy, 100, 1)
	om.AddOrder(order)

	// 1. 测试 GetOrder
	got := om.GetOrder(order.OrderID)
	if got == nil {
		t.Fatalf("GetOrder returned nil")
	}
	if got.OrderID != order.OrderID || got.UserID != "u1" {
		t.Errorf("GetOrder mismatch: got %+v", got)
	}

	// 2. 测试不存在的订单
	if om.GetOrder("non-exist") != nil {
		t.Errorf("GetOrder should return nil for non-existent order")
	}
}

func TestOrderManager_GetUserOrders(t *testing.T) {
	om := NewOrderManager()

	// 添加两个订单
	o1 := newTestOrder("u1", testBtcUsdtSymbol, Buy, 100, 1)
	o2 := newTestOrder("u1", testBtcUsdtSymbol, Buy, 100, 1)
	om.AddOrder(o1)
	om.AddOrder(o2)

	orders := om.GetUserOrders("u1")
	if len(orders) != 2 {
		t.Errorf("expected 2 orders, got %d", len(orders))
	}

	// 查询不存在的用户
	orders = om.GetUserOrders("uX")
	if len(orders) != 0 {
		t.Errorf("expected 0 orders for non-existent user, got %d", len(orders))
	}
}

func TestOrderManager_GetUserOrdersByStatus(t *testing.T) {
	om := NewOrderManager()
	o1 := newTestOrder("u1", testBtcUsdtSymbol, Buy, 100, 1)
	o2 := newTestOrder("u1", testBtcUsdtSymbol, Buy, 100, 1)
	o2.SetStatus(Filled)
	o3 := newTestOrder("u1", testBtcUsdtSymbol, Buy, 100, 1)
	om.AddOrder(o1)
	om.AddOrder(o2)
	om.AddOrder(o3)

	// 查询 Pending 状态
	pendingOrders := om.GetUserOrdersByStatus("u1", Pending)
	if len(pendingOrders) != 2 {
		t.Errorf("expected 2 pending orders, got %d", len(pendingOrders))
	}

	// 查询 Filled 状态
	filledOrders := om.GetUserOrdersByStatus("u1", Filled)
	if len(filledOrders) != 1 {
		t.Errorf("expected 1 filled order, got %d", len(filledOrders))
	}

	// 查询不存在的用户
	noOrders := om.GetUserOrdersByStatus("uX", Pending)
	if len(noOrders) != 0 {
		t.Errorf("expected 0 orders for non-existent user, got %d", len(noOrders))
	}
}
