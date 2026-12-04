package main

import (
	"adventofcode2026/util"
	"fmt"
	"time"
)

type coord struct {
	r int
	c int
}

func parseInput() ([]coord, [][]int, coord) {
	// get a list of trees in order from left to right top to bottom + the dimensions!
	rawInput := util.ReadInput()
	treesList := make([]coord, 0)
	treesMap := make([][]int, 0)
	dim := coord{len(rawInput) - 1, len(rawInput[0]) - 1}
	for r, row := range rawInput {
		newRow := make([]int, 0)
		for c, symbol := range row {
			if symbol == '#' {
				treesList = append(treesList, coord{r: r, c: c})
				newRow = append(newRow, 1)
			} else {
				newRow = append(newRow, 0)
			}
		}
		treesMap = append(treesMap, newRow)
	}
	return treesList, treesMap, dim
}

func countSquaresNoRotation(treesList []coord, treesMap [][]int, dim coord) int {
	squareCount := 0
	for _, topLeftCorner := range treesList {
		// determine max size of squares this corner could create
		var maxSquareSize coord
		maxSquareSize.r = dim.r - topLeftCorner.r
		maxSquareSize.c = dim.c - topLeftCorner.c
		square := min(maxSquareSize.r, maxSquareSize.c)
		for i := 1; i <= square; i++ {
			topRightCorner := coord{r: topLeftCorner.r, c: topLeftCorner.c + i}
			bottomLeftCorner := coord{r: topLeftCorner.r + i, c: topLeftCorner.c}
			bottomRightCorner := coord{r: topLeftCorner.r + i, c: topLeftCorner.c + i}
			if treesMap[topRightCorner.r][topRightCorner.c] == 1 &&
				treesMap[bottomLeftCorner.r][bottomLeftCorner.c] == 1 &&
				treesMap[bottomRightCorner.r][bottomRightCorner.c] == 1 {
				squareCount += 1
			}

		}
	}
	return squareCount
}
func isInbounds(t coord, dim coord) bool {
	if t.r > dim.r || t.c > dim.c || t.r < 0 || t.c < 0 {
		return false
	}
	return true
}
func treeExists(t coord, treesMap [][]int) bool {
	exists := treesMap[t.r][t.c] == 1
	return exists
}
func isInboundsAndExists(t coord, treesMap [][]int, dim coord) bool {
	if t.r > dim.r || t.c > dim.c || t.r < 0 || t.c < 0 {
		return false
	}
	exists := treesMap[t.r][t.c] == 1
	return exists
}
func countRotatedSquares(treesList []coord, treesMap [][]int, dim coord) int {
	squareCount := 0
	for _, topLeftCorner := range treesList {
		// determine max size of squares this corner could create
		var maxSquareSize coord
		maxSquareSize.r = dim.r - topLeftCorner.r
		square := maxSquareSize.r
		for i := 1; i <= square; i++ {
			//try all the rotation vectors with current square size
			for j := 1; j < i; j++ {
				vector := coord{r: j, c: i - j}
				topRightCorner := coord{topLeftCorner.r + vector.r, topLeftCorner.c + vector.c}
				if !isInbounds(topRightCorner, dim) {
					continue
				}
				bottomLeftCorner := coord{topLeftCorner.r + vector.c, topLeftCorner.c - vector.r}
				if !isInbounds(bottomLeftCorner, dim) {
					continue
				}
				bottomRightCorner := coord{topRightCorner.r + vector.c, topRightCorner.c - vector.r}
				if !isInbounds(bottomRightCorner, dim) {
					continue
				}
				if treeExists(topRightCorner, treesMap) &&
					treeExists(bottomLeftCorner, treesMap) &&
					treeExists(bottomRightCorner, treesMap) {
					squareCount++
				}
			}

		}
	}
	return squareCount
}
func main() {
	startTime := time.Now()
	treesList, treesMap, dim := parseInput()
	part1 := countSquaresNoRotation(treesList, treesMap, dim)
	fmt.Println("Day 03, Part 1:", part1)
	part2 := countRotatedSquares(treesList, treesMap, dim) + part1
	fmt.Println("Day 03, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}
