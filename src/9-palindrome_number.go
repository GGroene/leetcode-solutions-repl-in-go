package exercises

// IsPalindrome reports whether the digits of x read the same in both directions. Negative numbers never do.
func IsPalindrome(x int) bool {
	// a number ending in 0 can only be a palindrome if it is 0 itself
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	// only the last half of the digits is reversed, which can never overflow
	reversed := 0
	for x > reversed {
		reversed = 10*reversed + x%10
		x /= 10
	}
	// with an odd number of digits, the middle digit ends up in reversed and can be ignored
	return x == reversed || x == reversed/10
}
