package exercises

func Convert(s string, numRows int) string {
	n := len(s)
	if numRows <= 1 || numRows >= n {
		return s
	}
	var rowStacks = make([]string, numRows)
	var ans string

	for i := range n {
		rowStacks[fold(i, numRows-1)] = rowStacks[fold(i, numRows-1)] + string(s[i])
	}

	for j := range numRows {
		ans = ans + rowStacks[j]
	}
	return ans

}
func fold(n int, thr int) int {
	if n%(2*thr) < thr {
		return n % thr
	} else {
		return thr - n%thr
	}
}
