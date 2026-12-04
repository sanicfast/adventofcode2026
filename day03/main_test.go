package main

import (
	"flag"
	"os"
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

// TestSolve pins the known-correct answers so refactors can't break us.
func TestSolve(t *testing.T) {
	treesList, treesMap, dim := parseInput()
	if got := countSquaresNoRotation(treesList, treesMap, dim); got != 345 {
		t.Errorf("part1 = %d, want 345", got)
	}
	if got := countRotatedSquares(treesList, treesMap, dim) + countSquaresNoRotation(treesList, treesMap, dim); got != 1525 {
		t.Errorf("part2 = %d, want 1525", got)
	}
}

// sink keeps the compiler from optimizing the benchmarks away.
var sink int

func BenchmarkParseInput(b *testing.B) {
	for b.Loop() {
		treesList, _, _ := parseInput()
		sink = len(treesList)
	}
}

func BenchmarkCountSquaresNoRotation(b *testing.B) {
	treesList, treesMap, dim := parseInput()
	for b.Loop() {
		sink = countSquaresNoRotation(treesList, treesMap, dim)
	}
}

func BenchmarkCountRotatedSquares(b *testing.B) {
	treesList, treesMap, dim := parseInput()
	for b.Loop() {
		sink = countRotatedSquares(treesList, treesMap, dim)
	}
}

func BenchmarkAll(b *testing.B) {
	for b.Loop() {
		treesList, treesMap, dim := parseInput()
		sink = countSquaresNoRotation(treesList, treesMap, dim) + countRotatedSquares(treesList, treesMap, dim)
	}
}
