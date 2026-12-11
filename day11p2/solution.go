package day11p2

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"aoc/utils"
)

type OpType int

const (
	OpAdd OpType = iota
	OpSub
)

type CondType int

const (
	CondNone CondType = iota
	CondLt
	CondGt
)

type Instruction struct {
	Op   OpType
	X    int64
	Cond CondType
	Y    int64
}

type Interval struct {
	Lo, Hi int64
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)
	instructions, err := parseInstructions(lines)
	if err != nil {
		panic(err)
	}

	intervals := []Interval{{Lo: 2026, Hi: 2026}}

	for i := len(instructions) - 1; i >= 0; i-- {
		inst := instructions[i]
		var next []Interval

		for _, iv := range intervals {
			switch inst.Cond {
			case CondNone:
				next = append(next, invertInterval(iv, inst))

			case CondLt:
				if skipped, ok := clampMin(iv, inst.Y); ok {
					next = append(next, skipped)
				}
				pre := invertInterval(iv, inst)
				if executed, ok := clampMax(pre, inst.Y-1); ok {
					next = append(next, executed)
				}

			case CondGt:
				if skipped, ok := clampMax(iv, inst.Y); ok {
					next = append(next, skipped)
				}
				pre := invertInterval(iv, inst)
				if executed, ok := clampMin(pre, inst.Y+1); ok {
					next = append(next, executed)
				}
			}
		}

		intervals = mergeIntervals(next)
	}

	var totalIDs int64
	for _, iv := range intervals {
		totalIDs += iv.Hi - iv.Lo + 1
	}

	return totalIDs
}

func invertInterval(iv Interval, inst Instruction) Interval {
	if inst.Op == OpAdd {
		return Interval{Lo: iv.Lo - inst.X, Hi: iv.Hi - inst.X}
	}
	return Interval{Lo: inst.X - iv.Hi, Hi: inst.X - iv.Lo}
}

func clampMin(iv Interval, minVal int64) (Interval, bool) {
	if minVal > iv.Lo {
		iv.Lo = minVal
	}
	return iv, iv.Lo <= iv.Hi
}

func clampMax(iv Interval, maxVal int64) (Interval, bool) {
	if maxVal < iv.Hi {
		iv.Hi = maxVal
	}
	return iv, iv.Lo <= iv.Hi
}

func mergeIntervals(ivs []Interval) []Interval {
	if len(ivs) <= 1 {
		return ivs
	}

	sort.Slice(ivs, func(i, j int) bool {
		if ivs[i].Lo == ivs[j].Lo {
			return ivs[i].Hi < ivs[j].Hi
		}
		return ivs[i].Lo < ivs[j].Lo
	})

	merged := make([]Interval, 0, len(ivs))
	curr := ivs[0]

	for _, next := range ivs[1:] {
		if next.Lo <= curr.Hi+1 {
			if next.Hi > curr.Hi {
				curr.Hi = next.Hi
			}
		} else {
			merged = append(merged, curr)
			curr = next
		}
	}
	merged = append(merged, curr)

	return merged
}

func parseInstructions(lines []string) ([]Instruction, error) {
	instructions := make([]Instruction, 0, len(lines))

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var inst Instruction

		parts := strings.SplitN(line, " if ", 2)
		assignPart := strings.TrimSpace(parts[0])

		if len(parts) == 2 {
			condPart := strings.TrimSpace(parts[1])
			condFields := strings.Fields(condPart)
			if len(condFields) != 3 || condFields[0] != "acc" {
				return nil, fmt.Errorf("line %d: invalid condition %q", i+1, condPart)
			}

			switch condFields[1] {
			case "<":
				inst.Cond = CondLt
			case ">":
				inst.Cond = CondGt
			default:
				return nil, fmt.Errorf("line %d: unknown operator %q", i+1, condFields[1])
			}

			y, err := strconv.ParseInt(condFields[2], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid threshold %q: %w", i+1, condFields[2], err)
			}
			inst.Y = y
		}

		assignFields := strings.Fields(assignPart)
		if len(assignFields) != 5 || assignFields[0] != "acc" || assignFields[1] != "=" {
			return nil, fmt.Errorf("line %d: invalid assignment %q", i+1, assignPart)
		}

		switch {
		case assignFields[2] == "acc" && assignFields[3] == "+":
			inst.Op = OpAdd
			x, err := strconv.ParseInt(assignFields[4], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid operand %q: %w", i+1, assignFields[4], err)
			}
			inst.X = x

		case assignFields[3] == "-" && assignFields[4] == "acc":
			inst.Op = OpSub
			x, err := strconv.ParseInt(assignFields[2], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid operand %q: %w", i+1, assignFields[2], err)
			}
			inst.X = x

		default:
			return nil, fmt.Errorf("line %d: unsupported instruction format %q", i+1, assignPart)
		}

		instructions = append(instructions, inst)
	}

	return instructions, nil
}
