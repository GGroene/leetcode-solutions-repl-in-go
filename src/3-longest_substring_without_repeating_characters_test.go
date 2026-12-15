package exercises

import "testing"

// TestLengthOfLongestSubstring checks LengthOfLongestSubstring against known strings.
func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"abba", 2},
		{"é", 1},
		{"éaéb", 3},
	}
	for _, tt := range tests {
		if got := LengthOfLongestSubstring(tt.in); got != tt.want {
			t.Errorf("LengthOfLongestSubstring(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
