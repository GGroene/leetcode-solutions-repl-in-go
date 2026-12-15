package exercises

import (
	"strings"
	"testing"
)

// TestLongestPalindrome compares LongestPalindrome against checking every substring.
func TestLongestPalindrome(t *testing.T) {
	for _, s := range append(allStrings("abé", 6), "babad", "forgeeksskeegfor") {
		runes := []rune(s)
		want := 0
		for i := range runes {
			for j := i + 1; j <= len(runes); j++ {
				if sub := string(runes[i:j]); sub == reversed(sub) {
					want = max(want, j-i)
				}
			}
		}

		// several palindromes can share the longest length, so any of those is accepted
		got := LongestPalindrome(s)
		if len([]rune(got)) != want || got != reversed(got) || !strings.Contains(s, got) {
			t.Errorf("LongestPalindrome(%q) = %q, want a palindrome of length %d", s, got, want)
		}
	}
}
