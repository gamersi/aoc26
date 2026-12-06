package day06p1

import (
	"io"
	"math"
	"slices"
	"strings"

	"aoc/utils"
)

type Coord struct {
	R, C int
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

func Solve(r io.Reader) any {
	grid, _ := buildGrid(r)
	mid := (len(grid) - 1) / 2
	return grid[mid][mid]
}
