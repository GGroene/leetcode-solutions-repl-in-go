package exercises

import (
	"fmt"
	"math/rand"
	"strconv"
)

// CalculateMinimumHP draws the dungeon and returns the minimal initial health the knight needs to get from
// the top left to the bottom right, moving only right or down. It returns -1 if the dungeon is empty.
func CalculateMinimumHP(dungeon [][]int) int {

	if len(dungeon) == 0 || len(dungeon[0]) == 0 {
		fmt.Println("The dungeon does not exist, leaving the hero powerless.")
		return -1
	}

	m := len(dungeon)
	n := len(dungeon[0])
	return dungeonTraversal(dungeon, m, n)
}

// RandomizedDungeon generates and draws a random dungeon of m rows and n columns, which both have to be at least 1,
// and returns the minimal initial health the knight needs. The contents of the dungeon argument are not used.
func RandomizedDungeon(dungeon [][]int, m, n int) int {

	if len(dungeon) > 0 {
		fmt.Println("provide a slice for the dungeon by method of var dungeon [][]int, provide the desired size of the dungeon in the 2nd and 3rd argument. the damage values will be randomized in this mode.")
	}

	dungeon = randomlyGenerateDungeon(m, n)
	return dungeonTraversal(dungeon, m, n)
}

// randomlyGenerateDungeon returns a dungeon of m rows and n columns with random values,
// where negative values are monsters that cost health.
func randomlyGenerateDungeon(m, n int) [][]int {
	tab := make([][]int, m)
	for i := range m {
		tab[i] = make([]int, n)
		for j := range n {
			tab[i][j] = -3*rand.Intn(4)-rand.Intn(15)+rand.Intn(35)
		}
	}
	return tab
}


// dungeonTraversal draws the dungeon of m rows and n columns, and returns the minimal initial health the knight needs.
// It works back from the bottom right, storing the health needed when entering each room.
func dungeonTraversal(dungeon [][]int, m, n int) int {

	tab := make([][]int, m+1)

	for i := m; i >= 0; i-- {
		tab[i] = make([]int, n+1)
		for j := n; j >= 0; j-- {
			if i == m || j == n {
				tab[i][j] = 1
			} else {
				var min int
				if i == m-1 || (j != n-1 && tab[i][j+1] < tab[i+1][j]) {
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

// drawDungeon prints the dungeon as a grid of rooms.
func drawDungeon(dungeon [][]int) {
	for i := range len(dungeon) {
		fmt.Print("+")
		for range len(dungeon[0]) {
			fmt.Print("-----+")
		}
		fmt.Print("\n")
		for k := range 3 {
			fmt.Print("|")
			for j := range len(dungeon[0]) {
				if k == 1 {
					for range 3 - len(strconv.Itoa(dungeon[i][j])) {
						fmt.Print(" ")
					}
					fmt.Print(dungeon[i][j])
					fmt.Print("  ")
				} else {
					fmt.Print("     ")
				}
				fmt.Print("|")
			}
			fmt.Print("\n")
		}
	}
	fmt.Print("+")
	for range len(dungeon[0]) {
		fmt.Print("-----+")
	}
	fmt.Println("")
}
