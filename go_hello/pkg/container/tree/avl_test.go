package tree

import (
	"fmt"
	"testing"
)

func TestAVL_Insert_Search_Delete(t *testing.T) {
	less := func(a, b int) bool { return a < b }
	tree := NewAVLTree[int](less)

	vals := []int{10, 20, 5, 6, 15, 30, 25}
	for _, v := range vals {
		tree.Insert(v)
	}

	// Search test
	for _, v := range vals {
		if node, ok := tree.Search(v); !ok || node.Value != v {
			t.Errorf("Search failed for value %d", v)
		}
	}
	if _, ok := tree.Search(999); ok {
		t.Errorf("Expected Search(999) to fail")
	}

	// InOrderTraversal should be sorted
	got := tree.InOrderTraversal()
	expected := []int{5, 6, 10, 15, 20, 25, 30}
	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("InOrderTraversal[%d] = %d; want %d", i, got[i], expected[i])
		}
	}

	// Delete node with 2 children
	tree.Delete(10)
	if _, ok := tree.Search(10); ok {
		t.Errorf("Expected 10 to be deleted")
	}
	if !tree.isBalance() {
		t.Errorf("Tree is not balanced after delete")
	}

	// Debug checks
	if !tree.DebugCheckTreeLine() {
		t.Errorf("Tree parent links incorrect")
	}
}

func TestAVL_LevelOrder(t *testing.T) {
	less := func(a, b int) bool { return a < b }
	tree := NewAVLTree[int](less)

	// 插入顺序将促使树进行多次旋转
	for _, v := range []int{5, 10, 1, 0, 2, 8, 15} {
		tree.Insert(v)
	}

	levels := tree.LevelOrderTraversal()
	for i, level := range levels {
		fmt.Printf("Level %d: %v\n", i+1, level)
	}

	if !tree.isBalance() {
		t.Errorf("Tree is not balanced after insertions")
	}
}
