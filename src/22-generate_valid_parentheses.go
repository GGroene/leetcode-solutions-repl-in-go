package exercises

// GenerateParenthesis returns all valid combinations of n pairs of parentheses.
func GenerateParenthesis(n int) []string {
	return dfs(n, 1, 0, "(")
}

// dfs returns all valid combinations of n pairs that start with temp,
// which contains the given number of open and close parentheses.
func dfs(n, open, close int, temp string) (ans []string) {
	if len(temp) == 2*n-1 {
		ans = append(ans, temp+")")
		return ans
	}
	if open < n {
		ans = append(ans, dfs(n, open+1, close, temp+"(")...)
	}
	if close < open {
		ans = append(ans, dfs(n, open, close+1, temp+")")...)
	}
	return ans
}
