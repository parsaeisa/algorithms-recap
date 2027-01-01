package main

import "fmt"

type TreeNode struct {
	val   int
	left  *TreeNode // Only pointers are allowed. Only using TreeNode can cause recursive struct error.
	right *TreeNode
}

func levelOrder(root *TreeNode) [][]int {
	output := [][]int{}

	if root == nil {
		return output
	}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		levelSize := len(queue)
		level := []int{}

		for i := 0; i < levelSize; i++ {
			currentNode := queue[0]
			queue = queue[1:]

			level = append(level, currentNode.val)

			if currentNode.left != nil { // Always check nil reference for pointers
				queue = append(queue, currentNode.left)
			}
			if currentNode.right != nil {
				queue = append(queue, currentNode.right)
			}
		}

		output = append(output, level)
	}

	return output
}

func main() {
	root := &TreeNode{
		val:  3,
		left: &TreeNode{val: 9},
		right: &TreeNode{
			val:   20,
			left:  &TreeNode{val: 15},
			right: &TreeNode{val: 7},
		},
	}

	fmt.Println(levelOrder(root))
}
