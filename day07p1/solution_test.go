package day07p1

import (
	"strings"
	"testing"

	"aoc/utils"
)

var testInput = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestSolve(t *testing.T) {
	tests := []struct {
		input  string
		answer string
	}{
		{testInput, "10185,13797"},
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
