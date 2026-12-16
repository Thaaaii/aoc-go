package day9

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/datastructures/coordinate"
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

func repairBoard(board [][]byte) bool {
	damagedTraces := queue.New[coordinate.Point2D]()
	for row, tiles := range board {
		for col, tile := range tiles {
			if tile == '.' {
				damagedTraces.Enqueue(coordinate.Point2D{X: col, Y: row})
			}
		}
	}

	for !damagedTraces.Empty() {
		tile := damagedTraces.Dequeue()
		if board[tile.Y][tile.X] != '.' {
			continue
		}

		candidates := fittingTraces(board, tile)
		if len(candidates) == 0 {
			return false
		}

		if len(candidates) > 1 {
			continue
		}

		board[tile.Y][tile.X] = candidates[0]
		for _, direction := range directions {
			neighbor := tile.Add(direction.offset)
			if inBounds(board, neighbor) && board[neighbor.Y][neighbor.X] == '.' {
				damagedTraces.Enqueue(neighbor)
			}
		}
	}

	return true
}

func fittingTraces(board [][]byte, tile coordinate.Point2D) []byte {
	var allowed, required openings
	for _, direction := range directions {
		neighbor := tile.Add(direction.offset)
		if !inBounds(board, neighbor) {
			continue
		}

		neighborTile := board[neighbor.Y][neighbor.X]
		if neighborTile == '.' {
			allowed |= direction.outgoing
		} else if traces[neighborTile].openings&direction.incoming != 0 {
			allowed |= direction.outgoing
			required |= direction.outgoing
		}
	}

	var candidates []byte
	for candidate, trace := range traces {
		if trace.openings&allowed != trace.openings || trace.openings&required != required {
			continue
		}

		candidates = append(candidates, candidate)
	}

	return candidates
}

func completeBoard(board [][]byte) [][]byte {
	if !canConnect(board) {
		return nil
	}

	var next coordinate.Point2D
	var choices []byte
	for row, tiles := range board {
		for col, tile := range tiles {
			// already placed
			if tile != '.' {
				continue
			}

			position := coordinate.Point2D{X: col, Y: row}
			candidates := fittingTraces(board, position)
			if len(candidates) == 0 {
				return nil
			}

			// choose tile with fewest placeable options
			if len(choices) == 0 || len(candidates) < len(choices) {
				next, choices = position, candidates
			}
		}
	}

	if choices == nil {
		return board
	}

	// backtracking
	for _, shape := range choices {
		branch := make([][]byte, len(board))
		for row, tiles := range board {
			branch[row] = slices.Clone(tiles)
		}

		branch[next.Y][next.X] = shape
		if repairBoard(branch) {
			if solved := completeBoard(branch); solved != nil {
				return solved
			}
		}
	}

	return nil
}

// canConnect checks whether every trace can still belong to one circuit.
// Verifies if the board is still resolvable.
func canConnect(board [][]byte) bool {
	var start coordinate.Point2D
	total := 0
	for row, tiles := range board {
		for col, tile := range tiles {
			if tile != '#' {
				start = coordinate.Point2D{X: col, Y: row}
				total++
			}
		}
	}

	if total == 0 {
		return false
	}

	width := len(board[0])
	visited := make([]bool, width*len(board))
	visited[start.Y*width+start.X] = true
	reachable := []coordinate.Point2D{start}
	for i := 0; i < len(reachable); i++ {
		position := reachable[i]
		currentTile := board[position.Y][position.X]
		connected := 0
		for _, direction := range directions {
			// skip not matching openings of current tile
			if currentTile != '.' && traces[currentTile].openings&direction.outgoing == 0 {
				continue
			}

			// skip direciton that leads out of bounds
			neighbor := position.Add(direction.offset)
			if !inBounds(board, neighbor) {
				continue
			}

			// skip direction that does not match the opening of the neighbor to the current tile
			other := board[neighbor.Y][neighbor.X]
			if other != '.' && traces[other].openings&direction.incoming == 0 {
				continue
			}

			// includes broken traces and traces that are connected
			connected++
			index := neighbor.Y*width + neighbor.X
			if !visited[index] {
				visited[index] = true
				reachable = append(reachable, neighbor)
			}
		}

		// every tile needs one incoming and one outgoing trace to close the loop
		if connected < 2 {
			return false
		}
	}

	return len(reachable) == total
}

func inBounds(board [][]byte, tile coordinate.Point2D) bool {
	return tile.Y >= 0 && tile.Y < len(board) && tile.X >= 0 && tile.X < len(board[tile.Y])
}
