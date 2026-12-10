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

var upPossCheckList = []byte{byte('.'), byte('F'), byte('7'), byte('|')}
var downPossCheckList = []byte{byte('.'), byte('J'), byte('L'), byte('|')}
var rightPossCheckList = []byte{byte('.'), byte('7'), byte('J'), byte('-')}
var leftPossCheckList = []byte{byte('.'), byte('F'), byte('L'), byte('-')}
var upCheckList = []byte{byte('F'), byte('7'), byte('|')}
var downCheckList = []byte{byte('J'), byte('L'), byte('|')}
var rightCheckList = []byte{byte('7'), byte('J'), byte('-')}
var leftCheckList = []byte{byte('F'), byte('L'), byte('-')}
var upDir = Coord{-1, 0}
var downDir = Coord{1, 0}
var leftDir = Coord{0, -1}
var rightDir = Coord{0, 1}

func checkDir(c Coord, direction Coord, board Board, pCheckList []byte, fCheckList []byte) (bool, bool) {
	this := Coord{c.r + direction.r, c.c + direction.c}
	possible, forcible := false, false
	if board.isInbounds(this) {
		val := board.getVal(this)
		if slices.Contains(pCheckList, val) {
			possible = true
		}
		if slices.Contains(fCheckList, val) {
			forcible = true
		}
	}
	return possible, forcible
}
func countTrue(bools ...bool) int {
	count := 0
	for _, b := range bools {
		if b {
			count++
		}
	}
	return count
}
func isPossibleCoord(c Coord, board Board) (bool, bool, bool, bool, bool, bool, bool, bool, int, int) {
	if !board.isInbounds(c) {
		return false, false, false, false, false, false, false, false, -1, -1
	}
	if board.getVal(c) != byte('.') {
		return false, false, false, false, false, false, false, false, -1, -1
	}
	uP, dP, lP, rP := false, false, false, false
	uF, dF, lF, rF := false, false, false, false
	uP, uF = checkDir(c, upDir, board, upPossCheckList, upCheckList)
	dP, dF = checkDir(c, downDir, board, downPossCheckList, downCheckList)
	lP, lF = checkDir(c, leftDir, board, leftPossCheckList, leftCheckList)
	rP, rF = checkDir(c, rightDir, board, rightPossCheckList, rightCheckList)
	possCount := countTrue(uP, dP, lP, rP)
	forceCount := countTrue(uF, dF, lF, rF)
	return uP, dP, lP, rP, uF, dF, lF, rF, possCount, forceCount
}
func makeChangeIfCalledFor(here Coord, board Board, u, d, l, r bool, count int) bool {
	changeMade := false
	if count == 2 {
		if u && d {
			board.setVal(here, byte('|'))
		} else if l && r {
			board.setVal(here, byte('-'))
		} else if u && r {
			board.setVal(here, byte('L'))
		} else if u && l {
			board.setVal(here, byte('J'))
		} else if d && l {
			board.setVal(here, byte('7'))
		} else if d && r {
			board.setVal(here, byte('F'))
		}
		changeMade = true
	}
	return changeMade
}
func reconstruct(board Board) int {
	fillIns := make([]Coord, 0)
	for r := range board.dim.r {
		for c := range board.dim.c {
			here := Coord{r, c}
			fillIns = append(fillIns, here)
		}
	}
	for i := 0; i < len(fillIns); i++ {
		here := fillIns[i]
		uP, dP, lP, rP, uF, dF, lF, rF, possCount, forceCount := isPossibleCoord(here, board)
		if possCount == -1 {
			continue
		}
		possed := makeChangeIfCalledFor(here, board, uP, dP, lP, rP, possCount)
		forced := makeChangeIfCalledFor(here, board, uF, dF, lF, rF, forceCount)
		if possed || forced {
			upward := Coord{here.r - 1, here.c}
			downward := Coord{here.r + 1, here.c}
			leftward := Coord{here.r, here.c - 1}
			rightward := Coord{here.r, here.c + 1}
			fillIns = append(fillIns, upward)
			fillIns = append(fillIns, downward)
			fillIns = append(fillIns, leftward)
			fillIns = append(fillIns, rightward)
		}
	}
	// fmt.Println()
	// printBoard(board)
	printTime := timer(board)
	return printTime
}
func timer(b Board) int {
	sum := 0
	for r := range b.dim.r {
		for c := range b.dim.c {
			here := Coord{r, c}
			char := b.getVal(here)
			baseFactor := 0
			switch char {
			case byte('|'):
				baseFactor = 2
			case byte('-'):
				baseFactor = 3
			case byte('F'):
				baseFactor = 5
			case byte('7'):
				baseFactor = 7
			case byte('L'):
				baseFactor = 11
			case byte('J'):
				baseFactor = 13
			}
			tileTime := baseFactor * (1 + r + 1000*c)
			sum += tileTime
		}
	}
	return sum
}
func printBoard(board Board) {
	for r := range board.dim.r {
		fmt.Println(string(board.grid[r*board.dim.c : r*board.dim.c+board.dim.c]))
	}
}

//	func printNeighbors(n []int, board Board) {
//		for r := range board.dim.r {
//			fmt.Println(n[r*board.dim.c : r*board.dim.c+board.dim.c])
//		}
//	}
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

// seems like our problem is that we need to make forcing go through the same flow so that its neighbors get added too.
