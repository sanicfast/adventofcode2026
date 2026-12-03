package main

import (
	"adventofcode2026/util"
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type idFreq struct {
	ID    int
	count int
}

func formatInput() []int {
	lines := util.ReadInput()
	data := make([]int, len(lines))
	for i, line := range lines {
		num, e := strconv.Atoi(line)
		util.Check(e)
		data[i] = num
	}
	return data
}
func part1(data []int) int {
	// strategy here is to construct a dict in a pass over the data, then copy that into a slice and sort it,
	// then grab the 3 IDs with the most counts and multiply
	myDict := make(map[int]int)
	for _, num := range data {
		myDict[num] += 1
	}
	ids := make([]idFreq, 0)
	for k, v := range myDict {
		ids = append(ids, idFreq{ID: k, count: v})
	}
	slices.SortFunc(ids, func(a, b idFreq) int {
		return cmp.Compare(b.count, a.count) // sort descending
	})
	answer := 1
	for i := range 3 {
		answer = answer * ids[i].ID
	}
	return answer
}
func main() {
	data := formatInput()
	part1 := part1(data)
	fmt.Println(part1)
}
