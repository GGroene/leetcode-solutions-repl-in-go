package exercises

func LengthOfLongestSubstring(s string) int {
	utf8count := [128]int{}
	leftPtr, ans := 0, 0

	for rightPtr, value := range s {
		utf8count[value]++
		for utf8count[value] > 1 {
			utf8count[s[leftPtr]]--
			leftPtr++
		}
		ans = max(ans, rightPtr-leftPtr+1)
	}
	return ans
}
