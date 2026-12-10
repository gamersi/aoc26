package day09p1

import (
	"io"

	"aoc/utils"
)

const (
	Up = 1 << iota
	Down
	Left
	Right
)

type Shape struct {
	Char byte
	Mask int
	Time int
}

var shapes = []Shape{
	{'|', Up | Down, 2},
	{'-', Left | Right, 3},
	{'F', Down | Right, 5},
	{'7', Down | Left, 7},
	{'L', Up | Right, 11},
	{'J', Up | Left, 13},
}

func getMask(ch byte) int {
	for _, s := range shapes {
		if s.Char == ch {
			return s.Mask
		}
	}
	return 0
}

func getBaseTime(ch byte) int {
	for _, s := range shapes {
		if s.Char == ch {
			return s.Time
		}
	}
	return 0
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)
	if len(lines) == 0 {
		return 0
	}

	rows := len(lines)
	cols := len(lines[0])
	grid := make([][]byte, rows)
	for i := range lines {
		grid[i] = []byte(lines[i])
	}

	for {
		changed := false

		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if grid[r][c] != '.' {
					continue
				}

				required := 0
				forbidden := 0

				checkNeighbor := func(nr, nc, dir, oppDir int) {
					if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] == '#' {
						forbidden |= dir
						return
					}
					nCh := grid[nr][nc]
					if nCh == '.' {
						return
					}
					if getMask(nCh)&oppDir != 0 {
						required |= dir
					} else {
						forbidden |= dir
					}
				}

				checkNeighbor(r-1, c, Up, Down)
				checkNeighbor(r+1, c, Down, Up)
				checkNeighbor(r, c-1, Left, Right)
				checkNeighbor(r, c+1, Right, Left)

				validCount := 0
				var matchedChar byte
				for _, s := range shapes {
					if (s.Mask&required) == required && (s.Mask&forbidden) == 0 {
						validCount++
						matchedChar = s.Char
					}
				}

				if validCount == 1 {
					grid[r][c] = matchedChar
					changed = true
				}
			}
		}

		if !changed {
			break
		}
	}

	totalTime := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			base := getBaseTime(grid[r][c])
			if base > 0 {
				posFactor := 1 + r + (1000 * c)
				totalTime += base * posFactor
			}
		}
	}

	return totalTime
}
