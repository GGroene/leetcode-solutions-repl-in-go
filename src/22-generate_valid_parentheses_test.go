package exercises

import "testing"

// TestGenerateParenthesis checks that all combinations are valid and unique, and that none are missing.
func TestGenerateParenthesis(t *testing.T) {
	// the number of combinations follows the Catalan numbers
	for n, want := range map[int]int{1: 1, 2: 2, 3: 5, 4: 14, 5: 42, 8: 1430} {
		seen := map[string]bool{}
		for _, s := range GenerateParenthesis(n) {
			if len(s) != 2*n || !IsValid(s) {
				t.Errorf("GenerateParenthesis(%d) contains invalid combination %q", n, s)
			}
			seen[s] = true
		}
		if len(seen) != want {
			t.Errorf("GenerateParenthesis(%d) has %d unique combinations, want %d", n, len(seen), want)
		}
	}
}
