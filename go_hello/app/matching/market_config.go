package matching

import (
	"fmt"
	"sync"
)

// ====== 基础类型 ======

type Asset = string

const (
	BTC  Asset = "BTC"
	ETH  Asset = "ETH"
	USDT Asset = "USDT"

	// AssetDefaultScale Asset的默认精度
	AssetDefaultScale Scale = 8
)

// AssetConfig 币种配置
type AssetConfig struct {
	Asset Asset
	Scale Scale // 币种支持的最大小数位
}

// Symbol 交易对
type Symbol struct {
	Base        Asset // 基础币种 (如 BTC)
	Quote       Asset // 计价币种 (如 USDT)
	PriceScale  Scale // 价格小数位
	AmountScale Scale // 数量小数位
	QuoteScale  Scale // 金额小数位 (一般 = PriceScale + AmountScale)
}

func (s Symbol) String() string {
	return s.Key()
}

func (s Symbol) Key() string {
	return fmt.Sprintf("%s/%s", s.Base, s.Quote)
}

func MakeSymbolKey(base Asset, quote Asset) string {
	return fmt.Sprintf("%s/%s", base, quote)
}

// MarketConfig ====== 管理器 ======
type MarketConfig struct {
	assets  map[Asset]AssetConfig
	symbols map[string]Symbol
	mu      sync.RWMutex
}

// 全局唯一实例（可选）
var globalMarket = NewMarketConfig()

// NewMarketConfig 初始化 MarketConfig
func NewMarketConfig() *MarketConfig {
	return &MarketConfig{
		assets:  make(map[Asset]AssetConfig),
		symbols: make(map[string]Symbol),
	}
}

// RegisterAsset 注册币种
func (mc *MarketConfig) RegisterAsset(cfg AssetConfig) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if _, exists := mc.assets[cfg.Asset]; exists {
		return fmt.Errorf("asset %s already exists", cfg.Asset)
	}
	if cfg.Scale <= 0 {
		cfg.Scale = AssetDefaultScale
	}
	mc.assets[cfg.Asset] = cfg
	return nil
}

// GetAssetConfig 获取币种配置
func (mc *MarketConfig) GetAssetConfig(asset Asset) (AssetConfig, bool) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	cfg, ok := mc.assets[asset]
	if !ok {
		panic(fmt.Sprintf("asset %s not found", asset))
	}
	return cfg, ok
}

// RegisterSymbol 注册交易对
func (mc *MarketConfig) RegisterSymbol(sym Symbol) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	key := MakeSymbolKey(sym.Base, sym.Quote)
	if _, exists := mc.symbols[key]; exists {
		return fmt.Errorf("symbol %s already exists", key)
	}

	// 校验 Base/Quote 存在
	baseCfg, ok := mc.assets[sym.Base]
	if !ok {
		return fmt.Errorf("base asset %s not found", sym.Base)
	}
	quoteCfg, ok := mc.assets[sym.Quote]
	if !ok {
		return fmt.Errorf("quote asset %s not found", sym.Quote)
	}

	// 校验 QuoteScale <= quote asset scale
	if sym.QuoteScale > quoteCfg.Scale {
		return fmt.Errorf("symbol %s quote scale %d exceeds asset %s scale %d",
			key, sym.QuoteScale, sym.Quote, quoteCfg.Scale)
	}

	// 校验 AmountScale <= base asset scale
	if sym.AmountScale > baseCfg.Scale {
		return fmt.Errorf("symbol %s amount scale %d exceeds asset %s scale %d",
			key, sym.AmountScale, sym.Base, baseCfg.Scale)
	}

	mc.symbols[key] = sym
	return nil
}

// GetSymbol 获取交易对配置
func (mc *MarketConfig) GetSymbol(base, quote Asset) (Symbol, bool) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	sym, ok := mc.symbols[MakeSymbolKey(base, quote)]
	return sym, ok
}

// GetAllSymbols 获取所有交易对
func (mc *MarketConfig) GetAllSymbols() []Symbol {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	var result = make([]Symbol, 0)
	for _, symbol := range mc.symbols {
		result = append(result, symbol)
	}
	return result
}

// GetAllAssetConfig 获取所有币种配置
func (mc *MarketConfig) GetAllAssetConfig() []AssetConfig {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	var result = make([]AssetConfig, 0)
	for _, cfg := range mc.assets {
		result = append(result, cfg)
	}
	return result
}

// GetAllAsset 获取所有币种配置
func (mc *MarketConfig) GetAllAsset() []Asset {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	var result = make([]Asset, 0)
	for asset, _ := range mc.assets {
		result = append(result, asset)
	}
	return result
}

// ====== 可选：从配置文件加载 ======
// 后续可扩展读取 json/yaml，统一调用 RegisterAsset / RegisterSymbol

func (mc *MarketConfig) LoadFromFile(path string) error {
	// TODO: 实现配置文件解析
	// - 解析文件
	// - 遍历注册 Asset 和 Symbol
	return nil
}

// ====== 测试数据 ======

var testMarketConfig = InitDefaultMarket()

var testBtcConfig, _ = testMarketConfig.GetAssetConfig(BTC)
var testEthConfig, _ = testMarketConfig.GetAssetConfig(ETH)
var testUsdtConfig, _ = testMarketConfig.GetAssetConfig(USDT)

var testBtcUsdtSymbol, _ = testMarketConfig.GetSymbol(BTC, USDT)
var testEthUsdtSymbol, _ = testMarketConfig.GetSymbol(ETH, USDT)

func InitDefaultMarket() *MarketConfig {
	mc := NewMarketConfig()

	// 注册币种
	_ = mc.RegisterAsset(AssetConfig{Asset: BTC, Scale: 8})
	_ = mc.RegisterAsset(AssetConfig{Asset: ETH, Scale: 8})
	_ = mc.RegisterAsset(AssetConfig{Asset: USDT, Scale: 8})

	// 注册交易对
	_ = mc.RegisterSymbol(Symbol{
		Base:        BTC,
		Quote:       USDT,
		PriceScale:  2,
		AmountScale: 6,
		QuoteScale:  8,
	})
	_ = mc.RegisterSymbol(Symbol{
		Base:        ETH,
		Quote:       USDT,
		PriceScale:  2,
		AmountScale: 6,
		QuoteScale:  8,
	})

	return mc
}
