package matching

import (
	"github.com/shopspring/decimal"
	"testing"
)

func quickAmount(money float64, asset Asset) Amount {
	cfg, _ := testMarketConfig.GetAssetConfig(asset)
	amount := NewAmount(decimal.NewFromFloat(money), cfg.Scale, RoundDown)
	return amount
}

func assertAvailable(t *testing.T, am *AccountManager, user, asset string, avail float64) {
	b := am.GetBalance(user, asset)
	availAm := quickAmount(avail, asset)
	if !b.Available.Equal(availAm) {
		t.Errorf("balance mismatch for user=%s asset=%s: got avail=%v, want avail=%v",
			user, asset, b.Available.Float64(), avail)
	}
}

func assertFrozen(t *testing.T, am *AccountManager, user, asset string, frozen float64) {
	b := am.GetBalance(user, asset)
	frozenAm := quickAmount(frozen, asset)
	if b.Frozen.NotEqual(frozenAm) {
		t.Errorf("balance mismatch for user=%s asset=%s: got frozen=%v, want frozen=%v",
			user, asset, b.Frozen.Float64(), frozen)
	}
}

func TestAccountManager_DepositAndGetBalance(t *testing.T) {
	am := NewAccountManager()

	am.Deposit("U1", USDT, quickAmount(10000, USDT))
	am.Deposit("U2", USDT, quickAmount(2000, USDT))

	assertAvailable(t, am, "U1", USDT, 10000)
	assertAvailable(t, am, "U2", USDT, 2000)
}
func TestFreezeBalance_BuyOrder(t *testing.T) {
	am := NewAccountManager()
	am.Deposit("U1", USDT, quickAmount(1000, USDT))
	order := newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 2)
	ok := am.CheckAndFreeze(order)
	if !ok {
		t.Fatal("CheckAndFreeze failed")
	}

	assertFrozen(t, am, "U1", USDT, 200)
	assertAvailable(t, am, "U1", USDT, 800)
}

func TestUnfreezeBalance_CancelOrder(t *testing.T) {
	am := NewAccountManager()
	asset := USDT

	am.Deposit("U1", USDT, quickAmount(1000, asset))

	order := newTestOrder("U1", testBtcUsdtSymbol, Buy, 100, 2)
	am.CheckAndFreeze(order)

	// 假设成交 1 个，价格为 90
	order.Filled = quickAmount(1.0, asset)
	order.FrozenBalance = quickAmount(110, asset) // 剩余冻结
	am.ensureBalance("U1", USDT).Frozen.SelfSub(quickAmount(90, USDT))
	am.ensureBalance("U1", BTC).Available.Add(quickAmount(1.0, BTC))

	am.CancelUnfreeze(order)

	assertFrozen(t, am, "U1", USDT, 0)
	assertAvailable(t, am, "U1", USDT, 910)

}

func TestFreezeBalance_SellOrder(t *testing.T) {
	am := NewAccountManager()
	am.Deposit("U1", BTC, quickAmount(5, BTC))

	order := newTestOrder("U1", testBtcUsdtSymbol, Sell, 100, 3)
	ok := am.CheckAndFreeze(order)
	if !ok {
		t.Fatal("CheckAndFreeze failed")
	}
	assertFrozen(t, am, "U1", BTC, 3)
	assertAvailable(t, am, "U1", BTC, 2)
}

func TestUnfreezeAsset_CancelSell(t *testing.T) {
	am := NewAccountManager()
	asset := BTC

	am.Deposit("U1", BTC, quickAmount(5, BTC))

	order := newTestOrder("U1", testBtcUsdtSymbol, Sell, 100, 3)
	am.CheckAndFreeze(order)

	// 假设部分成交 1 单
	order.Amount = quickAmount(2, asset)
	order.FrozenBalance = quickAmount(2, asset)
	am.ensureBalance("U1", BTC).Frozen.SelfSub(quickAmount(1, asset))

	am.CancelUnfreeze(order)

	assertFrozen(t, am, "U1", BTC, 0)
	assertAvailable(t, am, "U1", BTC, 4)
}
