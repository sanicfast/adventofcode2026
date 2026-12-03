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
	program := parseInput()
	if got := traverse(program); got != 3415 {
		t.Errorf("part1 = %d, want 3415", got)
	}
	if got := traverse(rearrange(program)); got != 5467 {
		t.Errorf("part2 = %d, want 5467", got)
	}
}

// sink keeps the compiler from optimizing the benchmarks away.
var sink int

func BenchmarkParseInput(b *testing.B) {
	for b.Loop() {
		sink = len(parseInput())
	}
}

func BenchmarkTraverse(b *testing.B) {
	program := parseInput()
	for b.Loop() {
		sink = traverse(program)
	}
}

func BenchmarkRearrange(b *testing.B) {
	program := parseInput() // untouched this time — rearrange clones internally
	for b.Loop() {
		sink = len(rearrange(program))
	}
}

func BenchmarkAll(b *testing.B) {
	for b.Loop() {
		program := parseInput()
		sink = traverse(program) + traverse(rearrange(program))
	}
}
