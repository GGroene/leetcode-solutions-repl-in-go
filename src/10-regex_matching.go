package exercises

// IsMatch reports whether the pattern p matches all of s, where . matches any single character
// and * matches zero or more of the character before it.
func IsMatch(s string, p string) bool {
	// tab[i][j] is true when the first i characters of s match the first j characters of p
	tab := make([][]bool, len(s)+1)
	for i := range tab {
		tab[i] = make([]bool, len(p)+1)
	}
	tab[0][0] = true

	for i := 0; i <= len(s); i++ {
		for j := 1; j <= len(p); j++ {
			if p[j-1] == '*' {
				if j < 2 {
					// a leading * has no character to repeat, so it never matches
					continue
				}
				// either use the x* zero times, or let it consume one more character of s
				tab[i][j] = tab[i][j-2] || (i > 0 && matchesChar(s[i-1], p[j-2]) && tab[i-1][j])
			} else {
				tab[i][j] = i > 0 && matchesChar(s[i-1], p[j-1]) && tab[i-1][j-1]
			}
		}
	}
	return tab[len(s)][len(p)]
}

// matchesChar reports whether a single pattern character matches c.
func matchesChar(c, pattern byte) bool {
	return pattern == '.' || pattern == c
}
