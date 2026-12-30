package main

func isValidParantheses(s string) bool {
	var stack []rune
	mapping := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	for _, ch := range s {
		if openBracket, isClosing := mapping[ch]; isClosing {
			if len(stack) == 0 || stack[len(stack)-1] != openBracket {
				return false
			}

			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, ch)
		}
	}

	return len(stack) == 0
}

// func main() {
// 	firstString := "((({{[]}})))"
// 	fmt.Println(isValidParantheses(firstString))

// 	secondString := "((({{]]}})))"
// 	fmt.Println(isValidParantheses(secondString))
// }
