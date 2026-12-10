package day09p2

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

type DSU struct {
	parent []int
	size   []int
}

func newDSU(n int) *DSU {
	p := make([]int, n)
	s := make([]int, n)
	for i := 0; i < n; i++ {
		p[i] = i
		s[i] = 1
	}
	return &DSU{parent: p, size: s}
}

func (d *DSU) find(i int) int {
	for d.parent[i] != i {
		i = d.parent[i]
	}
	return i
}

func (d *DSU) union(a, b int) bool {
	ra, rb := d.find(a), d.find(b)
	if ra == rb {
		return false
	}
	if d.size[ra] < d.size[rb] {
		ra, rb = rb, ra
	}
	d.parent[rb] = ra
	d.size[ra] += d.size[rb]
	return true
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)
	if len(lines) == 0 {
		return 0
	}

	rows := len(lines)
	cols := len(lines[0])
	grid := make([][]byte, rows)
	totalTraceCells := 0

	for i := range lines {
		grid[i] = []byte(lines[i])
		for j := range grid[i] {
			if grid[i][j] != '#' {
				totalTraceCells++
			}
		}
	}

	validShapes := func(r, c int) []Shape {
		required, forbidden := 0, 0
		check := func(nr, nc, dir, opp int) {
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] == '#' {
				forbidden |= dir
				return
			}
			ch := grid[nr][nc]
			if ch == '.' {
				return
			}
			if getMask(ch)&opp != 0 {
				required |= dir
			} else {
				forbidden |= dir
			}
		}
		check(r-1, c, Up, Down)
		check(r+1, c, Down, Up)
		check(r, c-1, Left, Right)
		check(r, c+1, Right, Left)

		var out []Shape
		for _, s := range shapes {
			if (s.Mask&required) == required && (s.Mask&forbidden) == 0 {
				out = append(out, s)
			}
		}
		return out
	}

	propagate := func() bool {
		for {
			changed := false
			for r := 0; r < rows; r++ {
				for c := 0; c < cols; c++ {
					if grid[r][c] != '.' {
						continue
					}
					vs := validShapes(r, c)
					if len(vs) == 0 {
						return false
					}
					if len(vs) == 1 {
						grid[r][c] = vs[0].Char
						changed = true
					}
				}
			}
			if !changed {
				break
			}
		}
		return true
	}

	isValidPartial := func() bool {
		dsu := newDSU(rows * cols)
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				ch := grid[r][c]
				if ch == '#' || ch == '.' {
					continue
				}
				m := getMask(ch)
				id := r*cols + c
				if (m&Right) != 0 && c+1 < cols && grid[r][c+1] != '.' && grid[r][c+1] != '#' {
					nid := r*cols + (c + 1)
					if !dsu.union(id, nid) {
						if dsu.size[dsu.find(id)] != totalTraceCells {
							return false
						}
					}
				}
				if (m&Down) != 0 && r+1 < rows && grid[r+1][c] != '.' && grid[r+1][c] != '#' {
					nid := (r+1)*cols + c
					if !dsu.union(id, nid) {
						if dsu.size[dsu.find(id)] != totalTraceCells {
							return false
						}
					}
				}
			}
		}
		return true
	}

	cloneGrid := func(src [][]byte) [][]byte {
		dst := make([][]byte, rows)
		for i := range src {
			dst[i] = append([]byte(nil), src[i]...)
		}
		return dst
	}

	var backtrack func() bool
	backtrack = func() bool {
		if !propagate() || !isValidPartial() {
			return false
		}

		bestR, bestC := -1, -1
		var bestOptions []Shape

		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if grid[r][c] == '.' {
					opts := validShapes(r, c)
					if len(opts) == 0 {
						return false
					}
					if bestR == -1 || len(opts) < len(bestOptions) {
						bestR, bestC = r, c
						bestOptions = opts
					}
				}
			}
		}

		if bestR == -1 {
			return true
		}

		saved := cloneGrid(grid)
		for _, opt := range bestOptions {
			grid[bestR][bestC] = opt.Char
			if backtrack() {
				return true
			}
			grid = cloneGrid(saved)
		}
		return false
	}

	backtrack()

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
