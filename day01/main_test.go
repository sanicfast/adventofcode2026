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
	part1, part2 := doEverything(parseInput())
	if part1 != 36376469 {
		t.Errorf("part1 = %d, want 36376469", part1)
	}
	if part2 != 284762202 {
		t.Errorf("part2 = %d, want 284762202", part2)
	}
}

// sink keeps the compiler from optimizing the benchmarks away.
var sink [2]int

func BenchmarkParseInput(b *testing.B) {
	for b.Loop() {
		sink[0] = len(parseInput())
	}
}

func BenchmarkDoEverything(b *testing.B) {
	data := parseInput()
	for b.Loop() {
		p1, p2 := doEverything(data)
		sink[0], sink[1] = p1, p2
	}
}
