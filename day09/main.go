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

var byteDot, byteF, byte7, bytePipe, byteJ, byteL, byteHyphen = byte('.'), byte('F'), byte('7'), byte('|'), byte('J'), byte('L'), byte('-')
var upPossCheckList = []byte{byteDot, byteF, byte7, bytePipe}
var downPossCheckList = []byte{byteDot, byteJ, byteL, bytePipe}
var rightPossCheckList = []byte{byteDot, byte7, byteJ, byteHyphen}
var leftPossCheckList = []byte{byteDot, byteF, byteL, byteHyphen}
var upCheckList = []byte{byteF, byte7, bytePipe}
var downCheckList = []byte{byteJ, byteL, bytePipe}
var rightCheckList = []byte{byte7, byteJ, byteHyphen}
var leftCheckList = []byte{byteF, byteL, byteHyphen}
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
	if board.getVal(c) != byteDot {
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
func timer(b Board) int {
	sum := 0
	for r := range b.dim.r {
		for c := range b.dim.c {
			here := Coord{r, c}
			char := b.getVal(here)
			baseFactor := 0
			switch char {
			case bytePipe:
				baseFactor = 2
			case byteHyphen:
				baseFactor = 3
			case byteF:
				baseFactor = 5
			case byte7:
				baseFactor = 7
			case byteL:
				baseFactor = 11
			case byteJ:
				baseFactor = 13
			}
			tileTime := baseFactor * (1 + r + 1000*c)
			sum += tileTime
		}
	}
	return sum
}
func candidateShapes(board Board, c Coord, avoidLoop bool) []byte {
	if board.getVal(c) != byteDot {
		return []byte{board.getVal(c)}
	}
	uP, dP, lP, rP, uF, dF, lF, rF, _, _ := isPossibleCoord(c, board)
	var openIdx, forcedIdx []int
	for di, p := range [4]bool{uP, dP, lP, rP} {
		if p {
			openIdx = append(openIdx, di)
		}
	}
	for di, f := range [4]bool{uF, dF, lF, rF} {
		if f {
			forcedIdx = append(forcedIdx, di)
		}
	}
	var cands []byte
	switch {
	case len(forcedIdx) == 2:
		cands = append(cands, shapeFromDirs(forcedIdx[0], forcedIdx[1]))
	case len(forcedIdx) == 1:
		for _, o := range openIdx {
			if o != forcedIdx[0] {
				cands = append(cands, shapeFromDirs(forcedIdx[0], o))
			}
		}
	default:
		for x := range openIdx {
			for y := x + 1; y < len(openIdx); y++ {
				cands = append(cands, shapeFromDirs(openIdx[x], openIdx[y]))
			}
		}
	}
	if avoidLoop {
		kept := make([]byte, 0, len(cands))
		for _, s := range cands {
			if !forcesImmediateLoop(board, c, s) {
				kept = append(kept, s)
			}
		}
		cands = kept
	}
	return cands
}

var dirs = []Coord{upDir, downDir, leftDir, rightDir}

func dirsOfShape(s byte) (int, int) {
	switch s {
	case bytePipe:
		return 0, 1
	case byteHyphen:
		return 2, 3
	case byteL:
		return 0, 3
	case byteJ:
		return 0, 2
	case byte7:
		return 1, 2
	case byteF:
		return 1, 3
	}
	panic("not a trace shape")
}
func opensDir(t byte, di int) bool {
	switch t {
	case bytePipe:
		return di == 0 || di == 1
	case byteHyphen:
		return di == 2 || di == 3
	case byteL:
		return di == 0 || di == 3
	case byteJ:
		return di == 0 || di == 2
	case byte7:
		return di == 1 || di == 2
	case byteF:
		return di == 1 || di == 3
	}
	return false
}
func shapeFromDirs(i, j int) byte {
	if i > j {
		i, j = j, i
	}
	switch {
	case i == 0 && j == 1:
		return bytePipe // up+down
	case i == 2 && j == 3:
		return byteHyphen // left+right
	case i == 0 && j == 3:
		return byteL // up+right
	case i == 0 && j == 2:
		return byteJ // up+left
	case i == 1 && j == 2:
		return byte7 // down+left
	case i == 1 && j == 3:
		return byteF // down+right
	}
	panic("not a direction pair")
}
func forcesImmediateLoop(board Board, c Coord, shape byte) bool {
	i, j := dirsOfShape(shape)
	var dmg, trace []Coord
	traceArr := 0
	for _, di := range [2]int{i, j} {
		n := Coord{c.r + dirs[di].r, c.c + dirs[di].c}
		if board.getVal(n) == byteDot {
			dmg = append(dmg, n)
		} else {
			trace = append(trace, n)
			traceArr = di
		}
	}
	if len(trace) != 1 || len(dmg) != 1 {
		return false
	}
	cur, arr := trace[0], traceArr
	for board.getVal(cur) != byteDot {
		next, nextArr, ok := nextTraceStep(board, cur, arr)
		if !ok {
			break
		}
		cur, arr = next, nextArr
	}
	return cur == dmg[0]
}
func nextTraceStep(board Board, cur Coord, arr int) (Coord, int, bool) {
	t := board.getVal(cur)
	for di, d := range dirs {
		if di != arr^1 && opensDir(t, di) {
			return Coord{cur.r + d.r, cur.c + d.c}, di, true
		}
	}
	return Coord{}, 0, false
}
func deduceBoard(board Board, avoidLoop bool) Board {
	for {
		next := slices.Clone(board.grid) // Jacobi: every pass reads the previous grid
		changed := false
		for r := range board.dim.r {
			for c := range board.dim.c {
				here := Coord{r, c}
				cands := candidateShapes(board, here, avoidLoop)
				if len(cands) == 1 && board.getVal(here) != cands[0] {
					next[here.c+board.dim.c*here.r] = cands[0]
					changed = true
				}
			}
		}
		board.grid = next
		if !changed {
			return board
		}
	}
}

func main() {
	startTime := time.Now()
	board := parseInput()
	part1 := timer(deduceBoard(board, false))
	part2 := timer(deduceBoard(board, true))
	fmt.Println("Day 09, Part 1:", part1)
	fmt.Println("Day 09, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}

//list of all . Coords
//for each try each option naively possible (6) then run fill to see what that implies.
//if it implies a cycle that doesn't encompass the whole board, that
