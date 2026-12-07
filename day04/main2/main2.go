// Command main2 is an alternative take on the day-04 barcode puzzle, kept in
// its own package so it can have a func main without colliding with day04's.
//
//	go run ./day04/main2
//
// The approach in one paragraph: keep the barcode as the raw string (no
// side-table of known-letter indices), and test candidate instruction
// lengths p in increasing order from a lower bound. Length p works exactly
// when every residue class mod p — positions i, i+p, i+2p, … — agrees on a
// single known color. That condition is checked by walking each class once
// with a strided loop (j += p, so no division, no scratch buffer, no
// allocation inside the probe) and keeping the first color seen per class.
// The first p that survives is the answer; if none does, the barcode is its
// own shortest program.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// minInstructions returns the fewest printer instructions that reproduce s
// ('?' = color we may choose). uniq must be the count of distinct known
// colors in s; it is a sound lower bound because p instruction slots can
// produce at most p distinct colors, so no p < uniq can ever work.
func minInstructions(s string, uniq int) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	if uniq <= 1 {
		return 1 // zero or one known color: any single instruction matches
	}
	for p := uniq; p < n; p++ {
		ok := true
		for i := 0; i < p && ok; i++ {
			var want byte
			for j := i; j < n; j += p {
				c := s[j]
				if c == '?' {
					continue // unknown cells can always be printed as want
				}
				if want == 0 {
					want = c
				} else if want != c {
					ok = false // class holds two colors: p instructions can't do it
					break
				}
			}
		}
		if ok {
			return p
		}
	}
	return n
}

// distinctColors counts the non-'?' characters that appear in s.
func distinctColors(s string) int {
	var seen [256]bool
	n := 0
	for i := 0; i < len(s); i++ {
		if c := s[i]; c != '?' && !seen[c] {
			seen[c] = true
			n++
		}
	}
	return n
}

// solveLine scores one barcode line.
func solveLine(line string) int {
	return minInstructions(line, distinctColors(line))
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func main() {
	// 1. Self-check against the statement's worked examples BEFORE trusting
	//    the real input. Every known answer is pinned here; a mismatch exits
	//    loudly rather than printing a wrong total.
	exLines := []string{"rgbrgbrgbr", "?rv", "o??v???y", "??bg?v??", "??b?????", "???"}
	exWant := []int{3, 2, 5, 4, 1, 1}
	for i, line := range exLines {
		if got := solveLine(line); got != exWant[i] {
			fail("example line %q: got %d, want %d", line, got, exWant[i])
		}
	}
	megaExample := "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r"
	megaJoined := strings.ReplaceAll(megaExample, "\n", "")
	if got := solveLine(megaJoined); got != 16 {
		fail("example mega barcode: got %d, want 16", got)
	}
	fmt.Println("examples: ok")

	// 2. Real input.
	f, err := os.Open("input.txt")
	if err != nil {
		fail("open input.txt: %v", err)
	}
	defer f.Close()

	start := time.Now()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		fail("read input.txt: %v", err)
	}

	total := 0
	for _, line := range lines {
		total += solveLine(line)
	}
	part1 := total

	mega := strings.Join(lines, "")
	part2 := solveLine(mega)
	elapsed := time.Since(start)

	fmt.Printf("part1: %d\n", part1)
	fmt.Printf("part2: %d (mega barcode is %d chars)\n", part2, len(mega))
	fmt.Printf("elapsed: %v\n", elapsed)
}
