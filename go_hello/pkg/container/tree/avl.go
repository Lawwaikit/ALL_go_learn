package tree

import (
	"fmt"
	"strings"
)

type AVLNode[T any] struct {
	Value  T
	Left   *AVLNode[T]
	Right  *AVLNode[T]
	parent *AVLNode[T]
	Height int
}

func (node AVLNode[T]) String() string {
	return fmt.Sprintf("{Val:%+v}", node.Value)
}

type lessFunc[T any] func(a, b T) bool

type AVLTree[T any] struct {
	root *AVLNode[T]
	less lessFunc[T]
}

// NewAVLTree  构造AVL树
func NewAVLTree[T any](less lessFunc[T]) *AVLTree[T] {
	avl := &AVLTree[T]{
		less: less,
	}
	return avl
}

// Root 暴露根
func (tree *AVLTree[T]) Root() *AVLNode[T] {
	return tree.root
}

// Insert 插入节点
func (tree *AVLTree[T]) Insert(value T) (*AVLNode[T], bool) {
	var newNode *AVLNode[T]
	var flag bool

	var insertHelper func(node *AVLNode[T], val T) *AVLNode[T]
	insertHelper = func(node *AVLNode[T], val T) *AVLNode[T] {
		if node == nil {
			newNode = &AVLNode[T]{Value: val, Height: 1}
			flag = true
			return newNode
		}
		/* 1. 查找插入位置并插入节点 */
		if tree.less(val, node.Value) {
			node.Left = insertHelper(node.Left, val)
			node.Left.parent = node
		} else if tree.less(node.Value, val) {
			node.Right = insertHelper(node.Right, val)
			node.Right.parent = node
		} else {
			// 重复节点不插入，直接返回
			return node
		}
		// 更新节点高度
		tree.updateHeight(node)
		/* 2. 执行旋转操作，使该子树重新恢复平衡 */
		parent := node.parent
		node = tree.rotate(node)
		node.parent = parent
		// 返回子树的根节点
		return node
	}

	tree.root = insertHelper(tree.root, value)
	return newNode, flag
}

// Delete 删除节点
func (tree *AVLTree[T]) Delete(value T) bool {
	var flag bool

	var deleteHelper func(node *AVLNode[T], val T) *AVLNode[T]
	deleteHelper = func(node *AVLNode[T], val T) *AVLNode[T] {
		if node == nil {
			return nil
		}
		/* 1. 查找节点并删除 */
		if tree.less(val, node.Value) {
			node.Left = deleteHelper(node.Left, val)
			if node.Left != nil {
				node.Left.parent = node
			}
		} else if tree.less(node.Value, val) {
			node.Right = deleteHelper(node.Right, val)
			if node.Right != nil {
				node.Right.parent = node
			}
		} else {
			flag = true
			// val==node.value, node为要删除的节点
			if node.Left == nil && node.Right == nil {
				// 子节点数量 = 0 ，直接删除 node 并返回
				return nil
			} else if node.Left == nil {
				//左子为空,使用右子替换node
				parent := node.parent
				child := node.Right
				node = child
				node.parent = parent
			} else if node.Right == nil {
				//右为空,使用左子替换node
				parent := node.parent
				child := node.Left
				node = child
				node.parent = parent
			} else {
				// 子节点数量 = 2 ，则将直接后继删除，并用该节点替换当前节点
				successor := tree.getSuccessor(node)
				//successor := node.right
				//for successor.left != nil {
				//	successor = successor.left
				//}
				node.Right = deleteHelper(node.Right, successor.Value)
				node.Right.parent = node
				node.Value = successor.Value
			}
		}
		// 更新节点高度
		tree.updateHeight(node)
		/* 2. 执行旋转操作，使该子树重新恢复平衡 */
		parent := node.parent
		node = tree.rotate(node)
		node.parent = parent
		// 返回子树的根节点
		return node
	}

	tree.root = deleteHelper(tree.root, value)
	return flag
}

// Search 查找节点
func (tree *AVLTree[T]) Search(value T) (*AVLNode[T], bool) {
	// 树为空
	if tree.root == nil {
		return nil, false
	}
	// 树不为空
	curr := tree.root
	for curr != nil {
		if !tree.less(value, curr.Value) && !tree.less(curr.Value, value) {
			//相等
			return curr, true
		} else if tree.less(value, curr.Value) {
			// 查找值较小，往左查找
			curr = curr.Left
		} else {
			// 查找值较大，往右查找
			curr = curr.Right
		}
	}
	return nil, false
}

// InOrderTraversal 中序遍历
func (tree *AVLTree[T]) InOrderTraversal() []T {
	result := make([]T, 0)
	if tree.root == nil {
		return result
	}
	var traversalFunc func(node *AVLNode[T])
	traversalFunc = func(node *AVLNode[T]) {
		if node == nil {
			return
		}
		//中序遍历
		traversalFunc(node.Left)
		result = append(result, node.Value)
		traversalFunc(node.Right)
	}
	traversalFunc(tree.root)
	return result
}

// PreOrderTraversal 前序遍历
func (tree *AVLTree[T]) PreOrderTraversal() []T {
	result := make([]T, 0)
	if tree.root == nil {
		return result
	}
	var traversalFunc func(node *AVLNode[T])
	traversalFunc = func(node *AVLNode[T]) {
		if node == nil {
			return
		}
		// 前序遍历
		result = append(result, node.Value)
		traversalFunc(node.Left)
		traversalFunc(node.Right)
	}
	traversalFunc(tree.root)
	return result
}

// PostOrderTraversal 后序遍历
func (tree *AVLTree[T]) PostOrderTraversal() []T {
	result := make([]T, 0)
	if tree.root == nil {
		return result
	}
	var traversalFunc func(node *AVLNode[T])
	traversalFunc = func(node *AVLNode[T]) {
		if node == nil {
			return
		}
		// 后序遍历
		traversalFunc(node.Left)
		traversalFunc(node.Right)
		result = append(result, node.Value)
	}
	traversalFunc(tree.root)
	return result
}

// LevelOrderTraversal 层序遍历
func (tree *AVLTree[T]) LevelOrderTraversal() [][]T {
	// 记录每个节点所在层数
	type NodeDepth struct {
		Node  *AVLNode[T]
		Depth int
	}
	nodeQueue := make([]NodeDepth, 0)
	result := make([][]T, 0)

	var traversalFunc func(node *AVLNode[T], currDepth int)
	traversalFunc = func(node *AVLNode[T], currDepth int) {
		if node == nil {
			return
		}
		//记录节点和层数
		nodeQueue = append(nodeQueue, NodeDepth{Node: node, Depth: currDepth})
		traversalFunc(node.Left, currDepth+1)
		traversalFunc(node.Right, currDepth+1)
	}
	traversalFunc(tree.root, 1)

	for _, ele := range nodeQueue {
		depth := ele.Depth
		if len(result) < depth {
			result = append(result, make([]T, 0))
		}
		result[depth-1] = append(result[depth-1], ele.Node.Value)
	}
	return result
}

// getPredecessor 获取某个节点的前驱
func (tree *AVLTree[T]) getPredecessor(node *AVLNode[T]) *AVLNode[T] {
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
	parent := node.parent
	for parent != nil && node == parent.Left {
		node, parent = parent, parent.parent
	}
	return parent
}

// getSuccessor 获取某个节点的后继
func (tree *AVLTree[T]) getSuccessor(node *AVLNode[T]) *AVLNode[T] {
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
	parent := node.parent
	for parent != nil && node == parent.Right {
		node, parent = parent, parent.parent
	}
	return parent
}

// 获取节点高度
func (tree *AVLTree[T]) height(node *AVLNode[T]) int {
	// 空节点高度为0 ，叶节点高度为 1
	if node != nil {
		return node.Height
	}
	return 0
}

// 更新节点高度
func (tree *AVLTree[T]) updateHeight(node *AVLNode[T]) {
	lh := tree.height(node.Left)
	rh := tree.height(node.Right)
	// 节点高度等于最高子树高度 + 1
	if lh > rh {
		node.Height = lh + 1
	} else {
		node.Height = rh + 1
	}
}

// 获取平衡因子
func (tree *AVLTree[T]) balanceFactor(node *AVLNode[T]) int {
	// 空节点平衡因子为 0
	if node == nil {
		return tree.height(node)
	} else {
		// 节点平衡因子 = 左子树高度 - 右子树高度
		return tree.height(node.Left) - tree.height(node.Right)
	}
}

func (tree *AVLTree[T]) isBalance() bool {
	var isBalance func(node *AVLNode[T]) bool
	isBalance = func(node *AVLNode[T]) bool {
		if node == nil {
			//空节点
			return true
		} else if node.Left == nil && node.Right == nil {
			//叶子节点
			return true
		} else if node.Left == nil {
			//左空 右不空
			return node.Right.Height == 1
		} else if node.Right == nil {
			//左不空 右空
			return node.Left.Height == 1
		} else {
			//没有空子,需递归判断左右 且 左右高度差<=1
			bf := tree.balanceFactor(node)
			return isBalance(node.Left) && isBalance(node.Right) && -1 <= bf && bf <= 1
		}
	}
	return isBalance(tree.root)
}

// 右旋
func (tree *AVLTree[T]) rightRotate(node *AVLNode[T]) *AVLNode[T] {
	child := node.Left
	grandChild := child.Right
	// 以 child 为原点，将 node 向右旋转
	child.Right = node
	node.Left = grandChild
	//更新parent
	node.parent = child
	if grandChild != nil {
		grandChild.parent = node
	}
	// 更新节点高度
	tree.updateHeight(node)
	tree.updateHeight(child)
	// 返回旋转后子树的根节点
	return child
}

// 左旋
func (tree *AVLTree[T]) leftRotate(node *AVLNode[T]) *AVLNode[T] {
	child := node.Right
	grandChild := child.Left
	// 以 child 为原点，将 node 向右旋转
	child.Left = node
	node.Right = grandChild
	//更新parent
	node.parent = child
	if grandChild != nil {
		grandChild.parent = node
	}
	// 更新节点高度
	tree.updateHeight(node)
	tree.updateHeight(child)
	// 返回旋转后子树的根节点
	return child
}

// 旋转
func (tree *AVLTree[T]) rotate(node *AVLNode[T]) *AVLNode[T] {
	// 获取节点 node 的平衡因子
	bf := tree.balanceFactor(node)
	//左偏树
	if bf > 1 {
		bf2 := tree.balanceFactor(node.Left)
		if bf2 >= 0 {
			//左左,右旋
			return tree.rightRotate(node)
		} else {
			//左右,先左旋后右旋
			node.Left = tree.leftRotate(node.Left)
			node.Left.parent = node
			return tree.rightRotate(node)
		}
	}
	//右偏树
	if bf < -1 {
		bf2 := tree.balanceFactor(node.Right)
		if bf2 <= 0 {
			//右右,左旋
			return tree.leftRotate(node)
		} else {
			//右左,先右旋后左旋
			node.Right = tree.rightRotate(node.Right)
			node.Right.parent = node
			return tree.leftRotate(node)
		}
	}
	// 平衡树，无须旋转，直接返回
	return node
}

// DebugCheckTreeLine 检查树的各节点之间的父子连接是否正确
// 此方法可以检查insert或delete操作是否正确
func (tree *AVLTree[T]) DebugCheckTreeLine() bool {
	var checkNode func(*AVLNode[T]) bool
	checkNode = func(node *AVLNode[T]) bool {
		if node == nil {
			return true
		}
		left, right := true, true
		if node.Left != nil {
			left = node.Left.parent == node && checkNode(node.Left)
		}
		if node.Right != nil {
			right = node.Right.parent == node && checkNode(node.Right)
		}
		return left && right
	}
	return checkNode(tree.root) && tree.root.parent == nil
}

// DebugPrintTree 层级打印或结构可视化（可选）
func (tree *AVLTree[T]) DebugPrintTree() {
	var printTree func(node *AVLNode[T], depth int)
	printTree = func(node *AVLNode[T], depth int) {
		if node == nil {
			return
		}
		printTree(node.Right, depth+1)
		fmt.Printf("%s%v(h=%d)\n", strings.Repeat("    ", depth), node.Value, node.Height)
		printTree(node.Left, depth+1)
	}

	fmt.Println("Tree Structure:")
	printTree(tree.root, 0)
	fmt.Println()
}
