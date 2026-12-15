package exercises

import (
	"math"
	"testing"
)

// tryAllPaths returns the minimal initial health by trying every path from room (i, j) to the bottom right.
// The health and lowest arguments are the current and lowest health so far, relative to the start.
func tryAllPaths(dungeon [][]int, i, j, health, lowest int) int {
	health += dungeon[i][j]
	lowest = min(lowest, health)
	if i == len(dungeon)-1 && j == len(dungeon[0])-1 {
		return 1 - lowest
	}
	best := math.MaxInt
	if i+1 < len(dungeon) {
		best = min(best, tryAllPaths(dungeon, i+1, j, health, lowest))
	}
	if j+1 < len(dungeon[0]) {
		best = min(best, tryAllPaths(dungeon, i, j+1, health, lowest))
	}
	return best
}

// TestCalculateMinimumHP checks CalculateMinimumHP against known dungeons.
func TestCalculateMinimumHP(t *testing.T) {
	tests := []struct {
		dungeon [][]int
		want    int
	}{
		{[][]int{{-2, -3, 3}, {-5, -10, 1}, {10, 30, -5}}, 7},
		{[][]int{{0}}, 1},
		{[][]int{{-20}}, 21},
		{[][]int{{1, -3, 3}}, 3},
		{[][]int{}, -1},
	}
	for _, tt := range tests {
		if got := CalculateMinimumHP(tt.dungeon); got != tt.want {
			t.Errorf("CalculateMinimumHP(%v) = %d, want %d", tt.dungeon, got, tt.want)
		}
	}
}

// TestRandomDungeons checks the size of random dungeons, and compares their answer against trying every path.
func TestRandomDungeons(t *testing.T) {
	for m := 1; m <= 5; m++ {
		for n := 1; n <= 5; n++ {
			for range 10 {
				dungeon := randomlyGenerateDungeon(m, n)
				if len(dungeon) != m || len(dungeon[0]) != n {
					t.Fatalf("generated a %dx%d dungeon, want %dx%d", len(dungeon), len(dungeon[0]), m, n)
				}
				want := tryAllPaths(dungeon, 0, 0, 0, 0)
				if got := dungeonTraversal(dungeon, m, n); got != want {
					t.Errorf("dungeonTraversal(%v) = %d, want %d", dungeon, got, want)
				}
			}
		}
	}
}
