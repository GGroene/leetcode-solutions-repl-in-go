package exercises

import "testing"

// TestReverse checks Reverse, including results that do not fit in 32 bits.
func TestReverse(t *testing.T) {
	tests := []struct {
		in   int
		want int
	}{
		{123, 321},
		{-123, -321},
		{120, 21},
		{0, 0},
		{2147483647, 0},
		{-2147483648, 0},
		{1463847412, 2147483641},
	}
	for _, tt := range tests {
		if got := Reverse(tt.in); got != tt.want {
			t.Errorf("Reverse(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
