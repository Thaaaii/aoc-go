package day8

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day8/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	lines := buf.ReadLines()
	if len(lines) != 3 {
		return [2]any{}, fmt.Errorf("input line count is %d and not 3", len(lines))
	}

	seed := strings.Split(lines[0], ": ")[1]
	passwordStartRaw := strings.Split(lines[1], ": ")[1]
	passwordLengthRaw := strings.Split(lines[2], ": ")[1]

	passwordStart, err := strconv.Atoi(passwordStartRaw)
	if err != nil {
		return [2]any{}, err
	}

	passwordLength, err := strconv.Atoi(passwordLengthRaw)
	if err != nil {
		return [2]any{}, err
	}

	result1 := password(seed, passwordStart, passwordLength)
	result2 := password(seed, passwordStart+100_000_000_000_000, passwordLength)

	return [2]any{result1, result2}, nil
}

func lengthAfter(seedLen, step int) int {
	return seedLen + step*(step+1)/2
}

func stepForPosition(seedLen, pos int) int {
	if pos <= seedLen {
		return 0
	}

	// Direct calculation via pq-formula for quadratic equations.
	step := int(math.Ceil(math.Sqrt(0.25+2*float64(pos-seedLen)) - 0.5))

	// Correct the estimate at step boundaries if floating-point rounding moved it.
	if lengthAfter(seedLen, step) < pos {
		step++
	} else if lengthAfter(seedLen, step-1) >= pos {
		step--
	}

	return step
}

func password(seed string, start, size int) string {
	seedLen := len(seed)
	result := make([]byte, size)

	for i := range result {
		pos := start + i
		for pos > seedLen {
			step := stepForPosition(seedLen, pos)
			firstAdded := lengthAfter(seedLen, step-1) + 1
			offset := pos - firstAdded
			pos = 2*step - 1 - offset
		}

		result[i] = seed[pos-1]
	}

	return string(result)
}
