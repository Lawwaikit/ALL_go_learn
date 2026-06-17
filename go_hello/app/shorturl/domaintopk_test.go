package shorturl

import (
	"fmt"
	"testing"
)

func TestDomainTopK_InsertAndTopK(t *testing.T) {
	d := NewDomainTopK()

	// 插入一些短链记录
	d.InsertOrUpdate("a1", "https://example.com/page1", 3)
	d.InsertOrUpdate("a2", "https://example.com/page2", 5)
	d.InsertOrUpdate("a3", "https://example.com/page3", 2)
	d.InsertOrUpdate("a4", "https://example.com/page4", 5) // 同访问次数
	d.InsertOrUpdate("a5", "https://example.com/page5", 4)

	d.avl.DebugPrintTree()
	d.avl.DebugPrintInOrder()
	// 获取 Top 3
	top := d.TopK(3)
	fmt.Println(top)
	if len(top) != 3 {
		t.Fatalf("expected 3 top records, got %d", len(top))
	}

	// Top1 和 Top2 应该是访问次数为 5 的两个 URL
	if top[0].VisitCount != 5 || top[1].VisitCount != 5 {
		t.Errorf("expected top 2 visit count = 5, got %d and %d", top[0].VisitCount, top[1].VisitCount)
	}

	// Top3 应该是访问次数为 4 的 a5
	if top[2].ShortURL != "a5" {
		t.Errorf("expected a5 as top3, got %s", top[2].ShortURL)
	}
}

func TestDomainTopK_UpdateExistingURL(t *testing.T) {
	d := NewDomainTopK()

	d.InsertOrUpdate("x1", "https://example.com/pageX", 1)
	d.InsertOrUpdate("x2", "https://example.com/pageY", 2)

	// 再次更新 x1 访问次数为 10
	d.InsertOrUpdate("x1", "https://example.com/pageX", 10)

	top := d.TopK(2)
	if len(top) != 2 {
		t.Fatalf("expected 2 top records, got %d", len(top))
	}
	if top[0].ShortURL != "x1" || top[0].VisitCount != 10 {
		t.Errorf("expected x1 to be top1 with count=10, got %+v", top[0])
	}
}

func TestDomainTopK_TopKLessThanAvailable(t *testing.T) {
	d := NewDomainTopK()

	d.InsertOrUpdate("a", "https://example.com/a", 1)
	d.InsertOrUpdate("b", "https://example.com/b", 2)

	top := d.TopK(5)
	if len(top) != 2 {
		t.Errorf("expected only 2 records available, got %d", len(top))
	}
}

func TestDomainTopK_EmptyTopK(t *testing.T) {
	d := NewDomainTopK()
	top := d.TopK(3)
	if len(top) != 0 {
		t.Errorf("expected 0 results for empty topk, got %d", len(top))
	}
}

func TestDomainTopK_ReinsertSameCount(t *testing.T) {
	d := NewDomainTopK()

	d.InsertOrUpdate("a1", "https://example.com/1", 3)
	d.InsertOrUpdate("a2", "https://example.com/2", 3)
	d.InsertOrUpdate("a3", "https://example.com/3", 3)

	top := d.TopK(3)
	fmt.Println(top)
	if len(top) != 3 {
		t.Fatalf("expected 3 results, got %d", len(top))
	}

	for _, rec := range top {
		if rec.VisitCount != 3 {
			t.Errorf("expected visit count = 3, got %d", rec.VisitCount)
		}
	}
}
