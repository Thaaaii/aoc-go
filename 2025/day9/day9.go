package day9

import (
	math2 "math"
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/util/file"
	"github.com/Thaaaii/aoc-go/util/math"
)

func Solution() [2]any {
	buf, err := file.NewBuffer("2025/day9/input.txt")
	if err != nil {
		panic(err)
	}

	lines := buf.ReadLines()
	points := parsePoints(lines)

	result1 := solution1(points)
	result2 := solution2(points)

	return [2]any{result1, result2}
}

func parsePoints(lines []string) []point {
	points := make([]point, 0, len(lines))
	for _, line := range lines {
		values := strings.Split(line, ",")
		x, err := strconv.ParseInt(values[0], 10, 32)
		if err != nil {
			panic(err)
		}

		y, err := strconv.ParseInt(values[1], 10, 32)
		if err != nil {
			panic(err)
		}

		points = append(points, point{int(x), int(y)})
	}

	return points
}

type point struct {
	x, y int
}

func spanArea(p1, p2 point) int {
	return math.Abs((p1.x - p2.x + 1) * (p1.y - p2.y + 1))
}

func solution1(points []point) int {
	maximum := math2.MinInt
	for p1 := 0; p1 < len(points); p1++ {
		for p2 := 0; p2 < len(points); p2++ {
			maximum = max(maximum, spanArea(points[p1], points[p2]))
		}
	}

	return maximum
}

func solution2(points []point) int {
	return 0
}
