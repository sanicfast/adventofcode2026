package main

import (
	"adventofcode2026/util"
	"fmt"
	"time"
)

type letter struct {
	char  byte
	index int
}

func parseInput() [][]letter {
	rgbList := util.ReadInput()
	//probably should test that no line is >8 chars but i verified that it's so in the input
	barcodes := make([][]letter, len(rgbList))
	for i, rgb := range rgbList {
		barcodes[i] = make([]letter, 0)
		for j, char := range rgb {
			if string(char) != "?" {
				barcodes[i] = append(barcodes[i], letter{char: byte(char), index: j})
			}
		}
	}
	return barcodes
}
func printData(barcodes [][]letter) {
	for _, l := range barcodes {
		for _, j := range l {
			fmt.Println(string(j.char), j.index)
		}
		fmt.Println("  ")
	}
}
func decypherAllBarcodes(barcodes [][]letter) int {
	sum := 0
	for _, barcode := range barcodes {
		score := decypher(barcode)
		fmt.Println(score)
		sum += score
	}
	return sum
}
func decypher(barcode []letter) int {
	// fmt.Println(barcode)
	if len(barcode) <= 1 {
		return 1
	}
	for length := 2; length < len(barcode); length++ {
		barcodeTest := make([]byte, 8) // max length in the input is 8 :^)
		successes := 0
		for _, letter := range barcode {
			if barcodeTest[letter.index%length] == 0 {
				barcodeTest[letter.index%length] = letter.char
			} else if barcodeTest[letter.index%length] != letter.char {
				break //contradiction found, try next biggest length.
			}
			successes += 1
		}
		if successes == length {
			return length
		}
	}
	return len(barcode)
}

func main() {
	startTime := time.Now()
	barcodes := parseInput()
	printData(barcodes)
	part1 := decypherAllBarcodes(barcodes)
	fmt.Println("Day 04, Part 1:", part1)
	// part2 := countRotatedSquares(treesList, treesMap, dim) + part1
	// fmt.Println("Day 03, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}

// looks like this could be made faster with pair enumeration...
