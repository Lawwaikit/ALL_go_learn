package cache

import (
	"fmt"
	"testing"
)

func TestBasicPutGet(t *testing.T) {
	cache := NewLFUCache(2)
	cache.Put(1, 10)
	cache.Put(2, 20)

	if v, _ := cache.Get(1); v != 10 {
		t.Errorf("Expected 10, got %d", v)
	}

	fmt.Println("\ncache.Put(3, 30)")
	fmt.Println()
	cache.Put(3, 30) // 应该淘汰 key=2

	if v, _ := cache.Get(2); v != -1 {
		t.Errorf("Expected -1 for key 2, got %d", v)
	}

	if v, _ := cache.Get(3); v != 30 {
		t.Errorf("Expected 30, got %d", v)
	}
}

func TestFrequencyUpdate(t *testing.T) {
	cache := NewLFUCache(2)
	cache.Put(1, 100)
	cache.Put(2, 200)

	cache.Get(1)      // freq(1)=2
	cache.Put(3, 300) // 淘汰 freq=1 的 key=2

	if v, _ := cache.Get(1); v != 100 {
		t.Errorf("Expected 100, got %d", v)
	}
	if v, _ := cache.Get(2); v != -1 {
		t.Errorf("Expected -1 for key 2, got %d", v)
	}
	if v, _ := cache.Get(3); v != 300 {
		t.Errorf("Expected 300, got %d", v)
	}
}

func TestUpdateExistingKey(t *testing.T) {
	cache := NewLFUCache(2)
	cache.Put(1, 100)
	cache.Put(2, 200)

	cache.Put(1, 111) // 更新值，并提升 freq
	if v, _ := cache.Get(1); v != 111 {
		t.Errorf("Expected 111 after update, got %d", v)
	}
}

func TestCapacityZero(t *testing.T) {
	cache := NewLFUCache(0)
	cache.Put(1, 10)

	if v, _ := cache.Get(1); v != -1 {
		t.Errorf("Expected -1 with zero capacity, got %d", v)
	}
}

func TestMinFreqUpdate(t *testing.T) {
	cache := NewLFUCache(2)
	cache.Put(1, 10)
	cache.Put(2, 20)
	cache.Get(1)
	cache.Get(1)
	cache.Get(2)
	// freq(1)=3, freq(2)=2
	cache.Put(3, 30) // 淘汰 key=2
	if v, _ := cache.Get(2); v != -1 {
		t.Errorf("Expected -1 for key 2, got %d", v)
	}
	if v, _ := cache.Get(3); v != 30 {
		t.Errorf("Expected 30, got %d", v)
	}
}
