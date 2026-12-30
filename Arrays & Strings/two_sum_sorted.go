package main

import "fmt"

func twoSumSorted(nums []int, target int) []int {
	left, right := 0, len(nums)-1

	for left < right {
		curr := nums[left] + nums[right]
		if curr == target {
			return []int{left, right}
		} else if curr > target {
			right--
		} else {
			left++
		}
	}

	return []int{}
}

func main() {
	nums := []int{1, 2, 56, 220, 1120}
	fmt.Println(twoSumSorted(nums, 276))
}
