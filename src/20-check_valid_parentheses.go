package exercises

// IsValid reports whether every bracket in s is closed by the same type of bracket, in the correct order.
func IsValid(s string) bool {
	stack := []rune{}
	hash := map[rune]rune{')': '(', '}': '{', ']': '['}

	for _, char := range s {
		if match, found := hash[char]; found {
			if len(stack) > 0 && stack[len(stack)-1] == match {
				stack = stack[:len(stack)-1]
			} else {
				return false
			}
		} else {
			stack = append(stack, char)
		}
	}
	return len(stack) == 0
}
