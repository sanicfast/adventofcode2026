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

// TestSolve pins the known-correct answers from the real input. Each part gets
// a fresh parse: deduceBoard is contractually non-mutating of its input grid
// (Jacobi writes to clones), but re-parsing keeps the test honest about that
// contract instead of silently relying on it. The part-2 board also gets the
// structural check — a completed board must be ONE cycle over every
// non-obstacle, which is the property a plausible-looking wrong answer fails.
func TestSolve(t *testing.T) {
	if got := timer(deduceBoard(parseInput(), false)); got != 7959231106 {
		t.Errorf("part1 = %d, want 7959231106", got)
	}
	p2 := deduceBoard(parseInput(), true)
	if got := timer(p2); got != 8791130001 {
		t.Errorf("part2 = %d, want 8791130001", got)
	}
	checkSingleLoop(t, p2)
}

// TestExamples pins the challenge's worked examples plus the hand-made ex4.
// ex4 stays in the suite as a semantics canary, not just a golden: it is the
// 2x3 board whose part-2 value (46069) is impossible to produce from a stalled
// deduction — the in-place engine variant deadlocked on it while every larger
// board, including the real input, passed. Small boards catch what big ones
// can't.
func TestExamples(t *testing.T) {
	cases := []struct {
		name   string
		doc    string
		wantP1 int
		wantP2 int
	}{
		{
			name: "small",
			doc: `...#..
......
F...F.
L..7..
......
...#..`,
			wantP1: 290521,
			wantP2: 662985,
		},
		{
			name:   "already complete",
			doc:    "F-7\n|#|\nL-J",
			wantP1: 50104,
			wantP2: 50104,
		},
		{
			name: "large",
			doc: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			wantP1: 1853455,
			wantP2: 2663193,
		},
		{
			name:   "deadlock canary",
			doc:    "F.7\n...",
			wantP1: 46069,
			wantP2: 46069,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := timer(deduceBoard(parseLines(strings.Split(tc.doc, "\n")), false)); got != tc.wantP1 {
				t.Errorf("part1 = %d, want %d", got, tc.wantP1)
			}
			p2 := deduceBoard(parseLines(strings.Split(tc.doc, "\n")), true)
			if got := timer(p2); got != tc.wantP2 {
				t.Errorf("part2 = %d, want %d", got, tc.wantP2)
			}
			checkSingleLoop(t, p2)
		})
	}
}

// checkSingleLoop asserts the part-2 contract on a deduced board: no damaged
// tiles remain, and the traces form exactly one cycle covering every
// non-obstacle. The walk marks on arrival and breaks on revisit — the
// mark-inside-the-loop shape matters: an earlier scratch version stepped out
// of the loop before marking its landing cell, ended up one short, and cried
// wolf on a perfect board.
func checkSingleLoop(t *testing.T, b Board) {
	t.Helper()
	nonObs, sr, sc := 0, -1, -1
	for r := range b.dim.r {
		for c := range b.dim.c {
			if b.getVal(Coord{r, c}) == '#' {
				continue
			}
			nonObs++
			if sr < 0 {
				sr, sc = r, c
			}
		}
	}
	if sr < 0 {
		t.Fatal("no trace tiles to walk")
	}
	seen := make([]bool, len(b.grid))
	count, r, c := 0, sr, sc
	arr, first := 0, true
	for {
		if seen[r*b.dim.c+c] {
			break // closed the loop back at the start
		}
		v := b.getVal(Coord{r, c})
		if v == byteDot {
			t.Fatalf("damaged tile at (%d,%d): part-2 board incomplete", r, c)
		}
		seen[r*b.dim.c+c] = true
		count++
		moved := false
		for di, d := range dirs {
			if (first || di != arr^1) && opensDir(v, di) {
				r, c, arr, first, moved = r+d.r, c+d.c, di, false, true
				break
			}
		}
		if !moved {
			t.Fatalf("walk dead-ended at (%d,%d)", r, c)
		}
		if r < 0 || c < 0 || r >= b.dim.r || c >= b.dim.c {
			t.Fatalf("walk left the board at (%d,%d)", r, c)
		}
		if count > nonObs {
			t.Fatal("walk visited more tiles than exist — engine bug")
		}
	}
	if count != nonObs {
		t.Fatalf("cycle covers %d of %d non-obstacle tiles: not a single loop", count, nonObs)
	}
}

// sink keeps the compiler from optimizing the benchmarks away.
var sink int

func BenchmarkDeduceP1(b *testing.B) {
	board := parseInput() // deduceBoard doesn't mutate its grid; safe to hoist
	for b.Loop() {
		sink = timer(deduceBoard(board, false))
	}
}

func BenchmarkDeduceP2(b *testing.B) {
	board := parseInput()
	for b.Loop() {
		sink = timer(deduceBoard(board, true))
	}
}

func BenchmarkAll(b *testing.B) {
	for b.Loop() {
		board := parseInput()
		sink = timer(deduceBoard(board, false)) + timer(deduceBoard(board, true))
	}
}
