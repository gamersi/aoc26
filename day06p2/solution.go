package day06p2

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"

	"aoc/utils"
)

type Coord struct {
	R, C int
}

type Point struct {
	X, Y int
}

func buildGrid(r io.Reader) ([][]int, map[int]Coord) {
	adj := make(map[int][]int)

	for _, line := range utils.ReadLines(r) {
		idStr, rest, ok := strings.Cut(strings.TrimSpace(line), "-")
		if !ok {
			continue
		}
		id := utils.Atoi(idStr)
		for _, neighborStr := range strings.Split(rest, ",") {
			neighbor := utils.Atoi(neighborStr)
			if !slices.Contains(adj[id], neighbor) {
				adj[id] = append(adj[id], neighbor)
				adj[neighbor] = append(adj[neighbor], id)
			}
		}
	}

	gridSize := int(math.Sqrt(float64(len(adj))))
	grid := make([][]int, gridSize)
	for i := range grid {
		grid[i] = make([]int, gridSize)
	}

	pos := make(map[int]Coord, len(adj))
	place := func(row, col, id int) {
		grid[row][col] = id
		pos[id] = Coord{R: row, C: col}
	}

	for id, neighbors := range adj {
		if len(neighbors) == 2 {
			place(0, 0, id)
			break
		}
	}

	for c := 1; c < gridSize; c++ {
		for _, n := range adj[grid[0][c-1]] {
			if _, visited := pos[n]; !visited && len(adj[n]) <= 3 {
				place(0, c, n)
				break
			}
		}
	}

	for row := 1; row < gridSize; row++ {
		for col := 0; col < gridSize; col++ {
			for _, n := range adj[grid[row-1][col]] {
				if _, visited := pos[n]; !visited {
					place(row, col, n)
					break
				}
			}
		}
	}

	return grid, pos
}

func solveWithAnchors(r io.Reader, p1, p2, p3 Point, targetID int) string {
	_, pos := buildGrid(r)

	c1, c2, c3 := pos[1], pos[2], pos[3]
	ct := pos[targetID]

	dr2, dc2 := c2.R-c1.R, c2.C-c1.C
	dr3, dc3 := c3.R-c1.R, c3.C-c1.C

	dx2, dy2 := p2.X-p1.X, p2.Y-p1.Y
	dx3, dy3 := p3.X-p1.X, p3.Y-p1.Y

	det := dr2*dc3 - dr3*dc2
	a := (dx2*dc3 - dx3*dc2) / det
	b := (dr2*dx3 - dr3*dx2) / det
	d := (dy2*dc3 - dy3*dc2) / det
	e := (dr2*dy3 - dr3*dy2) / det

	drT, dcT := ct.R-c1.R, ct.C-c1.C
	resX := p1.X + a*drT + b*dcT
	resY := p1.Y + d*drT + e*dcT

	return fmt.Sprintf("%d,%d", resX, resY)
}

func Solve(r io.Reader) any {
	return solveWithAnchors(
		r,
		Point{X: 47, Y: 30}, // Light 1
		Point{X: 29, Y: 59}, // Light 2
		Point{X: 56, Y: 35}, // Light 3
		2026,
	)
}
