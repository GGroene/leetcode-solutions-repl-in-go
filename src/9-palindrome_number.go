package exercises

func IsPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	if x < 10 {
		return true
	}
	if Reverse(x) == x {
		return true
	}
	return false
}
