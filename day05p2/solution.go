package day05p2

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
	nextVal := displayValue

	if len(button) == 1 {
		nextVal = displayValue*10 + utils.Atoi(button)
	} else if strings.HasPrefix(button, "*") {
		nextVal = displayValue * utils.Atoi(button[1:])
	} else if strings.HasPrefix(button, "/") {
		nextVal = displayValue / utils.Atoi(button[1:])
	} else if button == "oct" {
		nextVal = pressOct(displayValue)
	} else if button == "bksp" {
		nextVal = displayValue / 10
	} else if strings.Contains(button, "->") {
		parts := strings.Split(button, "->")
		replaced := strings.ReplaceAll(strconv.Itoa(displayValue), parts[0], parts[1])
		nextVal = utils.Atoi(replaced)
	}

	if nextVal > 9999 {
		return displayValue
	}

	return nextVal
}

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)

	re := regexp.MustCompile(`\[([^\]]+)\]`)
	matches := re.FindAllStringSubmatch(lines[0], -1)

	buttons := make([]string, len(matches))
	for i, match := range matches {
		buttons[i] = match[1]
	}

	visited := map[int]bool{0: true}
	queue := []int{0}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, btn := range buttons {
			nextVal := pressButton(curr, btn)
			if !visited[nextVal] {
				visited[nextVal] = true
				queue = append(queue, nextVal)
			}
		}
	}

	sum := 0
	for num := range visited {
		sum += num
	}

	return sum
}
