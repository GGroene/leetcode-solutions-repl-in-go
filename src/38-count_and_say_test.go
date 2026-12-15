package exercises

import "testing"

// TestCountAndSay checks CountAndSay against the first elements of the sequence.
func TestCountAndSay(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{1, "1"},
		{2, "11"},
		{3, "21"},
		{4, "1211"},
		{5, "111221"},
		{6, "312211"},
	}
	for _, tt := range tests {
		if got := CountAndSay(tt.in); got != tt.want {
			t.Errorf("CountAndSay(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestRLE checks RLE with different starting values.
func TestRLE(t *testing.T) {
	tests := []struct {
		n    int
		in   string
		want string
	}{
		{1, "5", "5"},
		{2, "5", "15"},
		{3, "5", "1115"},
		{4, "22", "22"},
		{2, "aab", "2a1b"},
		{4, "1", "1211"},
	}
	for _, tt := range tests {
		if got := RLE(tt.n, tt.in); got != tt.want {
			t.Errorf("RLE(%d, %q) = %q, want %q", tt.n, tt.in, got, tt.want)
		}
	}
}
