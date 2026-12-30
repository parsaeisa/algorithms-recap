package main

func isAnagram(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	counts := make(map[rune]int)
	for _, c := range s {
		counts[c]++
	}

	for _, c := range t {
		if counts[c] == 0 {
			return false
		}
		counts[c]--
	}

	return true
}

// func main() {
// 	fmt.Println(isAnagram("anagram", "nagaram"))
// 	fmt.Println(isAnagram("anagram", "nagaaaram"))
// 	fmt.Println(isAnagram("anagram", "nagbbaram"))
// }
