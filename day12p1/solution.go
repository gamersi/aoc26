package day12p1

import (
	"fmt"
	"io"
	"math"

	"aoc/utils"
)

const (
	startRoom  = 'T'
	expansions = 8
	inf        = math.MaxInt / 4
)

type Room struct {
	Template []string
	Layout   []string
}

type side int

const (
	left side = iota
	right
	top
	bottom
)

type port struct {
	side side
	pos  int
}

// block holds the boundary ports of a room at some expansion level and the
// shortest distances between them. Dead-end ports are dropped.
type block struct {
	ports []port
	dist  [][]int
}

type blockKey struct {
	name  byte
	level int
}

type solver struct {
	rooms map[byte]Room
	memo  map[blockKey]*block
}

func Solve(r io.Reader) any {
	s := solver{parse(r), map[blockKey]*block{}}
	b := s.block(startRoom, expansions+1)

	best := inf
	for i, a := range b.ports {
		for j, c := range b.ports {
			if a.side == left && c.side == right {
				best = min(best, b.dist[i][j])
			}
		}
	}
	return best
}

func parse(r io.Reader) map[byte]Room {
	var blocks [][]string
	for _, b := range utils.ReadBlocks(r) {
		if len(b) > 0 {
			blocks = append(blocks, b)
		}
	}

	rooms := map[byte]Room{}
	for i := 0; i+2 < len(blocks); i += 3 {
		var name string
		_, err := fmt.Sscanf(blocks[i][0], "Room %q:", &name)
		utils.Check(err, "bad room header %q", blocks[i][0])
		rooms[name[0]] = Room{blocks[i+1], blocks[i+2]}
	}
	return rooms
}

func (s *solver) size(level int) int {
	n := len(s.rooms[startRoom].Layout)
	for range level {
		n *= len(s.rooms[startRoom].Template)
	}
	return n
}

func (s *solver) block(name byte, level int) *block {
	key := blockKey{name, level}
	if b, ok := s.memo[key]; ok {
		return b
	}

	var b *block
	if level == 0 {
		b = mundane(s.rooms[name].Layout)
	} else {
		b = s.composite(s.rooms[name].Template, level)
	}
	s.memo[key] = b
	return b
}

func mundane(layout []string) *block {
	n := len(layout)
	g := cellGraph{cells: layout}

	var ports []port
	var cells []utils.Point
	add := func(sd side, pos int, c utils.Point) {
		if g.open(c) {
			ports = append(ports, port{sd, pos})
			cells = append(cells, c)
		}
	}
	for i := range n {
		add(left, i, utils.Point{X: 0, Y: i})
		add(right, i, utils.Point{X: n - 1, Y: i})
		add(top, i, utils.Point{X: i, Y: 0})
		add(bottom, i, utils.Point{X: i, Y: n - 1})
	}

	dist := make([][]int, len(ports))
	for a := range ports {
		g.start = cells[a]
		bfs := utils.NewBFS[utils.Point]()
		bfs.Run(g)
		dist[a] = make([]int, len(ports))
		for c := range ports {
			dist[a][c] = inf
			if d, ok := bfs.Distance[cells[c]]; ok {
				dist[a][c] = int(d)
			}
		}
	}
	return prune(ports, dist)
}

func (s *solver) composite(tmpl []string, level int) *block {
	k := len(tmpl)
	sub := s.size(level - 1)

	index := make([][]map[port]int, k)
	var g nodeGraph
	n := 0
	for i := range k {
		index[i] = make([]map[port]int, k)
		for j := range k {
			b := s.block(tmpl[i][j], level-1)
			index[i][j] = map[port]int{}
			for a, p := range b.ports {
				index[i][j][p] = n + a
				g.adj = append(g.adj, nil)
				for c := range b.ports {
					if a != c && b.dist[a][c] < inf {
						g.link(n+a, n+c, b.dist[a][c])
					}
				}
			}
			n += len(b.ports)
		}
	}

	var outer []port
	var outerNode []int
	for i := range k {
		for j := range k {
			for p, node := range index[i][j] {
				if p.side == right && j+1 < k {
					if m, ok := index[i][j+1][port{left, p.pos}]; ok {
						g.link(node, m, 1)
						g.link(m, node, 1)
					}
				}
				if p.side == bottom && i+1 < k {
					if m, ok := index[i+1][j][port{top, p.pos}]; ok {
						g.link(node, m, 1)
						g.link(m, node, 1)
					}
				}

				onEdge := (p.side == left && j == 0) || (p.side == right && j == k-1) ||
					(p.side == top && i == 0) || (p.side == bottom && i == k-1)
				if !onEdge {
					continue
				}
				offset := i * sub
				if p.side == top || p.side == bottom {
					offset = j * sub
				}
				outer = append(outer, port{p.side, offset + p.pos})
				outerNode = append(outerNode, node)
			}
		}
	}

	dist := make([][]int, len(outer))
	for a := range outer {
		g.start = outerNode[a]
		d := utils.NewDijkstra[int]()
		d.Run(g)
		dist[a] = make([]int, len(outer))
		for c := range outer {
			dist[a][c] = inf
			if v, ok := d.Distance[outerNode[c]]; ok {
				dist[a][c] = int(v)
			}
		}
	}
	return prune(outer, dist)
}

func prune(ports []port, dist [][]int) *block {
	var keep []int
	for a := range ports {
		for c := range ports {
			if a != c && dist[a][c] < inf {
				keep = append(keep, a)
				break
			}
		}
	}

	b := &block{make([]port, len(keep)), make([][]int, len(keep))}
	for x, a := range keep {
		b.ports[x] = ports[a]
		b.dist[x] = make([]int, len(keep))
		for y, c := range keep {
			b.dist[x][y] = dist[a][c]
		}
	}
	return b
}

type cellGraph struct {
	cells []string
	start utils.Point
}

func (g cellGraph) GetInitial() utils.Point  { return g.start }
func (g cellGraph) IsFinal(utils.Point) bool { return false }

func (g cellGraph) open(p utils.Point) bool {
	return p.Y >= 0 && p.Y < len(g.cells) && p.X >= 0 && p.X < len(g.cells[p.Y]) &&
		g.cells[p.Y][p.X] == '.'
}

func (g cellGraph) GetNeighbors(p utils.Point) []utils.Point {
	var out []utils.Point
	for _, d := range utils.Directions {
		if np := p.Add(d); g.open(np) {
			out = append(out, np)
		}
	}
	return out
}

type nodeGraph struct {
	adj   [][]utils.Edge[int]
	start int
}

func (g *nodeGraph) link(a, b, d int) {
	g.adj[a] = append(g.adj[a], utils.Edge[int]{Node: b, Distance: uint64(d)})
}

func (g nodeGraph) GetInitial() int                  { return g.start }
func (g nodeGraph) IsFinal(int) bool                 { return false }
func (g nodeGraph) GetEdges(n int) []utils.Edge[int] { return g.adj[n] }
