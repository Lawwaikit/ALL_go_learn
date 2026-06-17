package cache

import (
	"testing"
	"time"
)

// 基础哈希函数
func stringHash(key string) int {
	hash := 0
	for _, c := range key {
		hash = hash*31 + int(c)
	}
	return hash
}

// TestLRUBasic 测试基础插入 + Get + 淘汰
func TestLRUBasic(t *testing.T) {
	cache := NewLRUCache[string, string](2, stringHash, 0)

	cache.Put("a", "apple", 0)
	cache.Put("b", "banana", 0)

	if val, ok := cache.Get("a"); !ok || val != "apple" {
		t.Errorf("expected 'apple', got %v", val)
	}

	cache.Put("c", "cherry", 0) // 应该淘汰 b

	if _, ok := cache.Get("b"); ok {
		t.Errorf("expected 'b' to be evicted")
	}
}

// TestLRUTTL 测试过期机制
func TestLRUTTL(t *testing.T) {
	cache := NewLRUCache[string, string](2, stringHash, 0)

	cache.Put("a", "apple", 500*time.Millisecond)
	time.Sleep(1 * time.Second)

	if _, ok := cache.Get("a"); ok {
		t.Errorf("expected 'a' to be expired")
	}
}

// TestLRUDelete 测试删除功能
func TestLRUDelete(t *testing.T) {
	cache := NewLRUCache[string, string](2, stringHash, 0)

	cache.Put("a", "apple", 0)
	cache.Delete("a")

	if _, ok := cache.Get("a"); ok {
		t.Errorf("expected 'a' to be deleted")
	}
}

// TestLRUUpdateAndRefresh 测试更新值 + 移动到头部
func TestLRUUpdateAndRefresh(t *testing.T) {
	cache := NewLRUCache[string, string](2, stringHash, 0)

	cache.Put("a", "apple", 0)
	cache.Put("b", "banana", 0)

	cache.Get("a") // 访问 a，使其为最近使用

	cache.Put("c", "cherry", 0) // 淘汰 b

	if _, ok := cache.Get("b"); ok {
		t.Errorf("expected 'b' to be evicted after a was refreshed")
	}

	cache.Put("a", "apricot", 0) // 更新值
	if val, ok := cache.Get("a"); !ok || val != "apricot" {
		t.Errorf("expected updated 'a' to be 'apricot', got %v", val)
	}
}
