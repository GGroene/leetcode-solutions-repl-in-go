package exercises

import "math"

// MyAtoi converts the number at the start of s to an integer, ignoring leading spaces and anything after the number.
// It returns 0 if there is no number, and the nearest 32-bit integer if the number does not fit.
func MyAtoi(s string) int {
	i, n := 0, len(s)
	num := 0

	for i < n && s[i] == ' ' {
		i++
	}

	if i == n {
		return 0
	}

	sign := 1
	switch s[i] {
		case '-' :{
			sign = -1
			i++
		}
		case '+' :{
			i++
		}
	}
	for i < n && s[i] >= '0' && s[i] <= '9' {
		num = num*10 + int(s[i]-'0')
		i++
		if num > math.MaxInt32 {
			break
		}
	}

	if num > math.MaxInt32 {
		if sign == 1 {
			return math.MaxInt32
		}
		return math.MinInt32
	}
	return sign * num
}
