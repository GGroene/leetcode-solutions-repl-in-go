package exercises

import "testing"

// TestConvert checks Convert against known conversions.
func TestConvert(t *testing.T) {
	tests := []struct {
		in   string
		rows int
		want string
	}{
		{"PAYPALISHIRING", 3, "PAHNAPLSIIGYIR"},
		{"PAYPALISHIRING", 4, "PINALSIGYAHRPI"},
		{"A", 1, "A"},
		{"AB", 1, "AB"},
		{"AB", 5, "AB"},
		{"héllo", 2, "hloél"},
	}
	for _, tt := range tests {
		if got := Convert(tt.in, tt.rows); got != tt.want {
			t.Errorf("Convert(%q, %d) = %q, want %q", tt.in, tt.rows, got, tt.want)
		}
	}
}
