package base62

import (
	"testing"
)

// 测试编码正确性（可读性 + 不重复 + 有规律）
func TestEncode_BaseCases(t *testing.T) {
	cases := []struct {
		input    uint64
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{10, "A"},
		{61, "z"},
		{62, "10"},
		{63, "11"},
		{124, "20"},
		{3843, "zz"},
		{238327, "zzz"},
	}

	for _, c := range cases {
		got := Encode(c.input)
		if got != c.expected {
			t.Errorf("Encode(%d) = %s; want %s", c.input, got, c.expected)
		}
	}
}

// 测试递增是否总是唯一
func TestEncode_Uniqueness(t *testing.T) {
	seen := make(map[string]bool)
	var max uint64 = 100000
	for i := uint64(0); i <= max; i++ {
		code := Encode(i)
		if seen[code] {
			t.Errorf("Encode produced duplicate result for input %d: %s", i, code)
		}
		seen[code] = true
	}
}

// 测试边界值
func TestEncode_EdgeCases(t *testing.T) {
	// 较大的数字
	large := uint64(1)<<63 - 1 // MaxInt64
	result := Encode(large)
	if result == "" {
		t.Errorf("Encode failed for large number %d", large)
	}
}
