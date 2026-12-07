package day07p2

import (
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"

	"aoc/utils"
)

// holy shit wtaf was this

type RuleType int

const (
	RuleFixed RuleType = iota
	RuleOffset
	RuleBetween
)

type Rule struct {
	Type   RuleType
	Target string
	X, Y   int
	RefA   string
	RefB   string
}

var (
	reFixed   = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	reOffset  = regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
	reBetween = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func parseInput(lines []string) ([]Rule, error) {
	var rules []Rule

	for _, line := range lines {
		if m := reFixed.FindStringSubmatch(line); m != nil {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			rules = append(rules, Rule{Type: RuleFixed, Target: m[1], X: x, Y: y})
		} else if m := reOffset.FindStringSubmatch(line); m != nil {
			dx, _ := strconv.Atoi(m[2])
			dy, _ := strconv.Atoi(m[3])
			rules = append(rules, Rule{Type: RuleOffset, Target: m[1], X: dx, Y: dy, RefA: m[4]})
		} else if m := reBetween.FindStringSubmatch(line); m != nil {
			rules = append(rules, Rule{Type: RuleBetween, Target: m[1], RefA: m[2], RefB: m[3]})
		} else {
			return nil, fmt.Errorf("unrecognized instruction format: %q", line)
		}
	}

	return rules, nil
}

const eps = 1e-6

type system struct {
	rules []Rule
	idx   map[string]int
	rows  [][]float64
}

func newSystem(rules []Rule) *system {
	s := &system{rules: rules, idx: make(map[string]int)}
	id := func(n string) int {
		if i, ok := s.idx[n]; ok {
			return i
		}
		s.idx[n] = len(s.idx)
		return s.idx[n]
	}
	type term struct{ col, coef int }
	var terms [][]term
	for _, r := range rules {
		switch r.Type {
		case RuleFixed:
			terms = append(terms, []term{{id(r.Target), 1}})
		case RuleOffset:
			terms = append(terms, []term{{id(r.Target), 1}, {id(r.RefA), -1}})
		case RuleBetween:
			terms = append(terms, []term{{id(r.Target), 2}, {id(r.RefA), -1}, {id(r.RefB), -1}})
		}
	}
	for _, ts := range terms {
		row := make([]float64, len(s.idx))
		for _, t := range ts {
			row[t.col] += float64(t.coef)
		}
		s.rows = append(s.rows, row)
	}
	return s
}

func (s *system) solveRHS(b []float64) map[int]float64 {
	n := len(s.idx)
	m := make([][]float64, len(s.rows))
	for i, row := range s.rows {
		m[i] = append(append([]float64(nil), row...), b[i])
	}

	var pivots []int
	r := 0
	for c := 0; c < n && r < len(m); c++ {
		best := r
		for i := r + 1; i < len(m); i++ {
			if math.Abs(m[i][c]) > math.Abs(m[best][c]) {
				best = i
			}
		}
		if math.Abs(m[best][c]) < eps {
			continue
		}
		m[r], m[best] = m[best], m[r]
		p := m[r][c]
		for k := c; k <= n; k++ {
			m[r][k] /= p
		}
		for i := range m {
			if i == r || m[i][c] == 0 {
				continue
			}
			f := m[i][c]
			for k := c; k <= n; k++ {
				m[i][k] -= f * m[r][k]
			}
		}
		pivots = append(pivots, c)
		r++
	}

	isPivot := make([]bool, n)
	for _, c := range pivots {
		isPivot[c] = true
	}
	vals := make(map[int]float64)
	for i, c := range pivots {
		determined := true
		for k := 0; k < n; k++ {
			if !isPivot[k] && math.Abs(m[i][k]) > eps {
				determined = false
				break
			}
		}
		if determined {
			vals[c] = m[i][n]
		}
	}
	return vals
}

func (s *system) solveAxis(get func(Rule) int) (map[int]int, error) {
	b := make([]float64, len(s.rules))
	for i, r := range s.rules {
		if r.Type != RuleBetween {
			b[i] = float64(get(r))
		}
	}

	for iter := 0; iter < 10; iter++ {
		vals := s.solveRHS(b)
		ints := make(map[int]int, len(vals))
		integral := true
		for k, v := range vals {
			if math.Abs(v-math.Round(v)) > 1e-3 {
				integral = false
			}
			ints[k] = int(math.Round(v))
		}

		changed := false
		for i, r := range s.rules {
			if r.Type != RuleBetween {
				continue
			}
			a, okA := ints[s.idx[r.RefA]]
			c, okC := ints[s.idx[r.RefB]]
			if !okA || !okC {
				continue
			}
			want := -float64(((a+c)%2 + 2) % 2)
			if b[i] != want {
				b[i] = want
				changed = true
			}
		}
		if !changed {
			if !integral {
				return nil, fmt.Errorf("no integer solution")
			}
			return ints, s.verify(ints, get)
		}
	}
	return nil, fmt.Errorf("parity iteration did not converge")
}

func (s *system) verify(v map[int]int, get func(Rule) int) error {
	for _, r := range s.rules {
		t, okT := v[s.idx[r.Target]]
		switch r.Type {
		case RuleFixed:
			if okT && t != get(r) {
				return fmt.Errorf("rule for %s violated", r.Target)
			}
		case RuleOffset:
			a, okA := v[s.idx[r.RefA]]
			if okT && okA && t != a+get(r) {
				return fmt.Errorf("rule for %s violated", r.Target)
			}
		case RuleBetween:
			a, okA := v[s.idx[r.RefA]]
			c, okC := v[s.idx[r.RefB]]
			if okT && okA && okC && t != (a+c)/2 {
				return fmt.Errorf("rule for %s violated", r.Target)
			}
		}
	}
	return nil
}

func locate(rules []Rule, name string) (utils.Point, error) {
	s := newSystem(rules)
	col, ok := s.idx[name]
	if !ok {
		return utils.Point{}, fmt.Errorf("%q never mentioned", name)
	}
	xs, err := s.solveAxis(func(r Rule) int { return r.X })
	if err != nil {
		return utils.Point{}, err
	}
	ys, err := s.solveAxis(func(r Rule) int { return r.Y })
	if err != nil {
		return utils.Point{}, err
	}
	x, okX := xs[col]
	y, okY := ys[col]
	if !okX || !okY {
		return utils.Point{}, fmt.Errorf("%q is not uniquely determined", name)
	}
	return utils.Point{X: x, Y: y}, nil
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)

	rules, err := parseInput(lines)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parse error: %v\n", err)
		os.Exit(1)
	}

	x, err := locate(rules, "X")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Resolution error: %v\n", err)
		os.Exit(1)
	}

	return fmt.Sprintf("%d,%d", x.X, x.Y)
}
