package day11

import (
	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day11/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	lines := buf.ReadLines()
	operations := parseOperations(lines)

	result1, err := itemToLocation(2026, operations)
	if err != nil {
		return [2]any{}, err
	}

	return [2]any{result1}, nil
}
