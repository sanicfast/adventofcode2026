package main

import (
	"adventofcode2026/util"
	"fmt"
)

type tree struct {
	r int
	c int
}

func parseInput() ([]tree, [][]int, tree) {
	// get a list of trees in order from left to right top to bottom + the dimensions!
	rawInput := util.ReadInput()
	treesList := make([]tree, 0)
	treesMap := make([][]int, 0)
	dim := tree{len(rawInput) - 1, len(rawInput[0]) - 1}
	for r, row := range rawInput {
		newRow := make([]int, 0)
		for c, symbol := range row {
			if symbol == '#' {
				treesList = append(treesList, tree{r: r, c: c})
				newRow = append(newRow, 1)
			} else {
				newRow = append(newRow, 0)
			}
		}
		treesMap = append(treesMap, newRow)
	}
	return treesList, treesMap, dim
}
func printData(data [][]int) {
	for _, line := range data {
		fmt.Println(line)
	}
}
func countSquaresNoRotation(treesList []tree, treesMap [][]int, dim tree) int {
	squareCount := 0
	for _, topLeftCorner := range treesList {
		// determine max size of squares this corner could create
		var maxSquareSize tree
		maxSquareSize.r = dim.r - topLeftCorner.r
		maxSquareSize.c = dim.c - topLeftCorner.c
		square := min(maxSquareSize.r, maxSquareSize.c)
		for i := 1; i <= square; i++ {
			// fmt.Println(topLeftCorner, i)
			topRightCorner := tree{r: topLeftCorner.r, c: topLeftCorner.c + i}
			bottomLeftCorner := tree{r: topLeftCorner.r + i, c: topLeftCorner.c}
			bottomRightCorner := tree{r: topLeftCorner.r + i, c: topLeftCorner.c + i}
			// fmt.Println(topLeftCorner, topRightCorner, bottomLeftCorner, bottomRightCorner)
			if treesMap[topRightCorner.r][topRightCorner.c] == 1 &&
				treesMap[bottomLeftCorner.r][bottomLeftCorner.c] == 1 &&
				treesMap[bottomRightCorner.r][bottomRightCorner.c] == 1 {
				squareCount += 1
			}

		}
	}
	return squareCount
}

func isInboundsAndExists(t tree, treesMap [][]int, dim tree) bool {
	if t.r > dim.r || t.c > dim.c || t.r < 0 || t.c < 0 {
		return false
	}
	exists := treesMap[t.r][t.c] == 1
	return exists
}
func countRotatedSquares(treesList []tree, treesMap [][]int, dim tree) int {
	squareCount := 0
	for _, topLeftCorner := range treesList {
		// determine max size of squares this corner could create
		var maxSquareSize tree
		maxSquareSize.r = dim.r - topLeftCorner.r
		maxSquareSize.c = dim.c - topLeftCorner.c
		square := max(maxSquareSize.r, maxSquareSize.c) // since we can rotate them we need to consder bigger squares
		for i := 1; i <= square; i++ {
			//try all the rotation vectors with current square size
			for j := 1; j < i; j++ {
				// fmt.Println(i, j, i-j)
				vector := tree{r: j, c: i - j}
				topRightCorner := tree{topLeftCorner.r + vector.r, topLeftCorner.c + vector.c}
				if !isInboundsAndExists(topRightCorner, treesMap, dim) {
					continue
				}
				bottomLeftCorner := tree{topLeftCorner.r + vector.c, topLeftCorner.c - vector.r}
				if !isInboundsAndExists(bottomLeftCorner, treesMap, dim) {
					continue
				}
				bottomRightCorner := tree{topRightCorner.r + vector.c, topRightCorner.c - vector.r}
				if !isInboundsAndExists(bottomRightCorner, treesMap, dim) {
					continue
				}
				squareCount += 1
				// fmt.Println(i, vector, topLeftCorner, topRightCorner, bottomLeftCorner, bottomRightCorner)
			}

		}
	}
	return squareCount
}
func main() {
	treesList, treesMap, dim := parseInput()
	// fmt.Println(treesList, dim)
	// printData(treesMap)
	part1 := countSquaresNoRotation(treesList, treesMap, dim)
	fmt.Println("Day 03, Part 1:", part1)
	part2 := countRotatedSquares(treesList, treesMap, dim) + part1
	fmt.Println("Day 03, Part 2:", part2)
}
