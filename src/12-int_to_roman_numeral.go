package exercises

// IntToRoman converts num to a roman numeral.
func IntToRoman(num int) string {
	romanNum := ""
	for range num / 1000 {
		romanNum += "M"
		num -= 1000
	}
	if num/100 == 9 {
		romanNum += "CM"
		num -= 900
	}
	if num/100 >= 5 {
		romanNum += "D"
		num -= 500
	}
	if num/100 == 4 {
		romanNum += "CD"
		num -= 400
	}
	for range num / 100 {
		romanNum += "C"
		num -= 100
	}
	if num/10 == 9 {
		romanNum += "XC"
		num -= 90
	}
	if num/10 >= 5 {
		romanNum += "L"
		num -= 50
	}
	if num/10 == 4 {
		romanNum += "XL"
		num -= 40
	}
	for range num / 10 {
		romanNum += "X"
		num -= 10
	}
	if num == 9 {
		romanNum += "IX"
		num -= 9
	}
	if num >= 5 {
		romanNum += "V"
		num -= 5
	}
	if num == 4 {
		romanNum += "IV"
		num -= 4
	}
	for range num {
		romanNum += "I"
		num -= 1
	}
	return romanNum
}
