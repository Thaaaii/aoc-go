package day6

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/datastructures/point"
	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day6/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	lines := buf.ReadLines()
	graph, err := parseGraph(lines)
	if err != nil {
		return [2]any{}, err
	}

	positions, err := layout(graph)
	if err != nil {
		return [2]any{}, err
	}

	middle, err := middleLight(positions)
	if err != nil {
		return [2]any{}, err
	}

	oriented, err := orient(positions)
	if err != nil {
		return [2]any{}, err
	}

	light2026, ok := oriented[2026]
	if !ok {
		return [2]any{}, fmt.Errorf("light 2026 not found")
	}

	result2 := strings.Join([]string{strconv.Itoa(light2026.X), strconv.Itoa(light2026.Y)}, ",")

	return [2]any{middle, result2}, nil
}

func middleLight(positions map[int]point.Point2D) (int, error) {
	minX, maxX := 0, 0
	minY, maxY := 0, 0

	for _, position := range positions {
		if position.X < minX {
			minX = position.X
		}
		if position.X > maxX {
			maxX = position.X
		}
		if position.Y < minY {
			minY = position.Y
		}
		if position.Y > maxY {
			maxY = position.Y
		}
	}

	if (maxX-minX)%2 != 0 || (maxY-minY)%2 != 0 {
		return 0, fmt.Errorf("grid has no single middle light")
	}

	middle := point.Point2D{
		X: (minX + maxX) / 2,
		Y: (minY + maxY) / 2,
	}

	for id, position := range positions {
		if position == middle {
			return id, nil
		}
	}

	return 0, fmt.Errorf("no light at the middle position %v", middle)
}

func orient(positions map[int]point.Point2D) (map[int]point.Point2D, error) {
	first := anchors[0]
	for _, s := range latticeSymmetries {
		translation := point.Point2D{
			X: first.want.X - s.apply(positions[first.id]).X,
			Y: first.want.Y - s.apply(positions[first.id]).Y,
		}

		matches := true
		for _, anchor := range anchors {
			got := s.apply(positions[anchor.id]).Add(translation)
			if got != anchor.want {
				matches = false
				break
			}
		}

		if !matches {
			continue
		}

		oriented := make(map[int]point.Point2D, len(positions))
		for id, position := range positions {
			oriented[id] = s.apply(position).Add(translation)
		}

		return oriented, nil
	}

	return nil, fmt.Errorf("no orientation matches the anchors")
}
