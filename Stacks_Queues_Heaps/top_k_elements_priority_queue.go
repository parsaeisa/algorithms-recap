package main

import (
	"container/heap"
)

type IntMinHeap []int

func (h IntMinHeap) Len() int           { return len(h) }
func (h IntMinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntMinHeap) Pop() any {
	n := len(*h)
	old := *h
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func (h *IntMinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func findKthLargest(nums []int, k int) int {
	h := &IntMinHeap{}
	heap.Init(h)

	for _, num := range nums {
		heap.Push(h, num)
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	return (*h)[0]
}

// func main() {
// 	nums := []int{45, 123, 888, 10000, 4, 7}
// 	k := 3

// 	fmt.Println(findKthLargest(nums, k))
// }
