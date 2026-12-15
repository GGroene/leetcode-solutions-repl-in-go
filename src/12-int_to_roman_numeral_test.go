package exercises

import "testing"

// TestIntToRoman checks IntToRoman against known numerals.
func TestIntToRoman(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{3, "III"},
		{4, "IV"},
		{9, "IX"},
		{58, "LVIII"},
		{1994, "MCMXCIV"},
		{3749, "MMMDCCXLIX"},
	}
	for _, tt := range tests {
		if got := IntToRoman(tt.in); got != tt.want {
			t.Errorf("IntToRoman(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestRomanRoundTrip checks that converting 1 to 3999 to a roman numeral and back gives the same number.
func TestRomanRoundTrip(t *testing.T) {
	for n := 1; n <= 3999; n++ {
		if got := RomanToInt(IntToRoman(n)); got != n {
			t.Errorf("RomanToInt(%q) = %d, want %d", IntToRoman(n), got, n)
		}
	}
}
