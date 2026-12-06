package day06p1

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
		input  string
		answer int
	}{
		{testInput, 6},
	}

	if testing.Verbose() {
		utils.Verbose = true
	}

	for _, test := range tests {
		r := strings.NewReader(test.input)

		result := Solve(r).(int)

		if result != test.answer {
			t.Errorf("Expected %d, got %d", test.answer, result)
		}
	}
}
