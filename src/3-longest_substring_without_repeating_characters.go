package exercises

// LengthOfLongestSubstring returns the length of the longest substring of s without repeating characters.
func LengthOfLongestSubstring(s string) int {
	runes := []rune(s)
	count := map[rune]int{}
	leftPtr, ans := 0, 0

	for rightPtr, value := range runes {
		count[value]++
		for count[value] > 1 {
			count[runes[leftPtr]]--
			leftPtr++
		}
		ans = max(ans, rightPtr-leftPtr+1)
	}
	return ans
}
