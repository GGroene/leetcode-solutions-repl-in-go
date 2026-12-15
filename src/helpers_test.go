package exercises

// allStrings returns every string over the alphabet with a length of at most maxLen.
func allStrings(alphabet string, maxLen int) []string {
	out := []string{""}
	last := out
	for range maxLen {
		next := []string{}
		for _, s := range last {
			for _, c := range alphabet {
				next = append(next, s+string(c))
			}
		}
		out = append(out, next...)
		last = next
	}
	return out
}

// reversed returns s with its characters in the opposite order.
func reversed(s string) string {
	out := ""
	for _, c := range s {
		out = string(c) + out
	}
	return out
}
