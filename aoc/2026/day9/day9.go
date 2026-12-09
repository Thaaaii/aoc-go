package day9

import (
	"fmt"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day9/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	board, err := parseBoard(buf.ReadLines())
	if err != nil {
		return [2]any{}, err
	}

	if !repairBoard(board) {
		return [2]any{}, fmt.Errorf("mainboard has contradictory trace connections")
	}
	result1 := calculateTime(board)

	repaired := completeBoard(board)
	if repaired == nil {
		return [2]any{}, fmt.Errorf("mainboard cannot form a single circuit")
	}

	result2 := calculateTime(repaired)

	return [2]any{result1, result2}, nil
}

func calculateTime(board [][]byte) int {
	var total int
	for row, tiles := range board {
		for col, tile := range tiles {
			total += traces[tile].baseTime * (1 + row + 1000*col)
		}
	}
	return total
}
