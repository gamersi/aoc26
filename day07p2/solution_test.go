package day07p2

import (
	"strings"
	"testing"

	"aoc/utils"
)

// X only follows from solving the cycle M <-> X together.
var testInput = `A is at 0,0
B is at 12,6
M is between A and X
X is between M and B`

func TestSolve(t *testing.T) {
	tests := []struct {
		input  string
		answer string
	}{
		{testInput, "8,4"},
	}

	if testing.Verbose() {
		utils.Verbose = true
	}

	for _, test := range tests {
		r := strings.NewReader(test.input)

		result := Solve(r).(string)

		if result != test.answer {
			t.Errorf("Expected %s, got %s", test.answer, result)
		}
	}
}
