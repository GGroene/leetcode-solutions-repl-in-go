package exercises

// TrailingZeroes returns the number of trailing zeroes in the factorial of n.
func TrailingZeroes(n int) int {
	zeros := 0

	// Since trailing zeroes only arise from factors of 10 (2*5), only factors of 5 will cause trailing zeroes
	// Due to 5 being less common, this will be the bottleneck and thus only factors of 5 will contribute.
	// This method avoids integer overflow by not having to calculate the full factorial.

	for n > 0 {
		n /= 5
		zeros += n
	}

	return zeros
}
