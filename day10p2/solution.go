package day10p2

import (
	"fmt"
	"io"

	"aoc/utils"
)

const MaxRobots = 20

type State struct {
	Robots [MaxRobots]uint16
}

type Region struct {
	Grid    [][]byte
	Rows    int
	Cols    int
	Start   State
	NumBots int

	Shelters    []bool
	Distances   []int
	Transitions [][4]uint16
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)

	regions, err := parseRegions(lines)
	if err != nil {
		panic(err)
	}

	var product uint64 = 1

	for _, reg := range regions {
		reg.PrecomputeTransitions()
		reg.PrecomputeDistances()

		for i := 0; i < reg.NumBots; i++ {
			if reg.Distances[reg.Start.Robots[i]] < 0 {
				panic("robot cannot reach a shelter")
			}
		}

		astar := utils.NewAStar[State]()

		final, err := astar.Run(reg)
		if err != nil {
			panic(err)
		}

		product *= uint64(astar.Distance[final])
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

		rows := len(block)
		cols := len(block[0])
		size := rows * cols

		if size > 1<<16 {
			return fmt.Errorf(
				"region exceeds uint16 tile capacity: %d",
				size,
			)
		}

		reg := &Region{
			Grid:     make([][]byte, rows),
			Rows:     rows,
			Cols:     cols,
			Shelters: make([]bool, size),
		}

		for y, line := range block {
			if len(line) != cols {
				return fmt.Errorf(
					"inconsistent row width at row %d",
					y,
				)
			}

			rowBytes := []byte(line)

			for x, ch := range rowBytes {
				index := uint16(y*cols + x)

				switch ch {
				case '@':
					if reg.NumBots >= MaxRobots {
						return fmt.Errorf(
							"region exceeds MaxRobots (%d)",
							MaxRobots,
						)
					}

					reg.Start.Robots[reg.NumBots] = index
					reg.NumBots++

					rowBytes[x] = '.'

				case 'S':
					reg.Shelters[index] = true
				}
			}

			reg.Grid[y] = rowBytes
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

func (r *Region) GetInitial() State {
	return r.Start
}

func (r *Region) IsFinal(s State) bool {
	for i := 0; i < r.NumBots; i++ {
		if !r.Shelters[s.Robots[i]] {
			return false
		}
	}

	return true
}

func (r *Region) GetNeighbors(s State) []State {
	neighbors := make([]State, 0, 4)

	for dir := 0; dir < 4; dir++ {
		next := s

		for i := 0; i < r.NumBots; i++ {
			next.Robots[i] = r.Transitions[s.Robots[i]][dir]
		}

		if next != s {
			neighbors = append(neighbors, next)
		}
	}

	return neighbors
}

func (r *Region) Heuristic(s State) int {
	h := 0

	for i := 0; i < r.NumBots; i++ {
		d := r.Distances[s.Robots[i]]

		if d > h {
			h = d
		}
	}

	return h
}

func (r *Region) PrecomputeTransitions() {
	size := r.Rows * r.Cols

	r.Transitions = make([][4]uint16, size)

	for y := 0; y < r.Rows; y++ {
		for x := 0; x < r.Cols; x++ {
			index := uint16(y*r.Cols + x)

			for dir := 0; dir < 4; dir++ {
				r.Transitions[index][dir] = index
			}

			if r.Grid[y][x] == '#' {
				continue
			}

			p := utils.Point{X: x, Y: y}

			for dir, delta := range utils.Directions {
				next := p.Add(delta)

				if next.Y < 0 || next.Y >= r.Rows ||
					next.X < 0 || next.X >= r.Cols {
					continue
				}

				if r.Grid[next.Y][next.X] == '#' {
					continue
				}

				nextIndex := uint16(
					next.Y*r.Cols + next.X,
				)

				r.Transitions[index][dir] = nextIndex
			}
		}
	}
}

func (r *Region) PrecomputeDistances() {
	size := r.Rows * r.Cols

	r.Distances = make([]int, size)

	for i := range r.Distances {
		r.Distances[i] = -1
	}

	queue := make([]uint16, 0, size)

	for index, isShelter := range r.Shelters {
		if !isShelter {
			continue
		}

		r.Distances[index] = 0
		queue = append(queue, uint16(index))
	}

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		d := r.Distances[current]

		for _, next := range r.Transitions[current] {
			if r.Distances[next] != -1 {
				continue
			}

			r.Distances[next] = d + 1
			queue = append(queue, next)
		}
	}
}
