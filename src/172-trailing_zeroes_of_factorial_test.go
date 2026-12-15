package exercises

import "testing"

// TestTrailingZeroes checks TrailingZeroes against known factorials.
func TestTrailingZeroes(t *testing.T) {
	tests := []struct {
		in   int
		want int
	}{
		{0, 0},
		{3, 0},
		{5, 1},
		{24, 4},
		{25, 6},
		{125, 31},
		{10000, 2499},
	}
	for _, tt := range tests {
		if got := TrailingZeroes(tt.in); got != tt.want {
			t.Errorf("TrailingZeroes(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
