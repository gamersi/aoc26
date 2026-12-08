package day08p1

import (
	"io"
	"strconv"
	"strings"

	"aoc/utils"
)

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)

	var seed string
	var start, length int

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch key {
		case "Seed":
			seed = val
		case "Password start":
			start, _ = strconv.Atoi(val)
		case "Password length":
			length, _ = strconv.Atoi(val)
		}
	}

	startIdx := start - 1
	targetLen := startIdx + length

	buf := []byte(seed)

	for step := 1; len(buf) < targetLen; step++ {
		endIdx := (step - 1) + step - 1
		for i := endIdx; i >= step-1; i-- {
			buf = append(buf, buf[i])
		}
	}

	return string(buf[startIdx : startIdx+length])
}
