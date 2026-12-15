package exercises

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"()", true},
		{"()[]{}", true},
		{"([{}])", true},
		{"(]", false},
		{"([)]", false},
		{"(", false},
		{")", false},
	}
	for _, tt := range tests {
		if got := IsValid(tt.in); got != tt.want {
			t.Errorf("IsValid(%q) = %t, want %t", tt.in, got, tt.want)
		}
	}
}
