package main

import (
	"bufio"
	"exercises"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// longest input line that is accepted, in bytes
const maxLineLength = 16 * 1024 * 1024

// largest amount accepted for coin change (322), since its table grows with the amount
const maxCoinAmount = 10_000_000

// main starts the interface.
func main() {
	repl()
}

// Atoi converts s to an integer. If s is not a valid integer, it prints the error and returns false.
func Atoi(s string) (int, bool) {
	x, err := strconv.Atoi(s)
	if err != nil {
		fmt.Println(err)
		return 0, false
	}
	return x, true
}

// prompt prints the visual prompt with the number of the active problem,
// or (_)> when no problem is selected (0).
func prompt(problem int) {
	if problem == 0 {
		fmt.Print("(_)> ")
	} else {
		fmt.Printf("(%d)> ", problem)
	}
}

// repl runs the interactive terminal for testing solutions, until the user quits or the input ends.
func repl() {
	reader := bufio.NewScanner(os.Stdin)
	reader.Buffer(nil, maxLineLength)

	problem := 0
	prompt(problem)
	for reader.Scan() {
		text := reader.Text()
		if text == "" {
			prompt(problem)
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
				prompt(problem)
				continue
			}
		}
		if problem == 0 {
			if text == "h" || text == "help" || text == "?" {
				listProblems()
				prompt(problem)
				continue
			}

			if num, ok := Atoi(text); ok && IO(num) {
				problem = num
			}
		} else {
			processInput(reader, problem, text)
		}
		prompt(problem)
	}
	if err := reader.Err(); err != nil {
		fmt.Println()
		fmt.Fprintln(os.Stderr, "could not read input:", err)
		os.Exit(1)
	}
}

// listProblems prints the number and title of every available problem.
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

// IO prints the expected input and the output of problem n. It returns false if the problem does not exist.
func IO(n int) bool {
	switch n {
	case 3:
		fmt.Println("string -> length of longest substring")
	case 5:
		fmt.Println("string -> longest palindromic substring")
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
		fmt.Println("int (white) string -> count-and-say after [int] iterations, starting at [string] (optional, 1 by default)")
	case 172:
		fmt.Println("int -> trailing zeroes of its factorial")
	case 174:
		fmt.Println("int of a knight's mimimal initial health to conquer a dungeon. ")
		fmt.Println("press 1 for a pre-generated dungeon, press 2 for a randomized one or press 3 to enter one")
	case 322:
		fmt.Println("int -> minimum amount of coins (hard-coded: 2,3,7) to match input value, -1 if not possible")
	default:
		fmt.Println("Chosen problem number not in solution set")
		return false
	}
	return true
}

// parseDungeon converts s to a dungeon, where rows are separated by commas and rooms by spaces.
// If s is not a valid dungeon, it prints the problem and returns false.
func parseDungeon(s string) ([][]int, bool) {
	dungeon := [][]int{}
	for i, line := range strings.Split(s, ",") {
		row := []int{}
		for _, room := range strings.Fields(line) {
			x, ok := Atoi(room)
			if !ok {
				return nil, false
			}
			row = append(row, x)
		}
		if len(row) == 0 {
			fmt.Printf("row %d of the dungeon is empty.\n", i+1)
			return nil, false
		}
		if i > 0 && len(row) != len(dungeon[0]) {
			fmt.Printf("row %d has %d rooms, but the first row has %d.\n", i+1, len(row), len(dungeon[0]))
			return nil, false
		}
		dungeon = append(dungeon, row)
	}
	return dungeon, true
}

// processInput runs the solution of problem n on the input s and prints the result.
// The reader is used by problems that ask for more input.
func processInput(reader *bufio.Scanner, n int, s string) {
	switch n {
	case 3:
		fmt.Println(exercises.LengthOfLongestSubstring(s))
	case 5:
		fmt.Println(exercises.LongestPalindrome(s))
	case 6:
		// the text itself may contain spaces, so only the last one separates it from the number
		i := strings.LastIndex(s, " ")
		if i < 1 {
			fmt.Println("expected input: string (white) int")
			break
		}
		if x, ok := Atoi(s[i+1:]); ok {
			fmt.Println(exercises.Convert(s[:i], x))
		}
	case 7:
		if x, ok := Atoi(s); ok {
			fmt.Println(exercises.Reverse(x))
		}
	case 8:
		fmt.Println(exercises.MyAtoi(s))
	case 9:
		if x, ok := Atoi(s); ok {
			fmt.Println(exercises.IsPalindrome(x))
		}
	case 10:
		tmp := strings.Split(s, " ")
		if len(tmp) != 2 {
			fmt.Println("expected input: string (white) string")
			break
		}
		fmt.Println(exercises.IsMatch(tmp[0], tmp[1]))
	case 12:
		if x, ok := Atoi(s); ok {
			fmt.Println(exercises.IntToRoman(x))
		}
	case 13:
		fmt.Println(exercises.RomanToInt(s))
	case 20:
		fmt.Println(exercises.IsValid(s))
	case 22:
		if x, ok := Atoi(s); ok {
			for _, x1 := range exercises.GenerateParenthesis(x) {
				fmt.Println(x1)
			}
		}
	case 32:
		fmt.Println(exercises.LongestValidParentheses(s))
	case 33:
		if x, ok := Atoi(s); ok {
			fmt.Println(exercises.Search([]int{9, 10, 11, 12, 13, 15, 0, 1, 2, 3, 4, 5, 6, 7, 8}, x))
		}
	case 38:
		args := strings.Fields(s)
		if len(args) != 1 && len(args) != 2 {
			fmt.Println("expected input: int (white) string, where the string is optional")
			break
		}
		x, ok := Atoi(args[0])
		if !ok {
			break
		}
		if len(args) == 2 {
			fmt.Println(exercises.RLE(x, args[1]))
		} else {
			fmt.Println(exercises.CountAndSay(x))
		}
	case 172:
		if x, ok := Atoi(s); ok {
			fmt.Println(exercises.TrailingZeroes(x))
		}
	case 174:
		switch s {
			case "1":
				fmt.Println(exercises.CalculateMinimumHP([][]int{{-2, -3, 3, 31}, {4, -5, -10, 1}, {57, 10, 30, -5}, {23, 5, -77, 1}}))
			case "2":
				fmt.Println("Please enter the desired size of the dungeon as 2 separate integers.")
			fmt.Print("(n n)>")
				if !reader.Scan() {
					return
				}
				size := strings.Fields(reader.Text())
				if len(size) != 2 {
					fmt.Println("expected input: int (white) int")
					break
				}
				m, ok1 := Atoi(size[0])
				n, ok2 := Atoi(size[1])
				if !ok1 || !ok2 {
					break
				}
				if m < 1 || n < 1 {
					fmt.Println("the dungeon needs at least 1 row and 1 column.")
					break
				}
				fmt.Println(exercises.RandomizedDungeon(m, n))
			case "3":
				fmt.Println("Please enter the rooms of the dungeon as integers, with a comma between the rows.")
				fmt.Println("For example: -2 -3 3, -5 -10 1, 10 30 -5")
				fmt.Print("(n n, n n)>")
				if !reader.Scan() {
					return
				}
				if dungeon, ok := parseDungeon(reader.Text()); ok {
					fmt.Println(exercises.CalculateMinimumHP(dungeon))
				}
			}
	case 322:
		if x, ok := Atoi(s); ok {
			if x > maxCoinAmount {
				fmt.Printf("the amount can be at most %d.\n", maxCoinAmount)
				break
			}
			fmt.Println(exercises.CoinChange([]int{2, 3, 7}, x))
		}
	default:
		fmt.Println(s)
	}
	fmt.Println()
}
