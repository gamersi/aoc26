package day02p1

import (
	"fmt"
	"io"
	"strings"

	"aoc/utils"
)

func Solve(r io.Reader) any {
	line := utils.ReadLines(r)[0]
	sequence := "roygbv"
	currentPos := 0
	totalDist := 0

	for _, ch := range line {
		posCh := strings.Index(sequence, fmt.Sprintf("%c", ch))
		if posCh > currentPos {
			totalDist += posCh - currentPos
		} else if posCh == currentPos {
			totalDist += len(sequence)
		} else {
			totalDist += len(sequence) - currentPos + posCh
		}
		currentPos = posCh
	}

	return totalDist
}
