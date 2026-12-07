package main

import (
	"adventofcode2026/util"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Button struct {
	cmd  string
	arg1 int
	arg2 int
}

func parseInput() []Button {
	rawData := util.ReadInput()
	buttons := make([]Button, 0)
	for cmd := range strings.SplitSeq(rawData[0], " ") {
		stripped := cmd[1 : len(cmd)-1]
		// fmt.Println(stripped)
		var button Button
		switch {
		case stripped == "bksp":
			button = Button{cmd: "bksp"}
		case stripped == "oct":
			button = Button{cmd: "oct"}
		case len(stripped) == 1: //append
			num, e := strconv.Atoi(stripped)
			util.Check(e)
			button = Button{cmd: "append", arg1: num}
		case stripped[0] == byte('*'):
			num, e := strconv.Atoi(stripped[1:])
			util.Check(e)
			button = Button{cmd: "mult", arg1: num}
		case stripped[0] == byte('/'):
			num, e := strconv.Atoi(stripped[1:])
			util.Check(e)
			button = Button{cmd: "div", arg1: num}
		default:
			a := strings.Split(stripped, "->")
			num1, e1 := strconv.Atoi(a[0])
			num2, e2 := strconv.Atoi(a[1])
			util.Check(e1)
			util.Check(e2)
			button = Button{cmd: "replace", arg1: num1, arg2: num2}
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
		out += remainder * power(10, i)
		i++
	}
	return out
}
func power(base, exponent int) int {
	out := 1
	for range exponent {
		out *= base
	}
	return out
}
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
		out += remainder * power(10, i)
		i++
	}
	return out

}
func press(button Button, input int) int {
	out := -1
	switch button.cmd {
	case "oct":
		out = octal(input)
	case "bksp":
		out = backspace(input)
	case "append":
		out = appendDigit(input, button.arg1)
	case "mult":
		out = input * button.arg1
	case "div":
		out = input / button.arg1
	case "replace":
		out = replace(input, button.arg1, button.arg2)
	}
	return out
}

func press3(buttons []Button) int {
	visited := make(map[int]struct{}, 0)
	visited[0] = struct{}{}
	recentlyVisited := make(map[int]struct{}, 0)
	recentlyVisited[0] = struct{}{}
	for range 3 {
		newNums := make(map[int]struct{}, 0)
		for _, button := range buttons {
			for n := range recentlyVisited {
				result := press(button, n)
				visited[result] = struct{}{}
				newNums[result] = struct{}{}
			}
		}
		recentlyVisited = newNums
	}
	fmt.Println(visited)
	out := 0
	for n := range visited {
		out += n
	}
	return out
}
func main() {
	startTime := time.Now()
	buttons := parseInput()
	fmt.Println(buttons)
	fmt.Println(power(10, 2))
	fmt.Println(power(10, 3))
	fmt.Println(power(10, 4))

	fmt.Println(octal(123))
	fmt.Println(octal(173))
	fmt.Println(octal(9))

	fmt.Println(backspace(12345))
	fmt.Println(appendDigit(12345, 6))
	fmt.Println(replace(123456, 5, 6))
	fmt.Println(replace(0, 0, 6))
	part1 := press3(buttons)
	fmt.Println("Day 05, Part 1:", part1)
	// part2 := decypher2(megaBarcode)
	// fmt.Println("Day 04, Part 2:", part2)
	fmt.Println(time.Since(startTime))
}

// looks like this could be made faster with pair enumeration...
