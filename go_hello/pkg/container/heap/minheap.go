package heap

type Heap[T any] struct {
	elements []T
	less     func(a, b T) bool
}

func NewHeap[T any](less func(a, b T) bool) *Heap[T] {
	return &Heap[T]{
		elements: make([]T, 0),
		less:     less,
	}
}

// Push 插入元素
func (h *Heap[T]) Push(val T) {
	h.elements = append(h.elements, val)
	h.heapifyUp(len(h.elements) - 1)
}

// Peek 查看堆顶
func (h *Heap[T]) Peek() T {
	if h.Size() == 0 {
		var zero T
		return zero
	}
	return h.elements[0]
}

// Pop 弹出堆顶元素
func (h *Heap[T]) Pop() T {
	if h.Size() == 0 {
		var zero T
		return zero
	}
	result := h.elements[0]
	first := h.elements[len(h.elements)-1]
	h.elements[0] = first
	h.elements = h.elements[:len(h.elements)-1]
	h.heapifyDown(0)
	return result
}

// Size 堆大小
func (h *Heap[T]) Size() int {
	return len(h.elements)
}

func (h *Heap[T]) heapifyUp(idx int) bool {
	for idx > 0 {
		parIdx := (idx - 1) / 2
		if h.less(h.elements[parIdx], h.elements[idx]) {
			//if h.elements[idx] >= h.elements[parIdx] {
			break
		}
		h.elements[idx], h.elements[parIdx] = h.elements[parIdx], h.elements[idx]
		idx = parIdx
	}
	return true
}

func (h *Heap[T]) heapifyDown(idx int) bool {
	for idx < len(h.elements) {
		leftIdx := idx*2 + 1
		rightIdx := idx*2 + 2
		smallestIdx := idx
		if leftIdx < len(h.elements) && h.less(h.elements[leftIdx], h.elements[idx]) {
			//如果左子较小
			smallestIdx = leftIdx
		}
		if rightIdx < len(h.elements) && h.less(h.elements[rightIdx], h.elements[idx]) {
			//如果右子较小
			smallestIdx = rightIdx
		}
		if smallestIdx == idx {
			// 根小
			break
		}
		h.elements[idx], h.elements[smallestIdx] = h.elements[smallestIdx], h.elements[idx]
		idx = smallestIdx
	}
	return true
}
