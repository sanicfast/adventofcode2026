package main

import (
	"adventofcode2026/util"
	"fmt"
	"slices"
	"time"
)

type Board struct {
	grid []byte
	dim  Coord
}
type Coord struct {
	r int
	c int
}

func (b Board) getVal(c Coord) byte {
	return b.grid[c.c+b.dim.c*c.r]
}
func (b Board) setVal(c Coord, v byte) {
	b.grid[c.c+b.dim.c*c.r] = v
}
func (b Board) isInbounds(c Coord) bool {
	if c.r > b.dim.r-1 || c.c > b.dim.c-1 || c.r < 0 || c.c < 0 {
		return false
	}
	return true
}
func parseInput() Board {
	return parseLines(util.ReadInput())
}

func parseLines(lines []string) Board {
	dim := Coord{r: len(lines), c: len(lines[0])}
	grid := make([]byte, 0, dim.r*dim.c)
	for _, l := range lines {
		for _, c := range l {
			grid = append(grid, byte(c))
		}
	}
	return Board{grid: grid, dim: dim}
}

var upCheckList = []byte{byte('.'), byte('F'), byte('7'), byte('|')}
var downCheckList = []byte{byte('.'), byte('J'), byte('L'), byte('|')}
var leftCheckList = []byte{byte('.'), byte('7'), byte('J'), byte('-')}
var rightCheckList = []byte{byte('.'), byte('F'), byte('L'), byte('-')}

func isPossible(c Coord, direction Coord, board Board, checkList []byte) bool {
	this := Coord{c.r + direction.r, c.c + direction.c}
	if board.isInbounds(this) {
		val := board.getVal(this)
		if slices.Contains(checkList, val) {
			return true
		}
	}
	return false
}
func reconstruct(board Board) int {
	possibleNeighbors := make([]int, 0, board.dim.r*board.dim.c)
	fillIns := make([]Coord, 0)
	for r := range board.dim.r {
		for c := range board.dim.c {
			count := 0
			here := Coord{r, c}
			if isPossible(here, Coord{-1, 0}, board, upCheckList) {
				count += 1
			}
			if isPossible(here, Coord{1, 0}, board, downCheckList) {
				count += 1
			}
			if isPossible(here, Coord{0, -1}, board, leftCheckList) {
				count += 1
			}
			if isPossible(here, Coord{0, 1}, board, rightCheckList) {
				count += 1
			}
			if count == 2 {
				fillIns = append(fillIns, here)
			}
			possibleNeighbors = append(possibleNeighbors, count)
		}
	}
	for i := 0; i < len(fillIns); i++ {
		here := fillIns[i]
		fmt.Println(here)
		// we can either see that two different ways are blocked
	}
	printBoard(board)
	printNeighbors(possibleNeighbors, board)
	// fmt.Println(fillIns)
	return 0
}
func printBoard(board Board) {
	for r := range board.dim.r {
		fmt.Println(string(board.grid[r*board.dim.c : r*board.dim.c+board.dim.c]))
	}
}
func printNeighbors(n []int, board Board) {
	for r := range board.dim.r {
		fmt.Println(n[r*board.dim.c : r*board.dim.c+board.dim.c])
	}
}
func main() {
	startTime := time.Now()
	board := parseInput()
	part1 := reconstruct(board)
	fmt.Println("Day 09, Part 1:", part1)
	// fmt.Println("test", solve2(seed, start+1, length), "ceacbede")
	// part2 := solve2(seed, start+100_000_000_000_000, length)
	// fmt.Println("Day 08, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}
