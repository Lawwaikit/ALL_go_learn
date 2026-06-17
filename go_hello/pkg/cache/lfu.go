package cache

import (
	"fmt"
	"hello/pkg/container/list"
	"strings"
)

type NodeEntry struct {
	key   int
	value int
	freq  int
}

func (n NodeEntry) String() string {
	return fmt.Sprintf("{K:%d, V:%d, F:%d}", n.key, n.value, n.freq)
}

func NewNodeEntry(key, value int) *NodeEntry {
	return &NodeEntry{
		key:   key,
		value: value,
		freq:  1,
	}
}

type LFUCache struct {
	//capacity 容量
	capacity int
	//minFreq 当前最小的频次
	minFreq int
	//keyToNode key -> Node
	keyToNode map[int]*list.Node[NodeEntry]
	//freqToList freq -> DoublyLinkedList
	freqToList map[int]*list.DoublyLinkedList[NodeEntry]
}

func NewLFUCache(capacity int) *LFUCache {
	cache := &LFUCache{
		capacity:   capacity,
		minFreq:    0,
		keyToNode:  make(map[int]*list.Node[NodeEntry]),
		freqToList: make(map[int]*list.DoublyLinkedList[NodeEntry]),
	}
	return cache
}

func (c *LFUCache) Get(key int) (int, bool) {
	//1.根据key找到node, 增加freq
	node, ok := c.keyToNode[key]
	if !ok {
		return -1, false
	}
	//2.freqToList里面对应的node移动到新的链表
	c.getDLinkedListByFreq(node.Value.freq).Remove(node)
	node.Value.freq++
	node = c.getDLinkedListByFreq(node.Value.freq).PushFront(node.Value)
	c.keyToNode[key] = node //PushFront会返回新的node
	//3.维护minFreq
	if c.getDLinkedListByFreq(c.minFreq).Size() == 0 {
		c.minFreq++
	}
	return node.Value.value, true
}

func (c *LFUCache) Put(key int, value int) {
	if c.capacity == 0 {
		return
	}

	if node, ok := c.keyToNode[key]; ok {
		// key 已存在 → 相当于更新值 + 提升频率（复用 Get）
		node.Value.value = value
		c.Get(key)
		return
	}
	//1️.预先检查是否会淘汰, 如即将达到cap,淘汰掉最小频率 + 最旧节点(链表末端)
	if len(c.keyToNode) >= c.capacity {
		old := c.getDLinkedListByFreq(c.minFreq).RemoveBack()
		delete(c.keyToNode, old.Value.key)
	}
	//2.创建entry, freq=1,
	entry := *NewNodeEntry(key, value)
	//3.node放入keyToNode和链表, 记录minFreq=1
	node := c.getDLinkedListByFreq(1).PushFront(entry)
	c.keyToNode[key] = node
	c.minFreq = 1
}

func (c *LFUCache) getDLinkedListByFreq(freq int) *list.DoublyLinkedList[NodeEntry] {
	dLinkedList, ok := c.freqToList[freq]
	if dLinkedList == nil || !ok {
		dLinkedList = list.NewDoublyLinkedList[NodeEntry]()
		c.freqToList[freq] = dLinkedList
	}
	return dLinkedList
}

func (c *LFUCache) DebugPrint() {
	var sb strings.Builder
	sb.WriteString("******LFU stat\n")
	sb.WriteString(fmt.Sprintf("capacity: %d, minFreq:%d\n", c.capacity, c.minFreq))
	sb.WriteString("keyToNode:{\n")
	for k, v := range c.keyToNode {
		sb.WriteString(fmt.Sprintf("  key:%d, Node:%s\n", k, v))
	}
	sb.WriteString("}\nftl:{\n")
	for k, v := range c.freqToList {
		sb.WriteString(fmt.Sprintf("  Freq:%d, List:%s\n", k, v))
	}
	sb.WriteString("}\n******LFU stat\n")
	fmt.Println(sb.String())
}
