package day10p1

import (
	"io"

	"aoc/utils"
)

type SingleRobotGraph struct {
	Region *Region
	Start  utils.Point
}

type Region struct {
	Grid     [][]byte
	Rows     int
	Cols     int
	Robots   []utils.Point
	Shelters map[utils.Point]bool
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)

	regions, err := parseRegions(lines)
	if err != nil {
		panic(err)
	}

	var product uint64 = 1

	for _, reg := range regions {
		var total uint64

		for _, robot := range reg.Robots {
			graph := &SingleRobotGraph{
				Region: reg,
				Start:  robot,
			}

			bfs := utils.NewBFS[utils.Point]()

			final, err := bfs.Run(graph)
			if err != nil {
				panic(err)
			}

			total += bfs.Distance[final]
		}

		product *= total
	}

	return product
}

func parseRegions(lines []string) ([]*Region, error) {
	var regions []*Region
	var block []string

	flushBlock := func() error {
		if len(block) == 0 {
			return nil
		}

		reg := &Region{
			Grid:     make([][]byte, len(block)),
			Rows:     len(block),
			Cols:     len(block[0]),
			Shelters: make(map[utils.Point]bool),
		}

		for r, line := range block {
			rowBytes := []byte(line)
			for c, ch := range rowBytes {
				p := utils.Point{X: c, Y: r}
				switch ch {
				case '@':
					reg.Robots = append(reg.Robots, p)
					rowBytes[c] = '.'
				case 'S':
					reg.Shelters[p] = true
				}
			}
			reg.Grid[r] = rowBytes
		}

		regions = append(regions, reg)
		block = block[:0]
		return nil
	}

	for _, line := range lines {
		if line == "" {
			if err := flushBlock(); err != nil {
				return nil, err
			}
		} else {
			block = append(block, line)
		}
	}
	if err := flushBlock(); err != nil {
		return nil, err
	}

	return regions, nil
}

func (g *SingleRobotGraph) GetInitial() utils.Point {
	return g.Start
}

func (g *SingleRobotGraph) IsFinal(p utils.Point) bool {
	return g.Region.Shelters[p]
}

func (g *SingleRobotGraph) GetNeighbors(p utils.Point) []utils.Point {
	neighbors := make([]utils.Point, 0, 4)
	r := g.Region

	for _, dir := range utils.Directions {
		next := p.Add(dir)

		if next.Y < 0 || next.Y >= r.Rows ||
			next.X < 0 || next.X >= r.Cols {
			continue
		}

		if r.Grid[next.Y][next.X] == '#' {
			continue
		}

		neighbors = append(neighbors, next)
	}

	return neighbors
}
