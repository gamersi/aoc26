package day08p2

import (
	"io"
	"math/bits"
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

	targetStart := uint64(start) + 100_000_000_000_000 - 1

	ans := make([]byte, length)
	for k := 0; k < length; k++ {
		ans[k] = charAt(seed, targetStart+uint64(k))
	}

	return string(ans)
}

func charAt(seed string, idx uint64) byte {
	L := uint64(len(seed))

	for idx >= L {
		d := idx - L
		n := (1 + isqrt(1+8*d)) / 2

		blockStart := L + n*(n-1)/2
		offset := idx - blockStart

		idx = (2*n - 2) - offset
	}

	return seed[idx]
}

func isqrt(x uint64) uint64 {
	if x == 0 {
		return 0
	}
	n := uint64(1) << ((bits.Len64(x) + 1) / 2)
	for {
		next := (n + x/n) >> 1
		if next >= n {
			return n
		}
		n = next
	}
}
