package exercises

import (
	"fmt"
)

func CountAndSay(n int) string {
	return RLE(n, "1")
}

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
