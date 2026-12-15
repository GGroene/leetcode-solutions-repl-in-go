package exercises

import (
	"math"
)

// Reverse returns x with its digits reversed, or 0 if the result does not fit in 32 bits.
// It expects x itself to fit in 32 bits, larger values can give a result just past that limit.
func Reverse(x int) int {
	ans := 0
	for x != 0 {
		if ans < math.MinInt32/10 || ans > math.MaxInt32/10 {
			return 0
		}
		ans = 10*ans + x%10
		x = x / 10
	}
	return ans
}
