package day05p1

import (
	"io"
	"regexp"
	"strconv"
	"strings"

	"aoc/utils"
)

func pressOct(display int) int {
	octalStr := strconv.FormatInt(int64(display), 8)
	return utils.Atoi(octalStr)
}

func pressButton(displayValue int, button string) int {
	if len(button) == 1 {
		return displayValue*10 + utils.Atoi(button)
	}
	if strings.HasPrefix(button, "*") {
		return displayValue * utils.Atoi(button[1:])
	}
	if strings.HasPrefix(button, "/") {
		return displayValue / utils.Atoi(button[1:])
	}
	if button == "oct" {
		return pressOct(displayValue)
	}
	if button == "bksp" {
		return displayValue / 10
	}
	if strings.Contains(button, "->") {
		parts := strings.Split(button, "->")
		replaced := strings.ReplaceAll(strconv.Itoa(displayValue), parts[0], parts[1])
		return utils.Atoi(replaced)
	}
	return displayValue
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)

	re := regexp.MustCompile(`\[([^\]]+)\]`)
	matches := re.FindAllStringSubmatch(lines[0], -1)

	buttons := make([]string, len(matches))
	for i, match := range matches {
		buttons[i] = match[1]
	}

	const maxPresses = 3

	distinctNumbers := map[int]bool{0: true}

	type state struct {
		val     int
		presses int
	}
	visited := map[state]bool{{0, 0}: true}
	queue := []state{{0, 0}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr.presses == maxPresses {
			continue
		}

		for _, btn := range buttons {
			nextVal := pressButton(curr.val, btn)
			distinctNumbers[nextVal] = true

			nextState := state{nextVal, curr.presses + 1}
			if !visited[nextState] {
				visited[nextState] = true
				queue = append(queue, nextState)
			}
		}
	}

	sum := 0
	for num := range distinctNumbers {
		sum += num
	}

	return sum
}
