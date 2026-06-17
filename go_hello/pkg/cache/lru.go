package cache

import (
	"fmt"
	"hello/pkg/container/list"
	"hello/pkg/container/maps"
	"strings"
	"sync"
	"time"
)

// 缓存节点
type cacheEntry[K comparable, V any] struct {
	Key      K
	Value    V
	ExpireAt time.Time // 如果为零表示不过期
}

// LRUCache 缓存实现
type LRUCache[K comparable, V any] struct {
	capacity int //总数据量
	list     *list.DoublyLinkedList[*cacheEntry[K, V]]
	table    *maps.HashMap[K, *list.Node[*cacheEntry[K, V]]]
	lock     sync.RWMutex
	ttl      time.Duration // 可选统一 TTL（为 0 表示不开启全局 TTL）
	stop     chan struct{}
}

func (c cacheEntry[K, V]) String() string {
	return fmt.Sprintf("En[%v: %v, expireAt:%s]", c.Key, c.Value, c.ExpireAt.Format("15:04:05.000"))
}

// NewLRUCache 创建缓存（可选默认 TTL）
func NewLRUCache[K comparable, V any](capacity int, hashFunc func(K) int, ttl time.Duration) *LRUCache[K, V] {
	l := &LRUCache[K, V]{
		capacity: capacity,
		list:     list.NewDoublyLinkedList[*cacheEntry[K, V]](),
		table:    maps.NewHashMap[K, *list.Node[*cacheEntry[K, V]]](hashFunc),
		ttl:      ttl,
		stop:     make(chan struct{}),
	}
	l.setUpTtlChecker(100 * time.Millisecond)
	return l
}

func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.lock.RLock()
	dnode, exist := c.table.Get(key)
	c.lock.RUnlock()
	if !exist {
		var zero V
		return zero, false
	}
	c.lock.Lock()
	defer c.lock.Unlock()
	// 检查是否过期
	if !dnode.Value.ExpireAt.IsZero() && dnode.Value.ExpireAt.Before(time.Now()) {
		c.list.Remove(dnode)
		c.table.Delete(key)
		var zero V
		return zero, false
	}
	c.list.MoveToFront(dnode)
	return dnode.Value.Value, true
}

func (c *LRUCache[K, V]) Put(key K, value V, ttl time.Duration) {
	c.lock.RLock()
	dnode, exist := c.table.Get(key)
	c.lock.RUnlock()

	if exist {
		c.lock.Lock()
		defer c.lock.Unlock()
		entry := dnode.Value
		entry.Value = value

		expire := time.Time{}
		if ttl > 0 {
			//使用传入的ttl
			expire = time.Now().Add(ttl)
		} else if c.ttl > 0 {
			//使用默认ttl
			expire = time.Now().Add(c.ttl)
		}
		entry.ExpireAt = expire
		c.list.MoveToFront(dnode)
		return
	}
	expire := time.Time{}
	if ttl > 0 {
		//使用传入的ttl
		expire = time.Now().Add(ttl)
	} else if c.ttl > 0 {
		//使用默认ttl
		expire = time.Now().Add(c.ttl)
	}
	entry := &cacheEntry[K, V]{
		Key:      key,
		Value:    value,
		ExpireAt: expire,
	}
	c.lock.Lock()
	defer c.lock.Unlock()
	//增加新节点
	newNode := c.list.PushFront(entry)
	c.table.Put(key, newNode)
	//检查是否超出节点上限
	if c.list.Size() > c.capacity {
		back := c.list.Back()
		c.list.Remove(back)
		c.table.Delete(back.Value.Key)
	}
}

func (c *LRUCache[K, V]) Delete(key K) bool {
	c.lock.RLock()
	dnode, exist := c.table.Get(key)
	c.lock.RUnlock()

	if exist {
		c.lock.Lock()
		defer c.lock.Unlock()
		c.list.Remove(dnode)
		c.table.Delete(key)
		return true
	}
	return false
}

func (c *LRUCache[K, V]) Size() int {
	c.lock.RLock()
	defer c.lock.RUnlock()
	return c.list.Size()
}

// DebugPrint 打印缓存状态（调试用）
func (c *LRUCache[K, V]) DebugPrint() {
	var sb strings.Builder
	c.lock.Lock()
	defer c.lock.Unlock()
	sb.WriteString("------LRU stat\n")
	sb.WriteString(fmt.Sprintf("---capacity:{%d\n", c.capacity))
	sb.WriteString(fmt.Sprintf("---list:{%s\n", c.list))
	sb.WriteString(fmt.Sprintf("---table:{%s\n", c.table))
	sb.WriteString("------LRU stat\n")
	fmt.Println(sb.String())
}

func (c *LRUCache[K, V]) Close() {
	close(c.stop)
}

func (c *LRUCache[K, V]) setUpTtlChecker(duration time.Duration) {
	// 定义检查过期时间的方法
	var checkTtlFunc func()
	checkTtlFunc = func() {
		c.lock.Lock()

		curr := c.list.Front()
		for curr != nil && curr != c.list.Back() {
			next := curr.Next // 提前保存
			entry := curr.Value
			//设置了过期时间且过期
			if !entry.ExpireAt.IsZero() && entry.ExpireAt.Before(time.Now()) {
				c.list.Remove(curr)
				c.table.Delete(entry.Key)
			}
			curr = next
		}
		c.lock.Unlock()
	}

	//并发起定时器检查过期时间
	go func() {
		ticker := time.NewTicker(duration)
		for {
			select {
			case <-c.stop:
				return
			case <-ticker.C:
				checkTtlFunc()
			}
		}
	}()
}
