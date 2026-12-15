package exercises

import (
	"strings"
	"testing"
)

// TestLongestValidParentheses compares LongestValidParentheses against checking every substring.
func TestLongestValidParentheses(t *testing.T) {
	for _, s := range append(allStrings("()a", 7), ")()())", "(é)()") {
		want := 0
		for i := range len(s) {
			for j := i + 1; j <= len(s); j++ {
				if sub := s[i:j]; strings.Trim(sub, "()") == "" && IsValid(sub) {
					want = max(want, j-i)
				}
			}
		}
		if got := LongestValidParentheses(s); got != want {
			t.Errorf("LongestValidParentheses(%q) = %d, want %d", s, got, want)
		}
	}
}
