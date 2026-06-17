package tree

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

type Node[T any] struct {
	Val    T
	Left   *Node[T]
	Right  *Node[T]
	Parent *Node[T]
}

func (node Node[T]) String() string {
	return fmt.Sprintf("{Val:%+v}", node.Val)
}

type BST[T comparable] struct {
	Root *Node[T]
	Less func(a, b T) bool // 比较函数
}

// NewBST 构造泛型二叉搜索树
func NewBST[T comparable](less func(a, b T) bool) *BST[T] {
	bst := &BST[T]{
		Less: less,
	}
	return bst
}

// Insert 插入节点
func (bst *BST[T]) Insert(value T) (*Node[T], bool) {
	if _, exists := bst.Search(value); exists {
		// 已存在值相等的节点
		return nil, false
	}
	// 树为空
	if bst.Root == nil {
		bst.Root = &Node[T]{
			Val: value,
		}
		return bst.Root, true
	}
	// 树不为空
	curr := bst.Root
	for {
		if bst.Less(value, curr.Val) {
			// 插入值较小，往左插入
			// 左树为空则构造节点
			if curr.Left == nil {
				curr.Left = &Node[T]{
					Val:    value,
					Parent: curr,
				}
				return curr.Left, true
			}
			//循环左树
			curr = curr.Left
		} else {
			// 插入值较大，往右插入
			// 右树为空则构造节点
			if curr.Right == nil {
				curr.Right = &Node[T]{
					Val:    value,
					Parent: curr,
				}
				return curr.Right, true
			}
			//循环右树
			curr = curr.Right
		}
	}
}

// Search 查找节点
func (bst *BST[T]) Search(value T) (*Node[T], bool) {
	// 树为空
	if bst.Root == nil {
		return nil, false
	}
	// 树不为空
	curr := bst.Root
	for curr != nil {
		if curr.Val == value {
			return curr, true
		} else if bst.Less(value, curr.Val) {
			// 查找值较小，往左查找
			curr = curr.Left
		} else {
			// 插入值较大，往右查找
			curr = curr.Right
		}
	}
	return nil, false
}

// Delete 删除节点
func (bst *BST[T]) Delete(curr T) bool {
	// 参考 https://zh.wikipedia.org/wiki/%E4%BA%8C%E5%85%83%E6%90%9C%E5%B0%8B%E6%A8%B9#%E5%88%A0%E9%99%A4
	// 检查要删除的节点机构存在
	node, ok := bst.Search(curr)
	if !ok {
		return false
	}
	if node.Left == nil && node.Right == nil {
		// node是叶子节点
		bst.shiftNode(node, nil)
	} else if node.Left != nil && node.Right == nil {
		// node只有左子树
		// 用node的左子树替换node
		bst.shiftNode(node, node.Left)
	} else if node.Left == nil && node.Right != nil {
		// node只有右子树
		// 用node的右子树替换node
		bst.shiftNode(node, node.Right)
	} else {
		// node有左右子树
		// 随机使用前驱或后继替换
		ran := rand.Int()%2 == 0
		if ran {
			//使用后继替换
			successor := bst.GetSuccessor(node)
			bst.shiftNode(successor, successor.Right)
			bst.shiftNode(node, successor)
			successor.Right = node.Right
			successor.Right.Parent = successor
			successor.Left = node.Left
			successor.Left.Parent = successor
		} else {
			//使用前驱替换
			predecessor := bst.GetPredecessor(node)
			bst.shiftNode(predecessor, predecessor.Left)
			bst.shiftNode(node, predecessor)
			predecessor.Right = node.Right
			predecessor.Right.Parent = predecessor
			predecessor.Left = node.Left
			predecessor.Left.Parent = predecessor
		}
	}
	return true
}

// shiftNode 删除节点所需的辅助函数,用于把节点u替换成v
// v可以是空指针,即删除叶子节点u,此时就是u的父节点的left或right置为空
// 此方法不修改u,v的子节点
func (bst *BST[T]) shiftNode(u, v *Node[T]) {
	// 先把u的位置换成v(修改树根或u.parent的child)
	if u.Parent == nil {
		// u是根节点
		bst.Root = v
	} else if u == u.Parent.Left {
		u.Parent.Left = v
	} else {
		u.Parent.Right = v
	}
	if v != nil {
		// 修改v的parent为原u的parent
		v.Parent = u.Parent
	}
}

// InOrderTraversal 中序遍历
func (bst *BST[T]) InOrderTraversal() []T {
	result := make([]T, 0)
	if bst.Root == nil {
		return result
	}
	var traversalFunc func(node *Node[T])
	traversalFunc = func(node *Node[T]) {
		if node == nil {
			return
		}
		//中序遍历
		traversalFunc(node.Left)
		result = append(result, node.Val)
		traversalFunc(node.Right)
	}
	traversalFunc(bst.Root)
	return result
}

// PreOrderTraversal 前序遍历
func (bst *BST[T]) PreOrderTraversal() []T {
	result := make([]T, 0)
	if bst.Root == nil {
		return result
	}
	var traversalFunc func(node *Node[T])
	traversalFunc = func(node *Node[T]) {
		if node == nil {
			return
		}
		// 前序遍历
		result = append(result, node.Val)
		traversalFunc(node.Left)
		traversalFunc(node.Right)
	}
	traversalFunc(bst.Root)
	return result
}

// PostOrderTraversal 后序遍历
func (bst *BST[T]) PostOrderTraversal() []T {
	result := make([]T, 0)
	if bst.Root == nil {
		return result
	}
	var traversalFunc func(node *Node[T])
	traversalFunc = func(node *Node[T]) {
		if node == nil {
			return
		}
		// 后序遍历
		traversalFunc(node.Left)
		traversalFunc(node.Right)
		result = append(result, node.Val)
	}
	traversalFunc(bst.Root)
	return result
}

// LevelOrderTraversal 层序遍历
func (bst *BST[T]) LevelOrderTraversal() [][]T {
	// 记录每个节点所在层数
	type NodeDepth[T any] struct {
		Node  *Node[T]
		Depth int
	}
	nodeQueue := make([]NodeDepth[T], 0)
	result := make([][]T, 0)

	var traversalFunc func(node *Node[T], currDepth int)
	traversalFunc = func(node *Node[T], currDepth int) {
		if node == nil {
			return
		}
		//记录节点和层数
		nodeQueue = append(nodeQueue, NodeDepth[T]{Node: node, Depth: currDepth})
		traversalFunc(node.Left, currDepth+1)
		traversalFunc(node.Right, currDepth+1)
	}
	traversalFunc(bst.Root, 1)

	for _, ele := range nodeQueue {
		depth := ele.Depth
		if len(result) < depth {
			result = append(result, make([]T, 0))
		}
		result[depth-1] = append(result[depth-1], ele.Node.Val)
	}
	return result
}

// GetPredecessor 获取某个节点的前驱
func (bst *BST[T]) GetPredecessor(node *Node[T]) *Node[T] {
	if node == nil {
		return nil
	}
	if node.Left != nil {
		curr := node.Left
		for curr.Right != nil {
			curr = curr.Right
		}
		return curr
	}
	parent := node.Parent
	for parent != nil && node == parent.Left {
		node, parent = parent, parent.Parent
	}
	return parent
}

// GetSuccessor 获取某个节点的后继
func (bst *BST[T]) GetSuccessor(node *Node[T]) *Node[T] {
	if node == nil {
		return nil
	}
	if node.Right != nil {
		curr := node.Right
		for curr.Left != nil {
			curr = curr.Left
		}
		return curr
	}
	parent := node.Parent
	for parent != nil && node == parent.Right {
		node, parent = parent, parent.Parent
	}
	return parent
}

// Height 树的高度
func (bst *BST[T]) Height() int {
	if bst.Root == nil {
		return 0
	}
	maxHeight := 1
	//dfs记录深度
	var dfsFunc func(root *Node[T], currDepth int)
	dfsFunc = func(root *Node[T], currDepth int) {
		if root == nil {
			return
		}
		// leaf node
		if currDepth > maxHeight {
			maxHeight = currDepth
		}
		dfsFunc(root.Left, currDepth+1)
		dfsFunc(root.Right, currDepth+1)
	}
	dfsFunc(bst.Root, 1)
	return maxHeight
}

// CheckTreeLine 检查树的各节点之间的父子连接是否正确
// 此方法可以检查insert或delete操作是否正确
func (bst *BST[T]) CheckTreeLine() bool {
	var checkNode func(*Node[T]) bool
	checkNode = func(node *Node[T]) bool {
		if node == nil {
			return true
		}
		left, right := true, true
		if node.Left != nil {
			left = node.Left.Parent == node && checkNode(node.Left)
		}
		if node.Right != nil {
			right = node.Right.Parent == node && checkNode(node.Right)
		}
		return left && right
	}
	return checkNode(bst.Root) || bst.Root.Parent == nil
}

func (bst *BST[T]) Print() {
	if bst.Root == nil {
		fmt.Println("(empty tree)")
		return
	}

	// 构建节点位置图
	grid := make([][]string, 0)
	positions := make(map[*Node[T]]position)
	bst.buildPositionMap(bst.Root, 0, 0, &positions)

	// 计算需要的行数和列数
	maxDepth, maxPos := 0, 0
	for _, pos := range positions {
		if pos.depth > maxDepth {
			maxDepth = pos.depth
		}
		if pos.pos > maxPos {
			maxPos = pos.pos
		}
	}

	// 初始化网格
	grid = make([][]string, maxDepth*2+1)
	for i := range grid {
		grid[i] = make([]string, maxPos+1)
		for j := range grid[i] {
			grid[i][j] = " "
		}
	}

	// 放置节点和连接线
	for node, pos := range positions {
		// 放置节点值
		nodeStr := fmt.Sprintf("%v", node.Val)
		if node.Parent != nil {
			nodeStr += fmt.Sprintf("(P:%v)", node.Parent.Val)
		}
		grid[pos.depth*2][pos.pos] = nodeStr

		// 放置连接线
		if node.Left != nil {
			leftPos := positions[node.Left].pos
			for p := leftPos + 1; p < pos.pos; p++ {
				grid[pos.depth*2+1][p] = "─"
			}
			grid[pos.depth*2+1][leftPos] = "┌"
			grid[pos.depth*2+1][pos.pos] = "┤"
		}
		if node.Right != nil {
			rightPos := positions[node.Right].pos
			for p := pos.pos + 1; p < rightPos; p++ {
				grid[pos.depth*2+1][p] = "─"
			}
			grid[pos.depth*2+1][pos.pos] = "├"
			grid[pos.depth*2+1][rightPos] = "┐"
		}
		if node.Left != nil && node.Right != nil {
			grid[pos.depth*2+1][pos.pos] = "┴"
		}
	}

	// 打印网格
	for _, row := range grid {
		line := ""
		for _, cell := range row {
			line += cell
		}
		fmt.Println(strings.TrimRight(line, " "))
	}
}

type position struct {
	depth, pos int
}

func (bst *BST[T]) buildPositionMap(node *Node[T], depth, pos int, positions *map[*Node[T]]position) int {
	if node == nil {
		return pos
	}

	leftPos := bst.buildPositionMap(node.Left, depth+1, pos, positions)
	currentPos := leftPos
	(*positions)[node] = position{depth: depth, pos: currentPos}
	rightPos := bst.buildPositionMap(node.Right, depth+1, currentPos+1, positions)

	return rightPos
}

func (bst *BST[T]) buildTreeLines(node *Node[T]) []string {
	if node == nil {
		return nil
	}

	nodeStr := fmt.Sprintf("%v", node.Val)
	if node.Parent != nil {
		nodeStr += fmt.Sprintf("(P:%v)", node.Parent.Val)
	}

	leftLines := bst.buildTreeLines(node.Left)
	rightLines := bst.buildTreeLines(node.Right)

	var lines []string
	lines = append(lines, nodeStr)

	if len(leftLines) == 0 && len(rightLines) == 0 {
		return lines
	}

	// 计算连接线
	leftWidth := 0
	if len(leftLines) > 0 {
		leftWidth = len(leftLines[0])
	}
	rightWidth := 0
	if len(rightLines) > 0 {
		rightWidth = len(rightLines[0])
	}

	// 创建连接线
	connector := ""
	if len(leftLines) > 0 && len(rightLines) > 0 {
		connector = "┌" + strings.Repeat("─", leftWidth) + "┴" + strings.Repeat("─", rightWidth) + "┐"
	} else if len(leftLines) > 0 {
		connector = "└" + strings.Repeat("─", leftWidth) + "┐"
	} else if len(rightLines) > 0 {
		connector = "┌" + strings.Repeat("─", rightWidth) + "┘"
	}

	// 对齐连接线
	center := len(nodeStr) / 2
	if len(connector) > 0 {
		padding := center - len(connector)/2
		if padding > 0 {
			connector = strings.Repeat(" ", padding) + connector
		}
		lines = append(lines, connector)
	}

	// 合并左右子树
	maxLines := max(len(leftLines), len(rightLines))
	for i := 0; i < maxLines; i++ {
		var left, right string
		if i < len(leftLines) {
			left = leftLines[i]
		} else {
			left = strings.Repeat(" ", leftWidth)
		}
		if i < len(rightLines) {
			right = rightLines[i]
		} else {
			right = strings.Repeat(" ", rightWidth)
		}
		lines = append(lines, left+" "+right)
	}

	return lines
}
