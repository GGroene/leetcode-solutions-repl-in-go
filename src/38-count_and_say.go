package exercises

import (
	"fmt"
)

// CountAndSay returns the nth element of the count-and-say sequence, which starts with "1".
func CountAndSay(n int) string {
	return RLE(n, "1")
}

// RLE returns the nth element of the count-and-say sequence, by run-length encoding the element before it.
// The in argument has no effect, since the sequence always starts with "1".
func RLE(n int, in string) string {
	if n <= 1 {
		return "1"
	}
	nStr := RLE(n-1, in)
	count := []int{}
	chars := []rune{}
	out := ""
	for i, v := range nStr {
		if i == 0 || v != chars[len(chars)-1] {
			count = append(count, 1)
			chars = append(chars, v)
		} else {
			count[len(count)-1]++
		}
	}
	for i := range len(count) {
		out = out + fmt.Sprintf("%d", count[i]) + string(chars[i])
	}
	return out
}
