package day11p1

import (
	"fmt"
	"io"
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

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)
	instructions, err := parseInstructions(lines)
	if err != nil {
		panic(err)
	}

	var acc int64

	acc = 2026

	for _, instruction := range instructions {
		if instruction.Cond != CondNone {
			if instruction.Cond == CondLt && acc >= instruction.Y {
				continue
			}
			if instruction.Cond == CondGt && acc <= instruction.Y {
				continue
			}
		}
		if instruction.Op == OpAdd {
			acc += instruction.X
		} else {
			acc = instruction.X - acc
		}
	}

	return acc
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
