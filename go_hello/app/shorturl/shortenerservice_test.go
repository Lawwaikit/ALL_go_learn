package shorturl

import "testing"

func TestShortenerService_ResolveAndStats(t *testing.T) {
	svc := NewShortenerService()

	long := "https://example.com/page1"
	short := svc.Shorten(long)

	// 模拟访问 3 次
	for i := 0; i < 3; i++ {
		url, ok := svc.Resolve(short)
		if !ok || url != long {
			t.Errorf("Resolve failed: got %s", url)
		}
	}

	count := svc.GetVisitCount(short)
	if count != 3 {
		t.Errorf("expected 3 visits, got %d", count)
	}

	// 再添加其他 URL
	svc.Shorten("https://example.com/page2")
	svc.Visit("nonexist") // 应该无异常

	top := svc.TopK("example.com", 2)
	if len(top) < 1 || top[0].ShortURL != short {
		t.Errorf("expected top1 to be %s, got %+v", short, top)
	}
}
