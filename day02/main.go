package main

import (
	"adventofcode2026/util"
	"cmp"
	"fmt"
	"slices"
	"time"
)

func parseInput() []int {
	programOriginal := util.ReadInput()
	numericProgram := make([]int, len(programOriginal[0]))
	for i, runeLetter := range programOriginal[0] {
		var num int
		switch runeLetter {
		case 'r':
			num = 0
		case 'o':
			num = 1
		case 'y':
			num = 2
		case 'g':
			num = 3
		case 'b':
			num = 4
		case 'v':
			num = 5
		}
		numericProgram[i] = num
	}
	return numericProgram
}

func traverse(program []int) int {
	// we have translated from roygbv to 012345. start on red (0). calculate dist to next color etc.
	index := 0
	for _, dest := range program {
		update := -1
		currentColor := index % 6
		if currentColor == dest {
			update = 6
		} else if dest > currentColor {
			update = dest - currentColor
		} else {
			update = 6 + dest - currentColor
		}
		index += update // apparently (d-c+5)%6+1  would work here simpler but i like readable
		// fmt.Println(dest, currentColor, update, index)
	}
	return index
}

func rearrange(program []int) []int {
	// we need to rearrange the letters of the program to maximize distance.
	// i think this basically means sorting it so it goes 054321
	reordered := slices.Clone(program)
	slices.SortFunc(reordered, func(a, b int) int {
		return cmp.Compare((b+5)%6, (a+5)%6) // descending around the ring, starting at red
	})
	return reordered
}

func main() {
	startTime := time.Now()
	program := parseInput()
	part1 := traverse(program)
	fmt.Println("Day 02, Part1:", part1)
	newProgram := rearrange(program)
	part2 := traverse(newProgram)
	fmt.Println("Day 02, Part2:", part2)
	fmt.Println(time.Since(startTime))
}
