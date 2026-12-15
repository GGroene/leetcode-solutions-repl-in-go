package exercises

import (
	"regexp"
	"strings"
	"testing"
)

// TestIsMatch compares IsMatch against the regexp package of the standard library.
func TestIsMatch(t *testing.T) {
	inputs := allStrings("abx", 4)
	for _, p := range allStrings("ab.*", 4) {
		if strings.HasPrefix(p, "*") || strings.Contains(p, "**") {
			// not a valid pattern, there is no character to repeat
			continue
		}
		re := regexp.MustCompile("^(?:" + p + ")$")
		for _, s := range inputs {
			if got, want := IsMatch(s, p), re.MatchString(s); got != want {
				t.Errorf("IsMatch(%q, %q) = %t, want %t", s, p, got, want)
			}
		}
	}
}
