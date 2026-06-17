package shorturl

import "testing"

func TestVisitCounter_BasicFlow(t *testing.T) {
	vc := NewVisitCounter()

	// 模拟访问
	vc.Visit("abc123", "https://example.com/page1")
	vc.Visit("abc123", "https://example.com/page1")
	vc.Visit("def456", "https://example.com/page2")
	vc.Visit("ghi789", "https://example.com/page3")
	vc.Visit("ghi789", "https://example.com/page3")
	vc.Visit("ghi789", "https://example.com/page3")

	// 测试访问次数
	if count := vc.GetVisitCount("abc123"); count != 2 {
		t.Errorf("expected 2 visits for abc123, got %d", count)
	}

	// 测试 TopK
	top := vc.TopK("example.com", 2)
	if len(top) != 2 {
		t.Fatalf("expected 2 top records, got %d", len(top))
	}
	if top[0].ShortURL != "ghi789" || top[0].VisitCount != 3 {
		t.Errorf("expected ghi789 to be top, got %+v", top[0])
	}
	if top[1].ShortURL != "abc123" {
		t.Errorf("expected abc123 to be second top, got %+v", top[1])
	}
}
