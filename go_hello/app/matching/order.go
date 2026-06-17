package matching

import (
	"fmt"
	"sync"
	"time"
)

type OrderSide string
type OrderStatus int

const (
	Buy  OrderSide = "Buy"
	Sell OrderSide = "Sell"
)
const (
	Pending       OrderStatus = iota
	PartialFilled             // 部分成交
	Filled                    // 全部成交
	Cancelled                 //已取消
)

func (s OrderStatus) String() string {
	switch s {
	case Pending:
		return "Pending"
	case PartialFilled:
		return "PartialFilled"
	case Filled:
		return "Filled"
	case Cancelled:
		return "Cancelled"
	default:
		return "Unknown"
	}
}

type Order struct {
	OrderID   string
	UserID    string
	Symbol    Symbol // 新增字段,交易对
	Side      OrderSide
	Price     Amount
	Amount    Amount //初始下单数量
	Filled    Amount //已成交数量
	TimeStamp time.Time
	Status    OrderStatus

	FrozenBalance Amount // 冻结了用户的资金

	mu sync.RWMutex
}

func (o *Order) String() string {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return fmt.Sprintf("Order:[ID:%s, Sym:%s, Side:%s, Price:%f, Amount:%f, Filled:%f, Stat:%s, FroBal:%f]",
		o.OrderID, o.Symbol.String(), o.Side, o.Price.Float64(), o.Amount.Float64(), o.Filled.Float64(), o.Status.String(), o.FrozenBalance.Float64())
}

func (o *Order) GetFilled() Amount {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.Filled
}

func (o *Order) GetStatus() OrderStatus {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.Status
}

func (o *Order) GetFrozenBalance() Amount {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.FrozenBalance
}

// AddFilled 增加成交量
func (o *Order) AddFilled(Filled Amount) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.Filled.SelfAdd(Filled)
}

func (o *Order) SetStatus(s OrderStatus) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.setStatusNoLock(s)
}

// FreezeBalance 订单增加冻结资金
func (o *Order) FreezeBalance(money Amount) bool {
	o.mu.Lock()
	defer o.mu.Unlock()

	if money.IsNegative() {
		return false
	}
	o.FrozenBalance.SelfAdd(money)
	return true
}

// UnfreezeBalance 订单减少冻结资金(即订单解冻资金)
func (o *Order) UnfreezeBalance(money Amount) bool {
	o.mu.Lock()
	defer o.mu.Unlock()

	if money.IsNegative() || o.FrozenBalance.LessThan(money) {
		return false
	}
	o.FrozenBalance.SelfSub(money)
	return true
}

// Remaining 获取剩余的成交量
func (o *Order) Remaining() Amount {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.Amount.Sub(o.Filled)
}

// UpdateStatusByRemaining 订单根据剩余的交易数量更新订单状态
func (o *Order) UpdateStatusByRemaining() {
	o.mu.Lock()
	defer o.mu.Unlock()

	remaining := o.Amount.Sub(o.Filled)
	switch {
	case remaining.IsZero():
		//全部成交
		o.setStatusNoLock(Filled)
	case remaining.LessThan(o.Amount):
		//部分成交
		o.setStatusNoLock(PartialFilled)
	default:
		//未成交过
		o.setStatusNoLock(Pending)
	}
}

func (o *Order) setStatusNoLock(s OrderStatus) {
	if o.Status == Filled || o.Status == Cancelled {
		return // 终态不可更改
	}
	o.Status = s
}
