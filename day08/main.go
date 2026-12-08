package main

import (
	"adventofcode2026/util"
	"fmt"
	"slices"
	"strconv"
	"time"
)

func parseInput() (string, int, int) {
	return parseLines(util.ReadInput())
}
func parseLines(lines []string) (string, int, int) {
	seed := lines[0][6:]
	start, e := strconv.Atoi(lines[1][16:])
	util.Check(e)
	length, e := strconv.Atoi(lines[2][17:])
	util.Check(e)
	return seed, start, length
}
func solve1(seed string, start int, length int) string {
	extendedSeed := extendPW(seed, start+length)

	out := extendedSeed[start-1 : start+length-1]
	return string(out)
}
func extendPW(seed string, minLen int) []byte {
	extendedSeed := make([]byte, 0, minLen*2)
	for _, b := range seed {
		extendedSeed = append(extendedSeed, byte(b))
	}
	for n := 0; minLen > len(extendedSeed); n++ {
		charsCopy := extendedSeed[n : n+n+1]
		for _, c := range slices.Backward(charsCopy) {
			extendedSeed = append(extendedSeed, c)
		}
		// fmt.Println(string(extendedSeed), string(charsCopy))
	}
	return extendedSeed
}
func solve2(seed string, start, length int) string {
	nTest := 0
	lenTest := len(seed)
	for lenTest < (start + length) { // get the number of iterations before we calculate our desired result.
		nTest += 1
		lenTest += nTest
	}
	// fmt.Println(nTest, lenTest, nTest-1, lenTest-nTest)
	extendedSeed := extendPW(seed, 2*nTest)
	charsCopy := extendedSeed[nTest-1 : nTest+nTest]
	slices.Reverse(charsCopy)
	skipToInd := lenTest - nTest

	// fmt.Println(string(charsCopy[start-skipToInd : start-skipToInd+length]))

	return string(charsCopy[start-skipToInd : start-skipToInd+length])

}
func main() {
	startTime := time.Now()
	seed, start, length := parseInput()
	part1 := solve1(seed, start, length)
	fmt.Println("Day 08, Part 1:", part1)
	// fmt.Println("test", solve2(seed, start+1, length), "ceacbede")
	part2 := solve2(seed, start+100_000_000_000_000, length)
	fmt.Println("Day 08, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}
