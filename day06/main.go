package main

import (
	"adventofcode2026/util"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Coord struct {
	r int
	c int
}
type ID int
type Node struct {
	id    ID
	edges []ID
}

func parseInput() []Node {
	return parseLines(util.ReadInput())
}
func parseLines(lines []string) []Node {
	edgesIncomplete := make([]Node, len(lines))
	maxID := 0
	for i, l := range lines {
		data := strings.Split(l, "-")
		lightID, e := strconv.Atoi(data[0])
		util.Check(e)
		maxID = max(maxID, lightID)
		connections := strings.Split(data[1], ",")
		connList := make([]ID, 0, len(connections))
		for _, c := range connections {
			conn, e := strconv.Atoi(c)
			util.Check(e)
			connList = append(connList, ID(conn))
			maxID = max(maxID, conn)
		}
		edgesIncomplete[i] = Node{id: ID(lightID), edges: connList}
	}
	edgesComplete := make([]Node, maxID)
	for _, l := range edgesIncomplete {
		edgesComplete[l.id-1] = l

	}
	for i := range edgesComplete { // make sure they're all initialized
		edgesComplete[i].id = ID(i + 1)
	}

	for _, l := range edgesIncomplete { //looping over all edges in input data
		for _, id := range l.edges { //looping over connection ids in each edge
			edgesComplete[id-1].edges = append(edgesComplete[id-1].edges, l.id) // complete edge graph
		}
	}
	return edgesComplete
}
func buildSquare(edges []Node) (ID, [][]ID) {
	cornerPieces := make(map[ID]struct{}, 0) // could speed this up a bit by replacing these maps with slices
	edgePieces := make(map[ID]struct{}, 0)   // these are 0(1), but the overhead is so high and the num obs so low it's dragging us down
	centerPieces := make(map[ID]struct{}, 0)
	numNodes := 0
	for _, node := range edges {
		edgeCount := len(node.edges)
		if edgeCount > 0 {
			numNodes++
		}
		switch edgeCount {
		case 4:
			centerPieces[node.id] = struct{}{}
		case 3:
			edgePieces[node.id] = struct{}{}
		case 2:
			cornerPieces[node.id] = struct{}{}
		}
	}
	sideLen := int(math.Sqrt(float64(numNodes)))
	if sideLen%2 == 0 {
		panic("this matrix has even sidelengths and no middle coord!")
	}
	// centerCoord := Coord{sideLen/2 + 1, sideLen/2 + 1}
	grid := make([][]ID, sideLen)
	for i := range grid {
		grid[i] = make([]ID, sideLen)
	}
	var bigCornerID ID
	for k := range cornerPieces { // get a corner to start with! we get the same one every time for consistency!
		bigCornerID = max(bigCornerID, k)
	}
	delete(cornerPieces, bigCornerID) // remove used up pieces from the set as we go.
	grid[0][0] = bigCornerID

	for i := range sideLen - 2 { //top edge
		currentID := grid[0][i]
		// fmt.Println(currentID)
		currentOptions := edges[currentID-1].edges
		for _, opt := range currentOptions {
			if _, exists := edgePieces[opt]; exists {
				delete(edgePieces, opt)
				grid[0][i+1] = opt
				break
			}
		}
	}
	semiPenultimate := grid[0][sideLen-2]
	currentOptions := edges[semiPenultimate-1].edges
	for _, opt := range currentOptions { //top right corner
		if _, exists := cornerPieces[opt]; exists {
			delete(cornerPieces, opt)
			grid[0][sideLen-1] = opt
			break
		}
	}
	for i := range sideLen - 2 { //left edge
		currentID := grid[i][0]
		// fmt.Println(currentID)
		currentOptions := edges[currentID-1].edges
		for _, opt := range currentOptions {
			// fmt.Println(opt)
			if _, exists := edgePieces[opt]; exists {
				delete(edgePieces, opt)
				grid[i+1][0] = opt
				break
			}
		}
	}
	semiPenultimate = grid[sideLen-2][0]
	currentOptions = edges[semiPenultimate-1].edges
	for _, opt := range currentOptions { //bottom left corner
		if _, exists := cornerPieces[opt]; exists {
			delete(cornerPieces, opt)
			grid[sideLen-1][0] = opt
			break
		}
	}
	if len(cornerPieces) > 1 {
		panic("too many corners remaining! abort!")
	}
	for corner := range cornerPieces { // bottom right corner
		grid[sideLen-1][sideLen-1] = corner
	}
	for i := range sideLen - 2 { //right edge
		currentID := grid[i][sideLen-1]
		// fmt.Println(currentID)
		currentOptions := edges[currentID-1].edges
		for _, opt := range currentOptions {
			// fmt.Println(opt)
			if _, exists := edgePieces[opt]; exists {
				delete(edgePieces, opt)
				grid[i+1][sideLen-1] = opt
				break
			}
		}
	}
	for i := range sideLen - 2 { //bottom edge
		currentID := grid[sideLen-1][i]
		// fmt.Println(currentID)
		currentOptions := edges[currentID-1].edges
		for _, opt := range currentOptions {
			if _, exists := edgePieces[opt]; exists {
				delete(edgePieces, opt)
				grid[sideLen-1][i+1] = opt
				break
			}
		}
	}
	for r := 1; r < sideLen-1; r++ {
		for c := 1; c < sideLen-1; c++ {
			leftID := grid[r][c-1]
			upID := grid[r-1][c]
			leftOptions := edges[leftID-1].edges
			upOptions := edges[upID-1].edges
			opt := ID(-1)
			for _, l := range leftOptions {
				for _, u := range upOptions {
					_, exists := centerPieces[l]
					if l == u && exists {
						delete(centerPieces, l)
						opt = l
					}
				}
			}
			if opt == -1 {
				fmt.Println(leftID, upID, leftOptions, upOptions, opt)
				panic("no matching piece found!!!")
			}
			grid[r][c] = opt
		}
	}
	return grid[sideLen/2][sideLen/2], grid
}
func find2026(grid [][]ID) (bool, Coord) {
	oneWant, twoWant, threeWant := Coord{0, 0}, Coord{0, 0}, Coord{0, 0}
	if len(grid) == 41 {
		oneWant, twoWant, threeWant = Coord{47, 30}, Coord{29, 59}, Coord{56, 35}
	} else {
		oneWant, twoWant, threeWant = Coord{11, 20}, Coord{10, 22}, Coord{12, 20}
	}
	one, two, three, offset, c2026 := Coord{0, 0}, Coord{0, 0}, Coord{0, 0}, Coord{0, 0}, Coord{0, 0}
	found := 0
outerLoop:
	for r := range grid {
		for c := range grid {
			if found == 4 {
				break outerLoop
			}
			switch grid[r][c] {
			case 1:
				one = Coord{r, c}
				offset = Coord{oneWant.r - r, oneWant.c - c}
				found++
			case 2:
				two = Coord{r, c}
				found++
			case 3:
				three = Coord{r, c}
				found++
			case 2026:
				c2026 = Coord{r, c}
				found++
			}
		}
	}
	if found < 4 {
		fmt.Println(one, three, threeWant)
		panic("I couldn't find them all!!!")
	}
	twoTest := Coord{two.r + offset.r, two.c + offset.c}
	if twoTest == twoWant {
		return true, Coord{c2026.r + offset.r, c2026.c + offset.c}
	}

	return false, Coord{0, 0}
}
func rotate(grid [][]ID) {
	rows := len(grid)
	for i := range grid { // transpose across diagonal
		for j := i + 1; j < rows; j++ {
			grid[i][j], grid[j][i] = grid[j][i], grid[i][j]
		}
	}
	for i := range grid {
		slices.Reverse(grid[i])
	}
}
func mirror(grid [][]ID) {
	slices.Reverse(grid)
}
func tryRotationsMirrors(grid [][]ID) Coord {
	couldntFind := Coord{-1, -1}
	for range 4 {
		test, loc := find2026(grid)
		if test {
			return loc
		}
		rotate(grid)
	}
	mirror(grid)
	for range 4 {
		test, loc := find2026(grid)
		if test {
			return loc
		}
		rotate(grid)
	}
	return couldntFind
}
func main() {
	startTime := time.Now()
	edges := parseInput()

	part1, grid := buildSquare(edges)
	fmt.Println("Day 06, Part 1:", part1)
	part2 := tryRotationsMirrors(grid)
	fmt.Println("Day 06, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}
