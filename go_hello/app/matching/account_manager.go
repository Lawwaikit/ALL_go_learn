package matching

import (
	"errors"
	"github.com/shopspring/decimal"
	"sync"
)

// AssetBalance 单币种余额结构
type AssetBalance struct {
	Asset     Asset
	Available Amount //可用
	Frozen    Amount //冻结
}

// Freeze 冻结指定金额,money会自动转换为asset精度
func (ab *AssetBalance) Freeze(money Amount) bool {
	cfg, _ := globalMarket.GetAssetConfig(ab.Asset)
	money = money.ToAsset(cfg)

	if money.IsNegative() || ab.Available.LessThan(money) {
		return false
	}
	ab.Available.SelfSub(money)
	ab.Frozen.SelfAdd(money)
	return true
}

// Unfreeze 解冻指定金额,money会自动转换为asset精度
func (ab *AssetBalance) Unfreeze(money Amount) bool {
	cfg, _ := globalMarket.GetAssetConfig(ab.Asset)
	money = money.ToAsset(cfg)

	if money.IsNegative() || ab.Frozen.LessThan(money) {
		return false
	}
	ab.Frozen.SelfSub(money)
	ab.Available.SelfAdd(money)
	return true
}

// AccountManager 用户资产管理系统
type AccountManager struct {
	balances    map[string]map[Asset]*AssetBalance
	balancesMu  sync.RWMutex // 只保护 balances 的结构，不保护内部资金
	lockManager *LockManager //管理 userID|asset 的锁
}

// NewAccountManager 创建用户资产管理系统
func NewAccountManager() *AccountManager {
	return &AccountManager{
		balances:    make(map[string]map[Asset]*AssetBalance),
		lockManager: &LockManager{},
	}
}

// Deposit 给用户充值某种资产
func (am *AccountManager) Deposit(userID string, asset Asset, amount Amount) error {
	key := am.lockManager.MakeKey(userID, asset)
	am.lockManager.Lock(key)
	defer am.lockManager.Unlock(key)

	balance := am.ensureBalance(userID, asset)

	cfg, _ := globalMarket.GetAssetConfig(balance.Asset)
	balance.Available.SelfAdd(amount.ToAsset(cfg))
	return nil
}

// Withdraw 给用户提现某种资产
func (am *AccountManager) Withdraw(userID string, asset Asset, amount Amount) error {
	key := am.lockManager.MakeKey(userID, asset)
	am.lockManager.Lock(key)
	defer am.lockManager.Unlock(key)

	balance := am.ensureBalance(userID, asset)
	if balance.Available.LessThan(amount) {
		return errors.New("insufficient funds")
	}

	cfg, _ := globalMarket.GetAssetConfig(balance.Asset)
	balance.Available.SelfSub(amount.ToAsset(cfg))
	return nil
}

// GetBalance 获取某用户某币种的余额(线程安全)
func (am *AccountManager) GetBalance(userID string, asset string) *AssetBalance {
	key := am.lockManager.MakeKey(userID, asset)
	am.lockManager.Lock(key)
	defer am.lockManager.Unlock(key)

	return am.ensureBalance(userID, asset)
}

// ApplyTrade 根据成交记录修改买方和卖方的资产
func (am *AccountManager) ApplyTrade(tr *TradeRecord, buyOrder *Order, sellOrder *Order) {
	locksKey := []string{
		am.lockManager.MakeKey(tr.BuyUserID, tr.Symbol.Quote),
		am.lockManager.MakeKey(tr.BuyUserID, tr.Symbol.Base),
		am.lockManager.MakeKey(tr.SellUserID, tr.Symbol.Base),
		am.lockManager.MakeKey(tr.SellUserID, tr.Symbol.Quote),
	}
	am.lockManager.WithLocks(locksKey, func() {
		quantity := tr.Quantity
		//计算交易金额,向下取整
		tradePrice := tr.Price.Mul(quantity, tr.Symbol.QuoteScale, RoundDown)

		//获取交易对币种配置
		baseCfg, _ := globalMarket.GetAssetConfig(tr.Symbol.Base)
		quoteCfg, _ := globalMarket.GetAssetConfig(tr.Symbol.Quote)

		// 买方账户变动
		am.ensureBalance(tr.BuyUserID, tr.Symbol.Quote).Frozen.SelfSub(tradePrice.ToAsset(quoteCfg))
		am.ensureBalance(tr.BuyUserID, tr.Symbol.Base).Available.SelfAdd(quantity.ToAsset(baseCfg))
		// 修改买单的冻结资金
		buyOrder.UnfreezeBalance(tradePrice)

		// 卖方账户变动
		am.ensureBalance(tr.SellUserID, tr.Symbol.Base).Frozen.SelfSub(quantity.ToAsset(baseCfg))
		am.ensureBalance(tr.SellUserID, tr.Symbol.Quote).Available.SelfAdd(tradePrice.ToAsset(quoteCfg))
		// 修改卖单的冻结资产
		sellOrder.UnfreezeBalance(NewAmount(quantity.Decimal(), tr.Symbol.QuoteScale, RoundDown))

		// 计算买单是否需要归还多余冻结资金
		am.unfreezeNoLock(buyOrder, tr, false)
	})

}

// CheckAndFreeze 下单前验证 + 冻结
func (am *AccountManager) CheckAndFreeze(order *Order) bool {
	var asset string
	var needFrozen Amount
	if order.Side == Buy {
		asset = order.Symbol.Quote
		needFrozen = order.Price.Mul(order.Amount, order.Symbol.QuoteScale, RoundDown)
	} else {
		asset = order.Symbol.Base
		needFrozen = NewAmount(order.Amount.Decimal(), order.Symbol.QuoteScale, RoundDown)
	}
	balance := am.ensureBalance(order.UserID, asset)
	//尝试冻结资金,判断资金是否足够
	key := am.lockManager.MakeKey(order.UserID, asset)
	am.lockManager.Lock(key)
	defer am.lockManager.Unlock(key)

	if !balance.Freeze(needFrozen) {
		return false
	}
	//订单记录冻结资金
	order.FreezeBalance(needFrozen)
	return true
}

// CancelUnfreeze 订单取消,解冻资产
func (am *AccountManager) CancelUnfreeze(order *Order) bool {
	var asset string
	if order.Side == Buy {
		asset = order.Symbol.Quote
	} else {
		asset = order.Symbol.Base
	}
	key := am.lockManager.MakeKey(order.UserID, asset)
	am.lockManager.Lock(key)
	defer am.lockManager.Unlock(key)
	res := am.unfreezeNoLock(order, nil, true)
	return res

}

// unfreezeNoLock 解冻资产,内部方法不加锁
func (am *AccountManager) unfreezeNoLock(order *Order, trade *TradeRecord, isCancel bool) bool {
	// 初始化赋值
	var balance *AssetBalance
	if order.Side == Buy {
		balance = am.ensureBalance(order.UserID, order.Symbol.Quote)
	} else {
		balance = am.ensureBalance(order.UserID, order.Symbol.Base)
	}

	if isCancel {
		// 撤单 退还剩余所有冻结资金
		refund := order.GetFrozenBalance() //需要退款的资金
		ok := balance.Unfreeze(refund)
		if !ok {
			return false
		}
		order.UnfreezeBalance(refund)
	} else if order.Side == Buy {
		if trade != nil {
			//成交记录会记录交易金额,买方需归还解冻
			//如挂单100*3,交易90*2, 此时需返还解冻(100挂单价-90成交价)*2成交数量,
			// 挂单价是否会小于成交价? 对买方来说
			// - 买方先挂单,卖单撮合,成交价为 买方挂单价, (买方)挂单价=成交价
			// - 卖方先挂单,买单撮合,成交价为 卖方挂单价, 撮合时,买单价<=卖单价, 所以, (买方)挂单价<=卖单价=成交价

			//		(order.Price - trade.Price) * trade.Quantity
			overFrozen := order.Price.Sub(trade.Price).Mul(trade.Quantity, trade.Symbol.QuoteScale, RoundDown)
			if overFrozen.IsPositive() {
				ok := balance.Unfreeze(overFrozen)
				if !ok {
					return false
				}
				order.UnfreezeBalance(overFrozen)
			}
		}
	}
	return true
}

// 确保用户的 AssetBalance 存在
func (am *AccountManager) ensureBalance(userID, asset string) *AssetBalance {
	am.balancesMu.Lock()
	defer am.balancesMu.Unlock()

	if _, ok := am.balances[userID]; !ok {
		am.balances[userID] = make(map[Asset]*AssetBalance)
	}
	if _, ok := am.balances[userID][asset]; !ok {
		cfg, _ := globalMarket.GetAssetConfig(asset)
		am.balances[userID][asset] = &AssetBalance{
			Asset:     cfg.Asset,
			Available: NewAmount(decimal.NewFromFloat(0), cfg.Scale, RoundDown),
			Frozen:    NewAmount(decimal.NewFromFloat(0), cfg.Scale, RoundDown),
		}
	}
	return am.balances[userID][asset]
}
