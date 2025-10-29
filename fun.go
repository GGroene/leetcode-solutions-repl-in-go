package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"slices"
)

func main() {
	repl()
}

// helper functions
func Atoi(s string) int {
	x, _ := strconv.Atoi(s)
	return x
}

func prompt(s string) { fmt.Printf("(%s)> ", s) }

func repl() {
	reader := bufio.NewScanner(os.Stdin)

	prompt("_")
	problem := 0
	for reader.Scan() {
		text := reader.Text()
		if text == "" {
			prompt("_")
			continue
		}
		fmt.Println("")
		if text == "qq" {
			return
		}
		if text == "q" || text == "exit" {
			if problem == 0 {
				return
			} else {
				problem = 0
				prompt("_")
				continue
			}
		}
		if problem == 0 {
			if text == "h" || text == "help" || text == "?" {
				listProblems()
				prompt("_")
				continue
			}

			num, err := strconv.Atoi(text)
			if err != nil {
				fmt.Println(err)
				prompt("_")
				continue
			}
			problem = num
			IO(problem)
		} else {
			processInput(problem, text)
		}
		prompt(fmt.Sprintf("%d", problem))
	}
}

func listProblems() {
	fmt.Print(
		3, "   Longest Substring Without Repeating Characters\n",
		5, "   Longest Palindromic Substring\n",
		6, "   Zigzag Conversion\n",
		7, "   Reverse Integer\n",
		8, "   String to Integer (atoi)\n",
		9, "   Palindrome Number\n",
		10, "  Regular Expression Matching\n",
		12, "  Integer to Roman\n",
		13, "  Roman to Integer\n",
		20, "  Valid Parentheses\n",
		22, "  Generate Parentheses\n",
		32, "  Longest Valid Parentheses\n",
		33, "  Search in Rotated Sorted Array\n",
		38, "  Count and Say\n",
		172, "  Factorial Trailing Zeroes\n",
		174, "  Dungeon Game\n",
		322, "  Coin Change\n",
	)
}

func IO(n int) {
	switch n {
	case 3:
		fmt.Println("string -> length of longest substring")
	case 5:
		fmt.Println("string -> length of longest palindrome")
	case 6:
		fmt.Println("string (white) int -> zigzag text problem")
	case 7:
		fmt.Println("int -> reverse order int")
	case 8:
		fmt.Println("string of numbers -> homebrew string to int")
	case 9:
		fmt.Println("int -> check if int is palindromic")
	case 10:
		fmt.Println("string (white) string -> check if regEx in args[1] matches args[0]")
	case 12:
		fmt.Println("int -> roman numeral conversion")
	case 13:
		fmt.Println("string of MDCLXVI -> roman numeral conversion")
	case 20:
		fmt.Println("string of ()[]{} -> check if valid brackets")
	case 22:
		fmt.Println("int -> all valid sets of [int] () combinations")
	case 32:
		fmt.Println("string of () -> longest valid parenthesis substring")
	case 33:
		fmt.Println("int -> binary search in rotated array (hard-coded)")
	case 38:
		fmt.Println("int -> count-and-say after [int] interations, starting at 1")
	case 172:
		fmt.Println("int -> trailing zeroes of its factorial")
	case 174:
		fmt.Println("hard-coded -> int of the knight's mimimal initial health to succeed")
	case 322:
		fmt.Println("int -> minimum amount of coins (hard-coded: 2,3,7) to match input value, -1 if not possible")
	default:
		fmt.Println("Chosen problem number not in solution set")
	}
}

func processInput(n int, s string) {
	switch n {
	case 3:
		fmt.Println(lengthOfLongestSubstring(s))
	case 5:
		fmt.Println(longestPalindrome(s))
	case 6:
		tmp := strings.Split(s, " ")
		fmt.Println(convert(tmp[1], Atoi(tmp[0])))
	case 7:
		fmt.Println(reverse(Atoi(s)))
	case 8:
		fmt.Println(myAtoi(s))
	case 9:
		fmt.Println(isPalindrome(Atoi(s)))
	case 10:
		tmp := strings.Split(s, " ")
		fmt.Println(isMatch(tmp[0], tmp[1]))
	case 12:
		fmt.Println(intToRoman(Atoi(s)))
	case 13:
		fmt.Println(romanToInt(s))
	case 20:
		fmt.Println(isValid(s))
	case 22:
		for _, x1 := range generateParenthesis(Atoi(s)) {
			fmt.Println(x1)
		}
	case 32:
		fmt.Println(longestValidParentheses(s))
	case 33:
		fmt.Println(search([]int{9, 10, 11, 12, 13, 15, 0, 1, 2, 3, 4, 5, 6, 7, 8}, Atoi(s)))
	case 38:
		fmt.Println(countAndSay(Atoi(s)))
	case 172:
		fmt.Println(trailingZeroes(Atoi(s)))
	case 174:
		fmt.Println(calculateMinimumHP([][]int{{-2, -3, 3, 31}, {4, -5,-10, 1}, {57, 10, 30,-5}, {23, 5, -77, 1}}))
		// fmt.Println(calculateMinimumHP([][]int{{3, 0, -3}, {-3,-2, -2}, {3, 1,-3}}))
	case 322:
		fmt.Println(coinChange([]int{2,3,7}, Atoi(s)))
	default:
		fmt.Println(s)
	}
	fmt.Println()
}

// leetcode problem 3
func lengthOfLongestSubstring(s string) int {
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

// leetcode problem 5
func longestPalindrome(s string) string {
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

// leetcode problem 6
func convert(s string, numRows int) string {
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

// leetcode problem 7
func reverse(x int) int {
	ans := 0
	for x != 0 {
		if ans < math.MinInt32/10 || ans > math.MaxInt32/10 {
			return 0
		}
		ans = 10*ans + x%10
		x = x / 10
	}
	return ans
}

// leetcode problem 8
func myAtoi(s string) int {
	i, n := 0, len(s)
	num := 0

	if i == n {
		return 0
	}

	for i < n && s[i] == ' ' {
		i++
	}

	sign := 1
	if s[i] == '-' {
		sign = -1
		i++
	} else if s[i] == '+' {
		i++
	}

	for i < n && s[i] >= '0' && s[i] <= '9' {
		num = num*10 + int(s[i]-'0')
		i++
		if num > math.MaxInt32 {
			break
		}
	}

	if num > math.MaxInt32 {
		if sign == 1 {
			return math.MaxInt32
		}
		return math.MinInt32
	}
	return sign * num

}

// leetcode problem 9
func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	if x < 10 {
		return true
	}
	if reverse(x) == x {
		return true
	}
	return false
}

// leetcode problem 10
// FIXME: work in progress
func isMatch(s string, p string) bool {
	lastc := ' '
	for i, c := range p {
		if c == '*' {
			lastv := ' '
			for j, v := range s {
				if lastc == '.' || v == lastc || v == lastv {
					tmpStr := strings.Clone(s)
					fmt.Println(tmpStr[j+1:], string(p[i+1:]))
					if len(p) == i+1 || isMatch(tmpStr[j+1:], string(p[i+1:])) {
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

// leetcode problem 12
func intToRoman(num int) string {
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

// leetcode problem 13
func romanToInt(s string) int {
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

// leetcode problem 20
func isValid(s string) bool {
	stack := []rune{}
	hash := map[rune]rune{')': '(', '}': '{', ']': '['}

	for _, char := range s {
		if match, found := hash[char]; found {
			if len(stack) > 0 && stack[len(stack)-1] == match {
				stack = stack[:len(stack)-1]
			} else {
				return false
			}
		} else {
			stack = append(stack, char)
		}
	}
	return len(stack) == 0
}

// leetcode problem 22
func generateParenthesis(n int) []string {
	return dfs(n, 1, 0, "(")
}

func dfs(n, open, close int, temp string) (ans []string) {
	if len(temp) == 2*n-1 {
		ans = append(ans, temp+")")
		return ans
	}
	if open < n {
		ans = append(ans, dfs(n, open+1, close, temp+"(")...)
	}
	if close < open {
		ans = append(ans, dfs(n, open, close+1, temp+")")...)
	}
	return ans
}

// leetcode problem 32
func longestValidParentheses(s string) int {
	stack := []int{-1}
	ans := 0

	for i, c := range s {
		if c == '(' {
			stack = append(stack, i)
		} else {
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				stack = append(stack, i)
			} else {
				ans = max(ans, i-stack[len(stack)-1])
			}
		}
	}
	return ans
}

// leetcode problem 33
func search(nums []int, target int) int {
	l := 0
	n := len(nums) - 1
	for l <= n {
		mid := (n + l) / 2
		if nums[mid] == target {
			return mid
		}

		if nums[l] <= nums[mid] {
			if nums[l] <= target && target <= nums[mid] {
				n = mid - 1
			} else {
				l = mid + 1
			}
		} else {
			if nums[mid] < target && target <= nums[n] {
				l = mid + 1
			} else {
				n = mid - 1
			}
		}
	}
	return -1
}

// leetcode problem 38
func countAndSay(n int) string {
	return RLE(n, "1")
}

func RLE(n int, in string) string {
	if n <= 1 {
		return "1"
	}
	nStr := RLE(n-1, in)
	count := []int{}
	chars := []rune{}
	out := ""
	for i, v := range nStr {
		if i == 0 || v != chars[len(chars)-1] {
			count = append(count, 1)
			chars = append(chars, v)
		} else {
			count[len(count)-1]++
		}
	}
	for i := range len(count) {
		out = out + fmt.Sprintf("%d", count[i]) + string(chars[i])
	}
	return out
}

// leetcode problem 172
func trailingZeroes(n int) int {
	zeros := 0

	// Since trailing zeroes only arise from factors of 10 (2*5), only factors of 5 will cause trailing zeroes
	// Due to 5 being less common, this will be the bottleneck and thus only factors of 5 will contribute.
	// This method avoids integer overflow by not having to calculate the full factorial.

	for n > 0 {
		n /= 5
		zeros += n
	}

	return zeros
}

// leetcode problem 174
func calculateMinimumHP(dungeon [][]int) int {
	m := len(dungeon) 
	n := len(dungeon[0])


	tab := make([][]int, m + 1)

	for i := m; i >= 0; i-- {
		tab[i] = make([]int, n + 1)
		for j := n; j >= 0; j-- {
			if i==m || j==n {
				tab[i][j] = 1
			} else {
				var min int
				if i == m-1 || (j!=n-1&&tab[i][j+1]<tab[i+1][j]) {
					min = tab[i][j+1]
				} else {
					min = tab[i+1][j]
				}
				step := dungeon[i][j]
				diff := min - step

				tab[i][j] = max(diff, 1)
			}
		}
	}
	drawDungeon(dungeon)
	fmt.Println("")
	return tab[0][0]
}

func drawDungeon(dungeon [][]int) {
	for i := range len(dungeon) {
		fmt.Print("+")
		for range len(dungeon[0]) {
			fmt.Print("-----+")
		}
		fmt.Print("\n")
		for k := range(3) {
			fmt.Print("|")
			for j := range len(dungeon[0]) {
				if k == 1 {
					for range(3-len(strconv.Itoa(dungeon[i][j]))) {
						fmt.Print(" ")
					}
					fmt.Print(dungeon[i][j])
					fmt.Print("  ")
				} else {fmt.Print("     ")}
				fmt.Print("|")
			}
		fmt.Print("\n")
		}
	}
	fmt.Print("+")
	for range len(dungeon[0]) {
		fmt.Print("-----+")
	}
}

// leetcode problem 322
func coinChange(coins []int, amount int) int {
	if len(coins) == 0 || amount < 0 {
		return -1
	}
	if amount == 0 {
		return 0
	}
	tab := []int{0}
	for range amount {
		tab = slices.Insert(tab,1,amount+1)
	}
	for i := range amount {
		for _, v := range coins {
			if i+1-v >= 0 {
				tab[i+1] = min(tab[i+1], 1+tab[i+1-v])
			}
		}
	}
	if tab[amount] > amount {
		return -1
	} else {
		return tab[amount]
	}
}
