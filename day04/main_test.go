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

// TestSolve pins the known-correct answers so refactors can't break us.
func TestSolve(t *testing.T) {
	barcodes, mega := parseInput()
	if got := decypherAllBarcodes(barcodes); got != 8101 {
		t.Errorf("part1 = %d, want 8101", got)
	}
	if got := decypher(mega); got != 1628 {
		t.Errorf("part2 = %d, want 1628", got)
	}
}

// TestLines reproduces every barcode from the worked example in the puzzle
// statement. Line 2 is the one that matters: the search lower bound is the
// count of distinct known colors, so a single-color barcode has to reach
// length 1 rather than starting the probe at 2.
func TestLines(t *testing.T) {
	lines := map[string]int{
		"rgbrgbrgbr": 3,
		"?rv":        2,
		"o??v???y":   5,
		"??bg?v??":   4,
		"??b?????":   1,
		"???":        1,
		"r???r???":   1,
		"???????r":   1,
		"r?g":        3, // 2 distinct colors, but 2 collapses them: index 0 and 2 share a slot
		"":           1, // no constraints at all, so any single instruction prints it
	}
	for line, want := range lines {
		if got := decypher(parseInputBarcode(line)); got != want {
			t.Errorf("decypher(%q) = %d, want %d", line, got, want)
		}
	}
}

// TestExample is part 2's golden case: the 14 example lines joined into one
// barcode, which must score 16.
func TestExample(t *testing.T) {
	doc := "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r"
	mega := parseInputBarcode(strings.Join(strings.Split(doc, "\n"), ""))
	if got := decypher(mega); got != 16 {
		t.Errorf("example barcode = %d, want 16", got)
	}
}

// sink keeps the compiler from optimizing the benchmarks away.
var sink int

func BenchmarkParseInput(b *testing.B) {
	for b.Loop() {
		barcodes, _ := parseInput()
		sink = len(barcodes)
	}
}

func BenchmarkDecypherAllBarcodes(b *testing.B) {
	barcodes, _ := parseInput()
	for b.Loop() {
		sink = decypherAllBarcodes(barcodes)
	}
}

func BenchmarkDecypherMega(b *testing.B) {
	_, mega := parseInput()
	for b.Loop() {
		sink = decypher(mega)
	}
}

func BenchmarkAll(b *testing.B) {
	for b.Loop() {
		barcodes, mega := parseInput()
		sink = decypherAllBarcodes(barcodes) + decypher(mega)
	}
}
