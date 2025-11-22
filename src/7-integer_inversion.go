package exercises

import (
	"math"
)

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
