package matching

import (
	"fmt"
	"github.com/shopspring/decimal"
)

type Scale = int32

type Amount struct {
	value decimal.Decimal
	scale Scale
}

// 工具：取值
func (a Amount) Decimal() decimal.Decimal { return a.value }
func (a Amount) String() string           { return a.value.String() }
func (a Amount) Scale() Scale             { return a.scale }
func (a Amount) Float64() float64 {
	f, _ := a.value.Float64()
	return f
}

// 各种构造函数

// NewAmount 工厂函数：创建并量化
func NewAmount(d decimal.Decimal, scale Scale, roundMode RoundMode) Amount {
	return Amount{
		value: quantize(d, scale, roundMode),
		scale: scale,
	}
}

// ToAsset 统一转换为某个资产的 Scale
func (a Amount) ToAsset(assetConfig AssetConfig) Amount {
	if a.scale > assetConfig.Scale {
		panic(fmt.Sprintf("cannot convert scale %d to %d", a.scale, assetConfig.Scale))
	}
	return Amount{
		value: a.value.RoundBank(assetConfig.Scale),
		scale: assetConfig.Scale,
	}
}

// 运算:加减乘除（保持量化规则）

func (a Amount) Add(b Amount) Amount {
	assertSameScale(a, b)
	return Amount{a.value.Add(b.value), a.scale}
}

func (a Amount) Sub(b Amount) Amount {
	assertSameScale(a, b)
	return Amount{a.value.Sub(b.value), a.scale}
}

func (a Amount) Mul(b Amount, resultScale Scale, roundMode RoundMode) Amount {
	return Amount{
		value: quantize(a.value.Mul(b.value), resultScale, roundMode),
		scale: resultScale,
	}
}

func (a Amount) Div(b Amount, resultScale Scale, roundMode RoundMode) Amount {
	return Amount{
		value: quantize(a.value.Div(b.value), resultScale, roundMode),
		scale: resultScale,
	}
}

// 各种比较函数

func (a Amount) GreaterThan(b Amount) bool {
	assertSameScale(a, b)
	return a.value.GreaterThan(b.value)
}
func (a Amount) GreaterThanOrEqual(b Amount) bool {
	assertSameScale(a, b)
	return a.value.GreaterThanOrEqual(b.value)
}
func (a Amount) LessThan(b Amount) bool {
	assertSameScale(a, b)
	return a.value.LessThan(b.value)
}
func (a Amount) LessThanOrEqual(b Amount) bool {
	assertSameScale(a, b)
	return a.value.LessThanOrEqual(b.value)
}
func (a Amount) Equal(b Amount) bool {
	assertSameScale(a, b)
	return a.value.Equal(b.value)
}

// CmpDifScale 比较不同精度的Amount, 比较时，自动转换到更高精度的一方
//
//	-1 if a <  b
//	 0 if a == b
//	+1 if a >  b
func (a Amount) CmpDifScale(b Amount) int {
	if a.scale == b.scale {
		return a.value.Cmp(b.value)
	}
	// 转换到更高的精度
	maxScale := max(a.scale, b.scale)
	av := a.value.RoundBank(maxScale)
	bv := b.value.RoundBank(maxScale)
	return av.Cmp(bv)
}

func (a Amount) NotEqual(b Amount) bool { return !a.value.Equal(b.value) }
func (a Amount) IsZero() bool           { return a.value.IsZero() }
func (a Amount) IsPositive() bool       { return a.value.IsPositive() }
func (a Amount) IsNegative() bool       { return a.value.IsNegative() }

// 自增等函数

func (a *Amount) SelfAdd(b Amount) {
	assertSameScale(*a, b)
	a.value = a.value.Add(b.value)
}
func (a *Amount) SelfSub(b Amount) {
	assertSameScale(*a, b)
	a.value = a.value.Sub(b.value)
}
func (a *Amount) SelfMul(b Amount, resultScale Scale, roundMode RoundMode) {
	a.value = quantize(a.value.Mul(b.value), resultScale, roundMode)
	a.scale = resultScale
}
func (a *Amount) SelfDiv(b Amount, resultScale Scale, roundMode RoundMode) {
	a.value = quantize(a.value.Div(b.value), resultScale, roundMode)
	a.scale = resultScale
}

func MaxAmount(a, b Amount) Amount {
	if a.GreaterThan(b) {
		return Amount{value: a.value, scale: a.scale}
	} else {
		return Amount{value: b.value, scale: a.scale}
	}
}

func MinAmount(a, b Amount) Amount {
	if a.LessThan(b) {
		return Amount{value: a.value, scale: a.scale}
	} else {
		return Amount{value: b.value, scale: a.scale}
	}
}

type RoundMode string

const (
	RoundDown   RoundMode = "RoundDown"   //向下取整:最保守,避免凭空多给用户。多用于金额/余额
	RoundHalfUp RoundMode = "RoundHalfUp" //四舍五入:常用于报价显示,但不一定适合结算
)

func assertSameScale(a, b Amount) {
	if a.scale != b.scale {
		panic(fmt.Sprintf("scale mismatch: %d vs %d", a.scale, b.scale))
	}
}

func quantize(d decimal.Decimal, scale Scale, mode RoundMode) decimal.Decimal {
	switch mode {
	case RoundDown:
		return d.Truncate(scale)
	case RoundHalfUp:
		return d.Round(scale)
	default:
		panic("unsupported rounding mode")
	}
}
