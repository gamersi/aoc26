package day01p1

import (
	"io"
	"sort"

	"aoc/utils"
)

func Solve(r io.Reader) any {
	lines := utils.ReadLines(r)
	nums := utils.StringsToInts(lines)
	occurances := make(map[int]int)
	uniqueNums := make([]int, 0, len(nums))

	for _, v := range nums {
		if occurances[v] == 0 {
			uniqueNums = append(uniqueNums, v)
		}
		occurances[v]++
	}

	sort.Slice(uniqueNums, func(i, j int) bool {
		return occurances[uniqueNums[i]] > occurances[uniqueNums[j]]
	})

	return uniqueNums[0] * uniqueNums[1] * uniqueNums[2]
}
