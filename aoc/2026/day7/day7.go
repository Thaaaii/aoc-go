package day7

import (
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day7/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	lines := buf.ReadLines()
	if err != nil {
		return [2]any{}, err
	}

	equations, err := parseEquations(lines)
	if err != nil {
		return [2]any{}, err
	}

	loc1, err := solveEquations(equations, "SHOVEL")
	if err != nil {
		return [2]any{}, err
	}
	result1 := strings.Join([]string{strconv.Itoa(loc1.X), strconv.Itoa(loc1.Y)}, ",")

	loc2, err := solveEquations(equations, "X")
	if err != nil {
		return [2]any{}, err
	}
	result2 := strings.Join([]string{strconv.Itoa(loc2.X), strconv.Itoa(loc2.Y)}, ",")

	return [2]any{result1, result2}, nil
}
