package main

import (
	"container/heap"
	"fmt"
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

func main() {
	h := &IntMinHeap{}
	heap.Init(h)

	nums := [6]int{45, 123, 888, 10000, 4, 7}
	k := 3

	for _, num := range nums {
		heap.Push(h, num)
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	fmt.Println((*h)[0])
}
