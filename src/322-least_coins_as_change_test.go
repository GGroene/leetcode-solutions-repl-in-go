package exercises

import "testing"

// TestCoinChange checks CoinChange against known amounts.
func TestCoinChange(t *testing.T) {
	tests := []struct {
		coins  []int
		amount int
		want   int
	}{
		{[]int{1, 2, 5}, 11, 3},
		{[]int{2}, 3, -1},
		{[]int{1}, 0, 0},
		{[]int{2, 3, 7}, 1, -1},
		{[]int{2, 3, 7}, 11, 3},
		{[]int{186, 419, 83, 408}, 6249, 20},
		{[]int{2, 3, 7}, 1_000_000, 142859},
		{[]int{}, 5, -1},
		{[]int{1}, -1, -1},
	}
	for _, tt := range tests {
		if got := CoinChange(tt.coins, tt.amount); got != tt.want {
			t.Errorf("CoinChange(%v, %d) = %d, want %d", tt.coins, tt.amount, got, tt.want)
		}
	}
}
