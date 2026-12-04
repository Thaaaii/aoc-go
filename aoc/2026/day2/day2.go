package day2

import (
	"slices"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day2/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	waypoints := buf.Bytes()
	colors := []byte{'r', 'o', 'y', 'g', 'b', 'v'}

	result1 := distance(waypoints, colors)

	// Sort in a greedy way so we can get maximum distance based of the current color.
	// Each number describes the distance to the color red (starting position).
	sortPriority := map[byte]int{
		'r': 6,
		'v': 5,
		'b': 4,
		'g': 3,
		'y': 2,
		'o': 1,
	}

	// Descending sort: r, v, b, g, y, o is the new order
	slices.SortFunc(waypoints, func(a, b byte) int {
		priorityA := sortPriority[a]
		priorityB := sortPriority[b]

		if priorityA < priorityB {
			return 1
		}

		if priorityA > priorityB {
			return -1
		}

		return 0
	})

	result2 := distance(waypoints, colors)

	return [2]any{result1, result2}, nil
}

func distance(waypoints, colors []byte) int {
	result := 0
	position := 0
	for _, point := range waypoints {
		if point == '\n' {
			continue
		}

		distance := 0
		for {
			position = (position + 1) % len(colors)
			distance++
			if colors[position] == point {
				result += distance
				break
			}
		}
	}

	return result
}
