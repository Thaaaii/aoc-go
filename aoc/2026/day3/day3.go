package day3

import (
	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day3/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	grid := buf.ReadLines()
	result1 := solutionGridAlligned(grid)
	result2 := solutionRotated(grid)

	return [2]any{result1, result2}, nil
}

func solutionGridAlligned(grid []string) int {
	result := 0
	for y, row := range grid {
		for x, char := range row {
			if char != '#' {
				continue
			}

			currentPosition := position{x, y}
			candidates := findPotentialHorizontalRightTrees(currentPosition, row)
			if len(candidates) == 0 {
				continue
			}

			for _, candidate := range candidates {
				if hasValidAllignedSquare(currentPosition, candidate, grid) {
					result++
				}
			}
		}
	}

	return result
}

func solutionRotated(grid []string) int {
	result := 0
	treePositions := make([]position, 0, 100)

	// Get all the tree positions on the map.
	for y, row := range grid {
		for x, char := range row {
			if char == '#' {
				treePositions = append(treePositions, position{x, y})
			}
		}
	}

	// Invariant: we iterate through the map from top-down, left-right.
	// Useful property to avoid double counting.
	width := len(grid[0])
	height := len(grid)
	for i := range treePositions {
		for j := i + 1; j < len(treePositions); j++ {
			currentTree := treePositions[i]
			oppositeTree := treePositions[j]

			// Calculate direction vector of two opposite points.
			dx := oppositeTree.x - currentTree.x
			dy := oppositeTree.y - currentTree.y

			// Position of corner can only take integer values as coordinates in the grid.
			if (currentTree.x+oppositeTree.x-dy)%2 != 0 ||
				(currentTree.y+oppositeTree.y+dx)%2 != 0 {
				continue
			}

			// Perpendicular vector counterclockwise is (-dy, dx), clockwise it is (dy, -dx).
			// Calculate missing positions B (counterclockwise) and D (clockwise) from midpoint with half of the new directions.
			posB := position{(currentTree.x + oppositeTree.x - dy) / 2, (currentTree.y + oppositeTree.y + dx) / 2}
			posD := position{(currentTree.x + oppositeTree.x + dy) / 2, (currentTree.y + oppositeTree.y - dx) / 2}

			// bounds check + calculated corners can not be the top most corner
			if posB.x < 0 || posB.x >= width || posB.y < currentTree.y || posB.y >= height ||
				posD.x < 0 || posD.x >= width || posD.y < currentTree.y || posD.y >= height {
				continue
			}

			// If two corners share the same y coordinate, only keep the diagonal starting
			// at the leftmost one so that grid-aligned squares are counted once.
			if (posB.y == currentTree.y && posB.x < currentTree.x) ||
				(posD.y == currentTree.y && posD.x < currentTree.x) {
				continue
			}

			if grid[posB.y][posB.x] == '#' && grid[posD.y][posD.x] == '#' {
				result++
			}
		}
	}

	return result
}

type position struct {
	x, y int
}

// findPotentialHorizontalRightTrees finds positions horizontal to the right
func findPotentialHorizontalRightTrees(start position, row string) []position {
	treePositions := make([]position, 0, len(row)-start.x)
	for posX := start.x + 1; posX < len(row); posX++ {
		if row[posX] == '#' {
			treePositions = append(treePositions, position{posX, start.y})
		}
	}

	return treePositions
}

func hasValidAllignedSquare(first position, second position, grid []string) bool {
	side := second.x - first.x
	width := len(grid[0])
	height := len(grid)
	xRight := first.x + side
	yDown := first.y + side

	if yDown >= height || xRight >= width {
		return false
	}

	if grid[first.y][xRight] != '#' || grid[yDown][first.x] != '#' || grid[yDown][xRight] != '#' {
		return false
	}

	return true
}
