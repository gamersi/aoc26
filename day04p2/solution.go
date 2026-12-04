package day04p2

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
	var giantLine string

	for _, line := range lines {
		giantLine += line
	}

	return calcMinCost(giantLine)
}
