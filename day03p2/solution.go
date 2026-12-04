package day03p2

import (
	"io"

	"aoc/utils"
)

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)
	totalSquares := 0

	trees := make([]utils.Point, 0)
	treeSet := make(map[utils.Point]bool)

	for i, line := range lines {
		for j, ch := range line {
			if ch == '#' {
				p := utils.Point{X: i, Y: j}
				trees = append(trees, p)
				treeSet[p] = true
			}
		}
	}

	for i, a := range trees {
		for j, b := range trees {
			if i == j {
				continue
			}

			dx := b.X - a.X
			dy := b.Y - a.Y

			if dx > 0 && dy >= 0 {
				c := utils.Point{X: a.X - dy, Y: a.Y + dx}
				d := utils.Point{X: b.X - dy, Y: b.Y + dx}

				if treeSet[c] && treeSet[d] {
					totalSquares++
				}
			}
		}
	}

	return totalSquares
}
