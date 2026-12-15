package exercises

import (
	"slices"
	"testing"
)

// TestSearch searches for every value, and the missing values around them, in every rotation.
func TestSearch(t *testing.T) {
	for size := range 9 {
		for rotation := range max(size, 1) {
			nums := make([]int, size)
			for i := range nums {
				nums[i] = 2 * ((i + rotation) % size)
			}
			for target := -1; target <= 2*size; target++ {
				want := slices.Index(nums, target)
				if got := Search(nums, target); got != want {
					t.Errorf("Search(%v, %d) = %d, want %d", nums, target, got, want)
				}
			}
		}
	}
}
