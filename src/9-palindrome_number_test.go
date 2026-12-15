package exercises

import (
	"math"
	"strconv"
	"testing"
)

// TestIsPalindrome compares IsPalindrome against reversing the number as a string.
func TestIsPalindrome(t *testing.T) {
	inputs := []int{-121, 10000000001, 12345678987654321, 12345678987654322, math.MaxInt64}
	for x := range 20000 {
		inputs = append(inputs, x)
	}
	for _, x := range inputs {
		s := strconv.Itoa(x)
		want := s == reversed(s)
		if got := IsPalindrome(x); got != want {
			t.Errorf("IsPalindrome(%d) = %t, want %t", x, got, want)
		}
	}
}
