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
	buttons := parseInput()
	if got := press3(buttons); got != 22743 {
		t.Errorf("part1 = %d, want 22743", got)
	}
	if got := pressInf(buttons); got != 42939414 {
		t.Errorf("part2 = %d, want 42939414", got)
	}
}

// TestExample pins the challenge's worked example: the six example buttons
// must yield 4268 (at most three presses) and 35332647 (any number). This is
// the test that catches semantics bugs the real input might not — e.g. an
// assignment placed inside the button loop instead of at the end of a round.
func TestExample(t *testing.T) {
	buttons := parseButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	if got := press3(buttons); got != 4268 {
		t.Errorf("example part1 = %d, want 4268", got)
	}
	if got := pressInf(buttons); got != 35332647 {
		t.Errorf("example part2 = %d, want 35332647", got)
	}
}

// sink keeps the compiler from optimizing the benchmarks away.
var sink int

func BenchmarkParseInput(b *testing.B) {
	for b.Loop() {
		sink = len(parseInput())
	}
}

func BenchmarkPress3(b *testing.B) {
	buttons := parseInput()
	for b.Loop() {
		sink = press3(buttons)
	}
}

func BenchmarkPressInf(b *testing.B) {
	buttons := parseInput()
	for b.Loop() {
		sink = pressInf(buttons)
	}
}

func BenchmarkAll(b *testing.B) {
	for b.Loop() {
		buttons := parseInput()
		sink = press3(buttons) + pressInf(buttons)
	}
}
