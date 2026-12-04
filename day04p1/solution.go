package day04p1

import (
	"io"

	"aoc/utils"
)

func calcMinCost(line string) int {
NextLength:
	for lengthCand := 1; lengthCand < len(line); lengthCand++ {
		for offset := 0; offset < lengthCand; offset++ {
			var expected byte
			for i := offset; i < len(line); i += lengthCand {
				ch := line[i]
				if ch == '?' {
					continue
				}
				if expected == 0 {
					expected = ch
				} else if expected != ch {
					continue NextLength
				}
			}
		}
		return lengthCand
	}
	return len(line)
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)
	reqInstructions := 0

	for _, line := range lines {
		reqInstructions += calcMinCost(line)
	}

	return reqInstructions
}
