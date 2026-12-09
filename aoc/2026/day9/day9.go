package day9

import (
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

	repairBoard(board)

	var total int64
	for row, tiles := range board {
		for col, tile := range tiles {
			total += traces[tile].baseTime * (1 + int64(row) + 1000*int64(col))
		}
	}
	return [2]any{total, nil}, nil
}
