package main

import (
	"adventofcode2026/util"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Button struct {
	cmd  buttonCmd
	arg1 int
	arg2 int
}

func parseInput() []Button {
	return parseButtons(util.ReadInput()[0])
}

// parseButtons parses one line of bracketed button tokens, e.g.
// "[oct] [bksp] [0->2] [*7] [9] [/2]". Split out from parseInput so tests
// can feed the challenge's example line without touching os.Args.
func parseButtons(raw string) []Button {
	buttons := make([]Button, 0)
	for cmd := range strings.SplitSeq(raw, " ") {
		stripped := cmd[1 : len(cmd)-1]
		// fmt.Println(stripped)
		var button Button
		switch {
		case stripped == "bksp":
			button = Button{cmd: backspaceCmd} // 0 backspace
		case stripped == "oct":
			button = Button{cmd: octalCmd} // 1 octal
		case len(stripped) == 1:
			num, e := strconv.Atoi(stripped)
			util.Check(e)
			button = Button{cmd: appendCmd, arg1: num} // 2 append
		case stripped[0] == byte('*'):
			num, e := strconv.Atoi(stripped[1:])
			util.Check(e)
			button = Button{cmd: multCmd, arg1: num} // 3 mult
		case stripped[0] == byte('/'):
			num, e := strconv.Atoi(stripped[1:])
			util.Check(e)
			button = Button{cmd: divCmd, arg1: num} // 4 div
		default:
			a := strings.Split(stripped, "->")
			num1, e1 := strconv.Atoi(a[0])
			num2, e2 := strconv.Atoi(a[1])
			util.Check(e1)
			util.Check(e2)
			button = Button{cmd: replaceCmd, arg1: num1, arg2: num2} // 5 replace
		}
		buttons = append(buttons, button)
	}
	return buttons
}
func octal(num int) int {
	if num == 0 {
		return 0
	}
	i := 0
	out := 0
	for num > 0 {
		quotient, remainder := num/8, num%8
		num = quotient
		out += remainder * pow10[i]
		i++
	}
	return out
}

var pow10 = [5]int{1, 10, 100, 1000, 10000}

func backspace(num int) int {
	return num / 10
}
func appendDigit(disp, digit int) int {
	return disp*10 + digit
}
func replace(num, f, r int) int {
	if num == 0 && f == 0 {
		return r
	}
	out := 0
	i := 0
	for num > 0 {
		quotient, remainder := num/10, num%10
		num = quotient
		if remainder == f {
			remainder = r
		}
		out += remainder * pow10[i]
		i++
	}
	return out

}

type buttonCmd int

const (
	backspaceCmd buttonCmd = iota
	octalCmd
	appendCmd
	multCmd
	divCmd
	replaceCmd
)

func press(button Button, input int) int {
	out := -1
	switch button.cmd {
	case backspaceCmd:
		out = backspace(input)
	case octalCmd:
		out = octal(input)
	case appendCmd:
		out = appendDigit(input, button.arg1)
	case multCmd:
		out = input * button.arg1
	case divCmd:
		out = input / button.arg1
	case replaceCmd:
		out = replace(input, button.arg1, button.arg2)
	}
	if out > 9999 {
		return input
	}
	if out == -1 {
		panic(out)
	}
	return out
}

func press3(buttons []Button) int {
	visited := make([]bool, 10000)
	visited[0] = true
	recentlyVisited := make(map[int]struct{}, 0)
	recentlyVisited[0] = struct{}{}
	for range 3 {
		newNums := make(map[int]struct{}, 0)
		for _, button := range buttons {
			for n := range recentlyVisited {
				result := press(button, n)
				visited[result] = true
				newNums[result] = struct{}{}
			}
		}
		recentlyVisited = newNums
	}
	out := 0
	for n := range 10000 {
		if visited[n] {
			out += n
		}
	}
	return out
}
func pressInf(buttons []Button) int {
	visited := make([]bool, 10000)
	queue := make([]int, 0, 10000)
	visited[0] = true
	queue = append(queue, 0)
	for i := 0; i < len(queue); i++ {
		n := queue[i]
		for _, button := range buttons {
			result := press(button, n)
			if !visited[result] {
				visited[result] = true
				queue = append(queue, result)
			}
		}
	}
	out := 0
	for n := range 10000 {
		if visited[n] {
			out += n
		}
	}
	return out
}

func main() {
	startTime := time.Now()
	buttons := parseInput()

	part1 := press3(buttons)
	fmt.Println("Day 05, Part 1:", part1)
	part2 := pressInf(buttons)
	fmt.Println("Day 05, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}
