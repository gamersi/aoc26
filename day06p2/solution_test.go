package day06p2

import (
	"strings"
	"testing"

	"aoc/utils"
)

var testInput = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestSolve(t *testing.T) {
	tests := []struct {
		input    string
		p1       Point
		p2       Point
		p3       Point
		targetID int
		answer   string
	}{
		{
			input:    testInput,
			p1:       Point{11, 20},
			p2:       Point{10, 22},
			p3:       Point{12, 20},
			targetID: 7,
			answer:   "12,22",
		},
	}

	if testing.Verbose() {
		utils.Verbose = true
	}

	for _, test := range tests {
		r := strings.NewReader(test.input)
		result := solveWithAnchors(r, test.p1, test.p2, test.p3, test.targetID)

		if result != test.answer {
			t.Errorf("Expected %s, got %s", test.answer, result)
		}
	}
}
