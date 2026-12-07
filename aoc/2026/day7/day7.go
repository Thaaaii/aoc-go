package day7

import (
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day7/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	lines := buf.ReadLines()
	locations, err := parseLocations(lines)
	if err != nil {
		return [2]any{}, err
	}

	loc1 := locations["SHOVEL"].coordinates()
	result1 := strings.Join([]string{strconv.Itoa(loc1.X), strconv.Itoa(loc1.Y)}, ",")

	loc2 := locations["X"].coordinates()
	result2 := strings.Join([]string{strconv.Itoa(loc2.X), strconv.Itoa(loc2.Y)}, ",")

	return [2]any{result1, result2}, nil
}

func parseLocations(lines []string) (map[string]location, error) {
	locations := make(map[string]location)
	for _, line := range lines {
		switch {
		case strings.Contains(line, "at"):
			parts := strings.Split(line, " is at ")
			subject := parts[0]
			coordRaw := strings.Split(parts[1], ",")
			x, err := strconv.Atoi(coordRaw[0])
			if err != nil {
				return nil, err
			}

			y, err := strconv.Atoi(coordRaw[1])
			if err != nil {
				return nil, err
			}

			locations[subject] = newAt(x, y)
		case strings.Contains(line, "from"):
			parts := strings.Split(line, " is ")
			subject := parts[0]
			parts = strings.Split(parts[1], " ")
			coordRaw := strings.Split(parts[0], ",")
			relativeFrom := parts[2]
			x, err := strconv.Atoi(coordRaw[0])
			if err != nil {
				return nil, err
			}

			y, err := strconv.Atoi(coordRaw[1])
			if err != nil {
				return nil, err
			}

			locations[subject] = newFrom(x, y, relativeFrom, locations)
		case strings.Contains(line, "between"):
			parts := strings.Split(line, " is between ")
			subject := parts[0]
			parts = strings.Split(parts[1], " and ")
			locations[subject] = newBetween(parts[0], parts[1], locations)
		}
	}

	return locations, nil
}
