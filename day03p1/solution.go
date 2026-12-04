package day03p1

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

	for i, tree := range trees {
		for j := i; j < len(trees); j++ {
			distX := trees[j].X - tree.X
			distY := trees[j].Y - tree.Y
			if distX == distY && distY != 0 {
				topRight := utils.Point{X: tree.X, Y: tree.Y + distY}
				bottomLeft := utils.Point{X: tree.X + distX, Y: tree.Y}
				if treeSet[topRight] && treeSet[bottomLeft] {
					totalSquares++
				}
			}
		}
	}

	return totalSquares
}
