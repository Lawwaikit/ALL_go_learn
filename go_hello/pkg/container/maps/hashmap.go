package maps

import (
	"fmt"
	"strings"
)

// HashMapInterface 哈希表接口
type HashMapInterface[K comparable, V any] interface {
	Put(key K, value V)
	Get(key K) (V, bool)
	Delete(key K) bool
	Keys() []K
	Size() int
}

type Entry[K comparable, V any] struct {
	Key   K
	Value V
	Next  *Entry[K, V]
}

// HashFunc 哈希函数类型
type HashFunc[K comparable] func(K) int

// HashMap 哈希表
type HashMap[K comparable, V any] struct {
	buckets    []*Entry[K, V]
	hashFunc   HashFunc[K]
	size       int
	capacity   int
	loadFactor float64
}

func (h *HashMap[K, V]) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("HashMap size:%d, cap:%d, load:%.2f{\n", h.size, h.capacity, h.loadFactor))
	for _, bucket := range h.buckets {
		sb.WriteString("   Bucket:[")
		for curr := bucket; curr != nil; curr = curr.Next {
			sb.WriteString(fmt.Sprintf("%v -> ", curr.Value))
		}
		sb.WriteString("]\n")
	}
	sb.WriteString("}")
	return sb.String()
}

func NewHashMap[K comparable, V any](hashFunc HashFunc[K]) *HashMap[K, V] {
	initialCapacity := 16
	return &HashMap[K, V]{
		buckets:    make([]*Entry[K, V], initialCapacity),
		hashFunc:   hashFunc,
		capacity:   initialCapacity,
		loadFactor: 0.75,
	}
}

func (h *HashMap[K, V]) Put(key K, value V) {
	hash := h.hash(key)
	head := h.buckets[hash]
	// update since
	for curr := head; curr != nil; curr = curr.Next {
		if curr.Key == key {
			curr.Value = value
			return
		}
	}
	//not found, add since
	entry := &Entry[K, V]{
		Key:   key,
		Value: value,
		Next:  head,
	}
	h.buckets[hash] = entry
	h.size++
	// 超出负载因子阈值,需要扩容
	if float64(h.size)/float64(h.capacity) > h.loadFactor {
		h.resize()
	}
}

func (h *HashMap[K, V]) Get(key K) (V, bool) {
	hash := h.hash(key)
	head := h.buckets[hash]
	// update since
	for curr := head; curr != nil; curr = curr.Next {
		if curr.Key == key {
			return curr.Value, true
		}
	}
	var zero V
	return zero, false
}

func (h *HashMap[K, V]) Delete(key K) bool {
	hash := h.hash(key)
	head := h.buckets[hash]
	// delete linkedList head
	if head.Key == key {
		h.buckets[hash] = h.buckets[hash].Next
		h.size--
		return true
	} else {
		for curr := head; curr != nil && curr.Next != nil; curr = curr.Next {
			if curr.Next.Key == key {
				curr.Next = curr.Next.Next
				h.size--
				return true
			}
		}
	}
	return false
}

func (h *HashMap[K, V]) Keys() []K {
	keys := make([]K, 0)
	for _, bucket := range h.buckets {
		for curr := bucket; curr != nil; curr = curr.Next {
			keys = append(keys, curr.Key)
		}
	}
	return keys
}

func (h *HashMap[K, V]) Size() int {
	return h.size
}

func (h *HashMap[K, V]) hash(key K) int {
	hash := h.hashFunc(key)
	if hash < 0 {
		hash = -hash
	}
	return hash % h.capacity
}

func (h *HashMap[K, V]) resize() {
	oldBuckets := h.buckets
	h.capacity = h.capacity * 2
	h.buckets = make([]*Entry[K, V], h.capacity)
	h.size = 0
	for _, bucket := range oldBuckets {
		for curr := bucket; curr != nil; curr = curr.Next {
			h.Put(curr.Key, curr.Value)
		}
	}
}
