package exercises

// RomanToInt converts the roman numeral s to an integer. Characters other than MDCLXVI are ignored.
func RomanToInt(s string) int {
	num := 0
	for i, v := range s {
		switch string(v) {
		case "M":
			num += 1000
		case "D":
			num += 500
		case "C":
			if i < len(s)-1 && (string(s[i+1]) == "M" || string(s[i+1]) == "D") {
				num -= 100
			} else {
				num += 100
			}
		case "L":
			num += 50
		case "X":
			if i < len(s)-1 && (string(s[i+1]) == "C" || string(s[i+1]) == "L") {
				num -= 10
			} else {
				num += 10
			}
		case "V":
			num += 5
		case "I":
			if i < len(s)-1 && (string(s[i+1]) == "X" || string(s[i+1]) == "V") {
				num -= 1
			} else {
				num += 1
			}
		}
	}
	return num
}
