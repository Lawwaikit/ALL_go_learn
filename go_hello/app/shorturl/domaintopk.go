package shorturl

import (
	"fmt"
	"hello/pkg/container/tree"
	"strings"
)

// DomainTopK 记录某个域名的访问记录
type DomainTopK struct {
	// 记录了访问记录,但它不知道自己是哪个域名,域名的记录在其余上层结构
	recordMap map[string]*URLRecord // shortURL -> record
	//records   []*URLRecordHeapItem
	avl *TopKAVLTree
}

func NewDomainTopK() *DomainTopK {
	return &DomainTopK{
		recordMap: make(map[string]*URLRecord),
		//records:   []*URLRecordHeapItem{},
		avl: NewTopKAVLTree(),
	}
}

// InsertOrUpdate 插入或更新热度
func (d *DomainTopK) InsertOrUpdate(shortURL, longURL string, count int) {
	if record, ok := d.recordMap[shortURL]; ok {
		// 从 AVL 树中旧位置删除
		d.avl.RemoveURL(record.VisitCount, shortURL)
		d.avl.InsertURL(count, record)
		record.VisitCount = count
		record.LongURL = longURL
		return
	}
	record := &URLRecord{ShortURL: shortURL, LongURL: longURL, VisitCount: count}
	d.recordMap[shortURL] = record
	// 插入新 count 节点
	d.avl.InsertURL(count, record)
}

// Remove 删除旧热度下的 URL
func (d *DomainTopK) Remove(shortURL string, oldCount int) {
	delete(d.recordMap, shortURL)
	d.avl.RemoveURL(oldCount, shortURL)
}

// TopK 获取访问次数前 K 的 URLRecord
func (d *DomainTopK) TopK(k int) []URLRecord {
	result := make([]URLRecord, 0)
	d.avl.ReverseInOrderTopK(&result, k)
	return result
}

// AVLNodeEntry TopK AVL树的value
type AVLNodeEntry struct {
	Key  int                   // 访问次数
	Urls map[string]*URLRecord // 短链集
}

func (node AVLNodeEntry) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("N:{co:%d, [", node.Key))
	for _, r := range node.Urls {
		sb.WriteString(fmt.Sprintf("{c:%d,s:%s,l:%s}, ", r.VisitCount, r.ShortURL, r.LongURL))
	}
	sb.WriteString("]},")
	return sb.String()
}

// TopKAVLTree 支持TopK的AVLTree
type TopKAVLTree struct {
	*tree.AVLTree[AVLNodeEntry]
}

func NewTopKAVLTree() *TopKAVLTree {
	entryLess := func(a, b AVLNodeEntry) bool {
		return a.Key < b.Key
	}
	return &TopKAVLTree{
		AVLTree: tree.NewAVLTree[AVLNodeEntry](entryLess),
	}
}

// InsertURL 增加某个URL的访问记录
func (top *TopKAVLTree) InsertURL(count int, record *URLRecord) {
	shortURL := record.ShortURL
	node, exists := top.SearchByCount(count)
	if !exists {
		//节点不存在,需要创建
		node, _ = top.Insert(AVLNodeEntry{
			Key:  count,
			Urls: make(map[string]*URLRecord),
		})
	}
	node.Value.Urls[shortURL] = record
}

// RemoveURL 移除某个URL的访问记录
func (top *TopKAVLTree) RemoveURL(count int, shortURL string) {
	node, exists := top.SearchByCount(count)
	if !exists {
		return
	}
	//树节点删除链接和记录
	delete(node.Value.Urls, shortURL)
	if len(node.Value.Urls) == 0 {
		//删除树节点
		top.Delete(node.Value)
	}
}

// ReverseInOrderTopK 反向中序遍历获取TopK,右根左顺序,因为AVL小树在左,topK是需要大的在前
func (top *TopKAVLTree) ReverseInOrderTopK(result *[]URLRecord, k int) {
	var dfs func(node *tree.AVLNode[AVLNodeEntry])
	dfs = func(node *tree.AVLNode[AVLNodeEntry]) {
		if node == nil || len(*result) >= k {
			return
		}
		dfs(node.Right)
		//遍历节点的urls添加到result
		for _, record := range node.Value.Urls {
			if len(*result) >= k {
				return
			}
			*result = append(*result, *record)
		}
		dfs(node.Left)
	}
	dfs(top.Root())
}

// SearchByCount 根据count查找节点
func (top *TopKAVLTree) SearchByCount(count int) (*tree.AVLNode[AVLNodeEntry], bool) {
	// 树为空
	if top.Root() == nil {
		return nil, false
	}
	// 树不为空
	curr := top.Root()
	for curr != nil {
		if count == curr.Value.Key {
			//相等
			return curr, true
		} else if count < curr.Value.Key {
			// 查找值较小，往左查找
			curr = curr.Left
		} else {
			// 查找值较大，往右查找
			curr = curr.Right
		}
	}
	return nil, false
}
func (top *TopKAVLTree) DebugPrintTree() {
	var printTree func(node *tree.AVLNode[AVLNodeEntry], depth int)
	printTree = func(node *tree.AVLNode[AVLNodeEntry], depth int) {
		if node == nil {
			return
		}
		printTree(node.Right, depth+1)
		fmt.Printf("%s%v(h=%d)\n", strings.Repeat("    ", depth), node.Value.Key, node.Height)
		printTree(node.Left, depth+1)
	}

	fmt.Println("Tree Structure:")
	printTree(top.Root(), 0)
	fmt.Println()
}
func (top *TopKAVLTree) DebugPrintInOrder() {
	result := top.InOrderTraversal()
	var sb strings.Builder
	sb.WriteString("PrintInOrder:\n")
	for _, entry := range result {
		sb.WriteString(entry.String())
		sb.WriteString("\n")
	}
	fmt.Println(sb.String())
}
