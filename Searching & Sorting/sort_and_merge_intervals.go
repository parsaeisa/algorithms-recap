package main

import (
	"fmt"
	"sort"
)

func mergeIntervals(intervals [][]int) [][]int {
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	merged := intervals[:1]

	for _, interval := range intervals[1:] {
		lastMergedInterval := merged[len(merged)-1]
		if interval[0] < lastMergedInterval[1] {
			if interval[1] > lastMergedInterval[1] {
				lastMergedInterval[1] = interval[1]
			}

			merged[len(merged)-1] = lastMergedInterval
		} else {
			merged = append(merged, interval)
		}
	}

	fmt.Println(merged)

	return [][]int{}
}

// func main() {
// 	intervals := [][]int{{1, 3}, {2, 6}, {9, 15}, {8, 10}, {25, 26}}

// 	mergeIntervals(intervals)
// }
