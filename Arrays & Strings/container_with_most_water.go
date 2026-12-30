package main

import "fmt"

func containerWithMostWater(heights []int) ([]int, int) {
	left, right := 0, len(heights)-1

	maxArea := 0
	maxLeft, maxRight := 0, 0

	for left < right {
		curr := heights[left] * heights[right]
		if curr > maxArea {
			maxArea = curr
			maxLeft, maxRight = left, right
		}

		if heights[left] < heights[right] {
			left++
		} else {
			right--
		}
	}

	return []int{maxLeft, maxRight}, maxArea
}

func main() {
	heights := []int{1, 8, 12, 15, 7, 30}
	fmt.Println(containerWithMostWater(heights))
}
