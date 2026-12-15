package exercises

// LongestPalindrome returns the longest palindromic substring of s.
func LongestPalindrome(s string) string {
	runes := []rune(s)
	n := len(runes)
	if n < 2 {
		return s
	}
	maxLeft, maxLength := 0, 1

	for rightPtr := 1; rightPtr < n; rightPtr++ {
		for leftPtr := range rightPtr {
			check := true
			for i := leftPtr; i < rightPtr-(rightPtr-leftPtr)/2; i++ {
				if runes[i] != runes[rightPtr+leftPtr-i] {
					check = false
					break
				}
			}
			if check && rightPtr-leftPtr+1 > maxLength {
				maxLeft = leftPtr
				maxLength = rightPtr - leftPtr + 1
			}
		}
	}
	return string(runes[maxLeft : maxLeft+maxLength])
}
