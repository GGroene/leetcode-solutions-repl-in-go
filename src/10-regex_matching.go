package exercises

import (
	"fmt"
	"strings"
)

// FIXME: work in progress
func IsMatch(s string, p string) bool {
	lastc := ' '
	for i, c := range p {
		if c == '*' {
			lastv := ' '
			for j, v := range s {
				if lastc == '.' || v == lastc || v == lastv {
					tmpStr := strings.Clone(s)
					fmt.Println(tmpStr[j+1:], string(p[i+1:]))
					if len(p) == i+1 || IsMatch(tmpStr[j+1:], string(p[i+1:])) {
						return true
					}
					lastv = v
				} else {
					continue
				}
			}
		} else {
			if len(p) > i+1 && p[i+1] == '*' {
				lastc = c
				continue
			}
			if len(s) == 0 {
				return false
			} else if len(s) == 1 {
				s = ""
			} else {
				if c == '.' {
					s = s[1:]
				} else if c == rune(s[0]) {
					s = s[1:]
				} else {
					return false
				}
			}
		}
		lastc = c
	}
	return len(s) == 0
}
