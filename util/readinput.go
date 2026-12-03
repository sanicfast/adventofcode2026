package util

import (
	"os"
	"strings"
)

func ReadInput() []string {
	filename := "input.txt"
	if len(os.Args) > 1 {
		filename = os.Args[1]
	}
	rawData, err := os.ReadFile(filename)
	Check(err)
	inputString := string(rawData)
	lines := strings.Split(inputString, "\n")
	return lines[:len(lines)-1]
}
