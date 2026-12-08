package main

import (
	"flag"
	"os"
	"strings"
	"testing"
)

// TestMain runs before flag.Parse, so the -test.* flags are still sitting in
// os.Args — which util.ReadInput would happily open as a filename. Parse the
// real flags first, then hand ReadInput only the leftover non-flag args.
func TestMain(m *testing.M) {
	flag.Parse()
	os.Args = append([]string{os.Args[0]}, flag.Args()...)
	os.Exit(m.Run())
}

// exDoc is the puzzle's worked example, with the example's light 7 renamed to
// 2026 so one find2026 code path validates example and real input. The
// challenge guarantees light 7 lands at 12,22 under the stated orientation
// (1 at 11,20 / 2 at 10,22 / 3 at 12,20), so the renamed light must too.
const exDoc = `2026-8
6-9,8
1-4,6
5-2026,6,2
9-2,4
3-1
8-3`

// TestSolve pins the known-correct answers from the real input so refactors
// can't break us. Note the order: tryRotationsMirrors mutates the grid in
// place, so part 1 is read off buildSquare's return value first — same
// sequence as main.
func TestSolve(t *testing.T) {
	edges := parseInput()
	part1, grid := buildSquare(edges)
	if part1 != 854 {
		t.Errorf("part1 = %d, want 854", part1)
	}
	if got := tryRotationsMirrors(grid); got != (Coord{45, 57}) {
		t.Errorf("part2 = %v, want {45 57}", got)
	}
}

// TestExample runs the worked example end to end: middle light 6, and the
// renamed 2026 (the challenge's light 7) at 12,22.
func TestExample(t *testing.T) {
	edges := parseLines(strings.Split(exDoc, "\n"))
	part1, grid := buildSquare(edges)
	if part1 != 6 {
		t.Errorf("example part1 = %d, want 6", part1)
	}
	if got := tryRotationsMirrors(grid); got != (Coord{12, 22}) {
		t.Errorf("example part2 = %v, want {12 22}", got)
	}
}

// sink keeps the compiler from optimizing the benchmarks away.
var sink int

func BenchmarkParseInput(b *testing.B) {
	for b.Loop() {
		sink = len(parseInput())
	}
}

func BenchmarkBuildSquare(b *testing.B) {
	edges := parseInput() // buildSquare doesn't mutate edges, safe to hoist
	for b.Loop() {
		center, _ := buildSquare(edges)
		sink = int(center)
	}
}

func BenchmarkAll(b *testing.B) {
	for b.Loop() {
		edges := parseInput()
		center, grid := buildSquare(edges)
		sink = int(center) + int(tryRotationsMirrors(grid).r)
	}
}
