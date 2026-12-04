package main

import (
	"adventofcode2026/util"
	"fmt"
	"slices"
	"time"
)

type letter struct {
	char  byte
	index int
}
type barcode struct {
	letters []letter
	len     int
	unique  int
}

func parseInput() []barcode {
	rgbList := util.ReadInput()
	//probably should test that no line is >8 chars but i verified that it's so in the input
	barcodes := make([]barcode, len(rgbList))
	for i, rgb := range rgbList {
		letters := make([]letter, 0)
		unique := 0
		for j, char := range rgb {
			if string(char) != "?" {
				exists := slices.ContainsFunc(letters, func(l letter) bool {
					return l.char == byte(char)
				})
				if !exists {
					unique++
				}

				letters = append(letters, letter{char: byte(char), index: j})
			}
		}
		barcodes[i] = barcode{letters: letters, len: len(rgb), unique: unique}
	}
	return barcodes
}
func printData(barcodes []barcode) {
	for _, l := range barcodes {
		for _, j := range l.letters {
			fmt.Print(string(j.char), ":", j.index, " ")
		}
		fmt.Print(" length:", l.len)
		fmt.Println("  ")
	}
}
func decypherAllBarcodes(barcodes []barcode) int {
	sum := 0
	for _, barcode := range barcodes {
		score := decypher(barcode)
		sum += score
	}
	return sum
}
func decypher(b barcode) int {
	// fmt.Println(b)
	if len(b.letters) <= 1 {
		return 1
	}
	for length := b.unique; length < b.len; length++ {
		bTest := make([]byte, 8) // max length in the input is 8 :^)
		contradiction := 0
		for _, letter := range b.letters {
			if bTest[letter.index%length] == 0 {
				bTest[letter.index%length] = letter.char
				// fmt.Println(bTest, letter, length)
			} else if bTest[letter.index%length] != letter.char {
				contradiction = 1
				// fmt.Println("contradiction", bTest, letter, length)
				break
			}
		}
		if contradiction == 0 {
			return length
		}
	}
	return b.len
}

func main() {
	startTime := time.Now()
	barcodes := parseInput()
	// printData(barcodes)
	part1 := decypherAllBarcodes(barcodes)
	fmt.Println("Day 04, Part 1:", part1)
	// part2 := countRotatedSquares(treesList, treesMap, dim) + part1
	// fmt.Println("Day 03, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}

// looks like this could be made faster with pair enumeration...
