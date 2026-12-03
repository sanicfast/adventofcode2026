package main

import (
	"adventofcode2026/util"
	"fmt"
)

type tree struct {
	r int
	c int
}

func parseInput() ([]tree, tree) {
	// get a list of trees in order from left to right top to bottom + the dimensions!
	rawInput := util.ReadInput()
	trees := make([]tree, 0)
	dim := tree{len(rawInput) - 1, len(rawInput[0]) - 1}
	for r, row := range rawInput {
		for c, symbol := range row {
			if symbol == '#' {
				trees = append(trees, tree{r: r, c: c})
			}
		}
	}
	return trees, dim
}
func main() {
	trees, dim := parseInput()
	fmt.Println(trees, dim)
}
