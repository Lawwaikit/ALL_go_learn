package tree

import (
	"fmt"
	"testing"
)

func TestBase(t *testing.T) {
	// 测试int类型BST
	intBST := NewBST[int](func(a, b int) bool { return a < b })
	node12, _ := intBST.Insert(12)
	node05, _ := intBST.Insert(5)
	node02, _ := intBST.Insert(2)
	node09, _ := intBST.Insert(9)
	node10, _ := intBST.Insert(10)
	node18, _ := intBST.Insert(18)
	node15, _ := intBST.Insert(15)
	node14, _ := intBST.Insert(14)
	node17, _ := intBST.Insert(17)
	node16, _ := intBST.Insert(16)
	node19, _ := intBST.Insert(19)
	var ok bool
	_, ok = intBST.Search(3)
	fmt.Println("Int BST Search 3:", ok)                           // 应输出 true
	fmt.Println("Int BST InOrder  :", intBST.InOrderTraversal())   // 应输出 [3 5 7]
	fmt.Println("Int BST PreOrder :", intBST.PreOrderTraversal())  // 应输出 [5 3 7]
	fmt.Println("Int BST PostOrder:", intBST.PostOrderTraversal()) // 应输出 [3 7 5]
	fmt.Println("Int BST Height:", intBST.Height())                // 应输出2
	fmt.Println("Int BST LevelOrderTraversal:", intBST.LevelOrderTraversal())

	fmt.Printf("pre:%s, curr:{Val:12}, suc:%s\n", intBST.GetPredecessor(node12), intBST.GetSuccessor(node12))
	fmt.Printf("pre:%s, curr:{Val:05}, suc:%s\n", intBST.GetPredecessor(node05), intBST.GetSuccessor(node05))
	fmt.Printf("pre:%s, curr:{Val:02}, suc:%s\n", intBST.GetPredecessor(node02), intBST.GetSuccessor(node02))
	fmt.Printf("pre:%s, curr:{Val:09}, suc:%s\n", intBST.GetPredecessor(node09), intBST.GetSuccessor(node09))
	fmt.Printf("pre:%s, curr:{Val:10}, suc:%s\n", intBST.GetPredecessor(node10), intBST.GetSuccessor(node10))
	fmt.Printf("pre:%s, curr:{Val:18}, suc:%s\n", intBST.GetPredecessor(node18), intBST.GetSuccessor(node18))
	fmt.Printf("pre:%s, curr:{Val:15}, suc:%s\n", intBST.GetPredecessor(node15), intBST.GetSuccessor(node15))
	fmt.Printf("pre:%s, curr:{Val:14}, suc:%s\n", intBST.GetPredecessor(node14), intBST.GetSuccessor(node14))
	fmt.Printf("pre:%s, curr:{Val:17}, suc:%s\n", intBST.GetPredecessor(node17), intBST.GetSuccessor(node17))
	fmt.Printf("pre:%s, curr:{Val:16}, suc:%s\n", intBST.GetPredecessor(node16), intBST.GetSuccessor(node16))
	fmt.Printf("pre:%s, curr:{Val:19}, suc:%s\n", intBST.GetPredecessor(node19), intBST.GetSuccessor(node19))

	intBST.Print()
	intBST.Delete(15)
	fmt.Println("CheckTreeLine:", intBST.CheckTreeLine())
	intBST.Print()
	fmt.Println()
}
