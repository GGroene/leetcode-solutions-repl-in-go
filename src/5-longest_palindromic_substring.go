package exercises

func LongestPalindrome(s string) string {
	n := len(s)
	if n < 2 {
		return s
	}
	maxLeft, maxLength := 0, 1

	for rightPtr := 1; rightPtr < n; rightPtr++ {
		for leftPtr := range rightPtr {
			check := true
			for i := leftPtr; i < rightPtr-(rightPtr-leftPtr)/2; i++ {
				if s[i] != s[rightPtr+leftPtr-i] {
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
	return s[maxLeft : maxLeft+maxLength]
}
