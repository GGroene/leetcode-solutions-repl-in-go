package exercises

import "testing"

// TestMyAtoi checks MyAtoi with signs, spaces, text, and numbers that do not fit in 32 bits.
func TestMyAtoi(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"   ", 0},
		{"42", 42},
		{"   -42", -42},
		{"+7", 7},
		{"-", 0},
		{"+-12", 0},
		{"1337c0d3", 1337},
		{"words 987", 0},
		{"2147483648", 2147483647},
		{"-2147483649", -2147483648},
		{"99999999999999999999", 2147483647},
	}
	for _, tt := range tests {
		if got := MyAtoi(tt.in); got != tt.want {
			t.Errorf("MyAtoi(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
