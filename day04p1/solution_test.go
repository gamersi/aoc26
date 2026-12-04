package day04p1

import (
	"strings"
	"testing"

	"aoc/utils"
)

var testInput = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

func TestSolve(t *testing.T) {
	tests := []struct {
		input  string
		answer int
	}{
		{testInput, 16},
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
