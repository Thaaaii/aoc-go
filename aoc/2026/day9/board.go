package day9

import (
	"fmt"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/datastructures/point"
	"github.com/zyedidia/generic/queue"
)

func parseBoard(lines []string) ([][]byte, error) {
	if len(lines) == 0 || lines[0] == "" {
		return nil, fmt.Errorf("empty mainboard")
	}

	width := len(strings.TrimSpace(lines[0]))
	board := make([][]byte, len(lines))
	for row, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) != width {
			return nil, fmt.Errorf("mainboard row %d has width %d, want %d", row+1, len(line), width)
		}
		board[row] = []byte(line)
	}

	return board, nil
}

func repairBoard(board [][]byte) {
	damagedTraces := queue.New[point.Point2D]()
	for row, tiles := range board {
		for col, tile := range tiles {
			if tile == '.' {
				damagedTraces.Enqueue(point.Point2D{X: col, Y: row})
			}
		}
	}

	for !damagedTraces.Empty() {
		tile := damagedTraces.Dequeue()
		if board[tile.Y][tile.X] != '.' {
			continue
		}

		shape := deduceTrace(board, tile)
		if shape == '.' {
			continue
		}

		board[tile.Y][tile.X] = shape
		for _, direction := range directions {
			neighbor := tile.Add(direction.offset)
			if inBounds(board, neighbor) && board[neighbor.Y][neighbor.X] == '.' {
				damagedTraces.Enqueue(neighbor)
			}
		}
	}
}

func deduceTrace(board [][]byte, tile point.Point2D) byte {
	var allowed, required openings
	for _, direction := range directions {
		neighbor := tile.Add(direction.offset)
		if !inBounds(board, neighbor) {
			continue
		}

		neighborTile := board[neighbor.Y][neighbor.X]
		if neighborTile == '.' {
			allowed |= direction.outgoing
			continue
		}

		/* at least one match */
		if traces[neighborTile].openings&direction.incoming != 0 {
			allowed |= direction.outgoing
			required |= direction.outgoing
		}
	}

	shape := byte('.')
	for candidate, trace := range traces {
		if trace.openings&allowed != trace.openings || trace.openings&required != required {
			continue
		}

		// place shape only if it is
		if shape != '.' {
			return '.'
		}

		shape = candidate
	}

	return shape
}

func inBounds(board [][]byte, tile point.Point2D) bool {
	return tile.Y >= 0 && tile.Y < len(board) && tile.X >= 0 && tile.X < len(board[tile.Y])
}
