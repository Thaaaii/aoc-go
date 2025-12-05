package day1

import (
	"strconv"

	"github.com/Thaaaii/aoc-go/util/file"
)

func Solution() [2]any {
	buf, err := file.NewBuffer("2025/day1/input.txt")
	if err != nil {
		panic(err)
	}

	lines := buf.ReadLines()
	operations := parseOperations(lines)
	result1 := solution1(operations)
	result2 := solution2(operations)

	return [2]any{result1, result2}
}

type operation struct {
	direction byte
	distance  int
}

func parseOperations(lines []string) []operation {
	ops := make([]operation, 0, len(lines))
	for _, line := range lines {
		direction := line[0]
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}

		ops = append(ops, operation{direction: direction, distance: distance})
	}

	return ops
}

func solution1(ops []operation) int {
	position := 50
	result := 0
	for _, op := range ops {
		switch op.direction {
		case 'L':
			position = (position - op.distance) % 100
			if position < 0 {
				// Modulo operator can return negative numbers, so add the value on top to be positive
				position = position + 100
			}
		case 'R':
			position = (position + op.distance) % 100
		}

		if position == 0 {
			result++
		}
	}

	return result
}

func solution2(ops []operation) int {
	position := 50
	result := 0
	for _, op := range ops {
		// introduced to indicate how much distance is needed for a click
		nextClick := 100
		switch op.direction {
		case 'L':
			if position != 0 {
				nextClick = position
			}

			position = (position - op.distance) % 100
			if position < 0 {
				// Modulo operator can return negative numbers, so add the value on top to be positive
				position = position + 100
			}
		case 'R':
			if position != 0 {
				nextClick -= position
			}
			position = (position + op.distance) % 100
		}

		if op.distance >= nextClick {
			// 1 click plus all clicks that follow after from the leftover distance
			result += 1 + (op.distance-nextClick)/100
		}
	}

	return result
}
