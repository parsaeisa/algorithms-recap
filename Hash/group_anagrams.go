package main

import (
	"fmt"
	"sort"
)

func groupAnagrams(words []string) [][]string {
	groupsWithKey := make(map[string][]string)

	for _, word := range words {
		bytes := []byte(word)
		sort.Slice(bytes, func(i, j int) bool {
			return bytes[i] > bytes[j]
		})
		key := string(bytes)

		groupsWithKey[key] = append(groupsWithKey[key], word)
	}

	groups := make([][]string, 0, len(groupsWithKey))
	for _, group := range groupsWithKey {
		groups = append(groups, group)
	}

	return groups
}

func main() {
	words := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	fmt.Println(groupAnagrams(words))
}
