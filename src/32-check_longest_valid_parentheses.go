package exercises

// LongestValidParentheses returns the length of the longest substring of s that consists of valid parentheses.
func LongestValidParentheses(s string) int {
	stack := []int{-1}
	ans := 0

	for i := range len(s) {
		if s[i] == '(' {
			stack = append(stack, i)
		} else if s[i] == ')' {
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				stack = append(stack, i)
			} else {
				ans = max(ans, i-stack[len(stack)-1])
			}
		} else {
			// any other character breaks up the valid substring
			stack = []int{i}
		}
	}
	return ans
}
