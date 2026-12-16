package day10

import (
	"bytes"

	"github.com/Thaaaii/aoc-go/pkg/datastructures/coordinate"
	"github.com/Thaaaii/aoc-go/pkg/file"
)

var directions = [...]coordinate.Point2D{
	{X: -1},
	{X: 1},
	{Y: -1},
	{Y: 1},
}

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day10/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	raw := buf.Bytes()
	mazes := bytes.Split(raw, []byte("\n\n"))
	result1 := 1
	for _, rawMaze := range mazes {
		maze := bytes.Split(rawMaze, []byte("\n"))
		start := make([]coordinate.Point2D, 0)
		for y, row := range maze {
			for x, col := range row {
				if col == '@' {
					start = append(start, coordinate.Point2D{X: x, Y: y})
				}
			}
		}

		mazeResult := 0
		for _, robot := range start {
			visited := make(map[coordinate.Point2D]struct{})
			visited[robot] = struct{}{}
			mazeResult += findShelter(maze, robot, 0, visited)
		}

		result1 *= mazeResult
	}

	return [2]any{result1}, nil
}

func findShelter(maze [][]byte, p coordinate.Point2D, depth int, visited map[coordinate.Point2D]struct{}) int {
	if !inBounds(maze, p) {
		return -1
	}

	if maze[p.Y][p.X] == '#' {
		return -1
	}

	if maze[p.Y][p.X] == 'S' {
		return depth
	}

	for _, direction := range directions {
		walkTo := p.Add(direction)
		if _, ok := visited[walkTo]; ok {
			continue
		}

		visited[walkTo] = struct{}{}
		distance := findShelter(maze, walkTo, depth+1, visited)
		if distance != -1 {
			return distance
		}
	}

	return -1
}

func inBounds(maze [][]byte, p coordinate.Point2D) bool {
	return p.Y >= 0 && p.Y < len(maze) && p.X >= 0 && p.X < len(maze[p.Y])
}
