package day02p2

import (
	"io"
	"strings"

	"aoc/utils"
)

func Solve(r io.Reader) any {
	line := utils.ReadLines(r)[0]
	sequence := "roygbv"
	n := len(sequence)
	currentPos := 0
	totalDist := 0

	var counts [6]int
	for i := 0; i < len(line); i++ {
		idx := strings.IndexByte(sequence, line[i])
		if idx != -1 {
			counts[idx]++
		}
	}

	for step := 0; step < len(line); step++ {
		for dist := n; dist >= 1; dist-- {
			targetPos := (currentPos + dist) % n
			if counts[targetPos] > 0 {
				counts[targetPos]--
				totalDist += dist
				currentPos = targetPos
				break
			}
		}
	}

	return totalDist
}
