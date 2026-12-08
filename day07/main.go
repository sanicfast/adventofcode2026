package main

import (
	"adventofcode2026/util"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Coord struct {
	r int
	c int
}
type Node struct {
	id           string
	edges        []string
	knownCoord   Coord
	offsetVector Coord
}

func parseInput() []Node {
	return parseLines(util.ReadInput())
}
func parseLines(lines []string) []Node {
	nodes := make([]Node, len(lines))
	for i, l := range lines {
		lSplit := strings.Split(l, " ")
		//direct assignment len = 4
		//from assignment len =5
		//between assignment len = 6
		switch len(lSplit) {
		case 4:

			locStr := lSplit[3]
			loc := parseStrCoord(locStr)
			newNode := Node{id: lSplit[0], knownCoord: loc}
			nodes[i] = newNode
		case 5:
			id := lSplit[0]
			edgeID := lSplit[4]
			locStr := lSplit[2]
			loc := parseStrCoord(locStr)
			newNode := Node{id: id, offsetVector: loc, edges: []string{edgeID}}
			nodes[i] = newNode
		case 6:
			id := lSplit[0]
			edgeID1 := lSplit[3]
			edgeID2 := lSplit[5]
			newNode := Node{id: id, edges: []string{edgeID1, edgeID2}}
			nodes[i] = newNode
		default:
			fmt.Println(lSplit)
			panic("malformed input!")
		}
	}
	return nodes
}
func parseStrCoord(s string) Coord {
	split := strings.Split(s, ",")
	num1, e1 := strconv.Atoi(split[0])
	num2, e2 := strconv.Atoi(split[1])
	util.Check(e1)
	util.Check(e2)
	return Coord{num1, num2}
}
func solve1(nodeList []Node) Coord {
	for _, n := range nodeList {
		if n.id == "SHOVEL" {
			return recurse(n, nodeList)
		}
	}
	return Coord{-1, -1}
}
func solve2(nodeList []Node) Coord {
	for _, n := range nodeList {
		if n.id == "X" {
			return recurse(n, nodeList)
		}
	}
	return Coord{-1, -1}
}
func recurse(node Node, nodeList []Node) Coord {
	if len(node.edges) == 0 { //base case, we know the coord from input
		return node.knownCoord
	} else if len(node.edges) == 1 {
		relative := findNodes(node.edges, nodeList)
		position := recurse(relative[0], nodeList)
		out := Coord{position.r + node.offsetVector.r, position.c + node.offsetVector.c}
		return out
	} else {
		relative := findNodes(node.edges, nodeList)
		position1 := recurse(relative[0], nodeList)
		position2 := recurse(relative[1], nodeList)
		out := between(position1, position2)
		return out
	}
}
func between(p1, p2 Coord) Coord {
	diffR := p2.r - p1.r
	diffC := p2.c - p1.c
	if diffR%2 == 1 || diffC%2 == 1 {
		fmt.Println(p1, p2, diffR, diffC)
		panic("can't find exact middle of these!")
	}
	out := Coord{p1.r + diffR/2, p1.c + diffC/2}
	return out
}
func findNodes(find []string, nodeList []Node) []Node {
	numFinding := len(find)
	out := []Node{}
	for _, n := range nodeList {
		if numFinding == 0 {
			break
		}
		for _, f := range find {
			if n.id == f {
				out = append(out, n)
				numFinding--
			}
		}
	}
	if len(out) != len(find) {
		fmt.Println(find, out)
		panic("edge not found!")
	}
	return out
}
func main() {
	startTime := time.Now()
	nodeList := parseInput()
	// fmt.Println(nodeList)
	fmt.Println(10185, 13797, between(Coord{9960, 13817}, Coord{10410, 13777}))
	part1 := solve1(nodeList)

	fmt.Println("Day 07, Part 1:", part1)
	part2 := solve2(nodeList)
	fmt.Println("Day 07, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}
