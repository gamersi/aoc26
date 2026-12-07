package day07p1

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"

	"aoc/utils"
)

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

func parseInput(lines []string) (map[string]Rule, error) {
	rules := make(map[string]Rule)

	for _, line := range lines {
		if m := reFixed.FindStringSubmatch(line); m != nil {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			rules[m[1]] = Rule{Type: RuleFixed, Target: m[1], X: x, Y: y}
		} else if m := reOffset.FindStringSubmatch(line); m != nil {
			dx, _ := strconv.Atoi(m[2])
			dy, _ := strconv.Atoi(m[3])
			rules[m[1]] = Rule{Type: RuleOffset, Target: m[1], X: dx, Y: dy, RefA: m[4]}
		} else if m := reBetween.FindStringSubmatch(line); m != nil {
			rules[m[1]] = Rule{Type: RuleBetween, Target: m[1], RefA: m[2], RefB: m[3]}
		} else {
			return nil, fmt.Errorf("unrecognized instruction format: %q", line)
		}
	}

	return rules, nil
}

func resolve(name string, rules map[string]Rule, memo map[string]utils.Point) (utils.Point, error) {
	if pt, ok := memo[name]; ok {
		return pt, nil
	}

	rule, exists := rules[name]
	if !exists {
		return utils.Point{}, fmt.Errorf("missing rule for location %q", name)
	}

	var result utils.Point
	switch rule.Type {
	case RuleFixed:
		result = utils.Point{X: rule.X, Y: rule.Y}

	case RuleOffset:
		base, err := resolve(rule.RefA, rules, memo)
		if err != nil {
			return utils.Point{}, err
		}
		result = utils.Point{X: base.X + rule.X, Y: base.Y + rule.Y}

	case RuleBetween:
		ptA, err := resolve(rule.RefA, rules, memo)
		if err != nil {
			return utils.Point{}, err
		}
		ptB, err := resolve(rule.RefB, rules, memo)
		if err != nil {
			return utils.Point{}, err
		}
		result = utils.Point{
			X: (ptA.X + ptB.X) / 2,
			Y: (ptA.Y + ptB.Y) / 2,
		}
	}

	memo[name] = result
	return result, nil
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)

	rules, err := parseInput(lines)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parse error: %v\n", err)
		os.Exit(1)
	}

	memo := make(map[string]utils.Point)
	shovel, err := resolve("SHOVEL", rules, memo)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Resolution error: %v\n", err)
		os.Exit(1)
	}

	return fmt.Sprintf("%d,%d", shovel.X, shovel.Y)
}
