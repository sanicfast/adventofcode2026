package main

import (
	"adventofcode2026/util"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"time"
)

type idFreq struct {
	id    int
	count int
}

func parseInput() []int {
	lines := util.ReadInput()
	data := make([]int, len(lines))
	for i, line := range lines {
		num, e := strconv.Atoi(line)
		util.Check(e)
		data[i] = num
	}
	return data
}
func doEverything(data []int) (int, int) {
	// strategy here is to construct a dict in a pass over the data, then copy that into a slice and sort it,
	// then grab the 3 IDs with the most counts and multiply
	// part 2 just want the least counts. ez.
	countsDict := make(map[int]int)
	for _, num := range data {
		countsDict[num] += 1
	}
	ids := make([]idFreq, 0)
	for k, v := range countsDict {
		ids = append(ids, idFreq{id: k, count: v})
	}
	slices.SortFunc(ids, func(a, b idFreq) int {
		return cmp.Compare(b.count, a.count) // sort descending
	})
	part1 := 1
	part2 := 1
	for i := range 3 {
		part1 = part1 * ids[i].id            // first three elements (biggest)
		part2 = part2 * ids[i+len(ids)-3].id // last three elements (smallest)
	}
	return part1, part2
}
func main() {
	startTime := time.Now()
	data := parseInput()
	part1, part2 := doEverything(data)
	fmt.Println("Day 01, Part 1:", part1)
	fmt.Println("Day 01, Part 2:", part2)
	fmt.Println(time.Since(startTime))

}
