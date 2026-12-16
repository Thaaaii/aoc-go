package day6

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/datastructures/coordinate"
	"github.com/Thaaaii/aoc-go/pkg/math"
)

// directions go clockwise: east, south, west, north.
var directions = [...]coordinate.Point2D{
	{X: 1},
	{Y: 1},
	{X: -1},
	{Y: -1},
}

func parseGraph(lines []string) (map[int][]int, error) {
	type edge struct {
		a, b int
	}

	graph := make(map[int][]int)
	seenEdges := make(map[edge]struct{})
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			return nil, fmt.Errorf("invalid instruction %s", line)
		}

		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("invalid instruction %s", line)
		}

		from, err := strconv.Atoi(strings.TrimSpace(left))
		if err != nil {
			return nil, err
		}

		for _, raw := range strings.Split(right, ",") {
			to, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil {
				return nil, err
			}

			a, b := from, to
			if a > b {
				a, b = b, a
			}

			e := edge{a: a, b: b}
			if _, exists := seenEdges[e]; exists {
				continue
			}
			seenEdges[e] = struct{}{}

			graph[from] = append(graph[from], to)
			graph[to] = append(graph[to], from)
		}
	}

	return graph, nil
}

func layout(graph map[int][]int) (map[int]coordinate.Point2D, error) {
	positions := make(map[int]coordinate.Point2D, len(graph))
	occupied := make(map[coordinate.Point2D]int, len(graph))
	corner, err := findCorner(graph)
	if err != nil {
		return nil, err
	}

	first := graph[corner][0]
	start := coordinate.Point2D{}
	firstPosition := coordinate.Point2D{X: 1}

	positions[corner] = start
	positions[first] = firstPosition
	occupied[start] = corner
	occupied[firstPosition] = first

	if err := traceBoundary(graph, corner, first, positions, occupied); err != nil {
		return nil, err
	}

	if err := fillInterior(graph, positions, occupied); err != nil {
		return nil, err
	}

	return positions, nil
}

func findCorner(graph map[int][]int) (int, error) {
	for id, neighbours := range graph {
		if len(neighbours) == 2 {
			return id, nil
		}
	}

	return 0, fmt.Errorf("no corner found")
}

func traceBoundary(
	graph map[int][]int,
	corner, first int,
	positions map[int]coordinate.Point2D,
	occupied map[coordinate.Point2D]int,
) error {
	previous, current := corner, first
	direction := 0

	for {
		next, err := nextBoundaryLight(graph, current, previous)
		if err != nil {
			return err
		}

		if next == corner {
			return nil
		}

		if _, exists := positions[next]; exists {
			return fmt.Errorf("boundary reached light %d twice", next)
		}

		position := positions[current].Add(directions[direction])
		if other, exists := occupied[position]; exists {
			return fmt.Errorf("lights %d and %d have the same position", other, next)
		}

		positions[next] = position
		occupied[position] = next

		// At a corner the boundary turns clockwise; along an edge it keeps going in the same direction.
		if len(graph[next]) == 2 {
			direction = (direction + 1) % len(directions)
		}

		previous, current = current, next
	}
}

func nextBoundaryLight(graph map[int][]int, current, previous int) (int, error) {
	next := -1
	for _, candidate := range graph[current] {
		if candidate == previous || len(graph[candidate]) > 3 {
			continue
		}
		if next != -1 {
			return 0, fmt.Errorf("light %d has an ambiguous boundary", current)
		}
		next = candidate
	}

	if next == -1 {
		return 0, fmt.Errorf("boundary ended at light %d", current)
	}

	return next, nil
}

func fillInterior(
	graph map[int][]int,
	positions map[int]coordinate.Point2D,
	occupied map[coordinate.Point2D]int,
) error {
	for len(positions) < len(graph) {
		progress := false
		for id := range graph {
			if _, placed := positions[id]; placed {
				continue
			}

			candidates := fittingPositions(graph, id, positions, occupied)

			// skip multiple candidates for now because of ambiguity
			if len(candidates) != 1 {
				continue
			}

			positions[id] = candidates[0]
			occupied[candidates[0]] = id
			progress = true
		}

		if !progress {
			return fmt.Errorf("could not place %d lights", len(graph)-len(positions))
		}
	}

	return nil
}

func fittingPositions(
	graph map[int][]int,
	id int,
	positions map[int]coordinate.Point2D,
	occupied map[coordinate.Point2D]int,
) []coordinate.Point2D {
	assigned := make([]coordinate.Point2D, 0, 4)
	for _, neighbour := range graph[id] {
		if position, placed := positions[neighbour]; placed {
			assigned = append(assigned, position)
		}
	}

	// One placed neighbour leaves three possible positions.
	// Two placed neighbours are enough informations to infer the position.
	if len(assigned) < 2 {
		return nil
	}

	candidates := make([]coordinate.Point2D, 0, 4)
	for _, direction := range directions {
		candidate := assigned[0].Add(direction)
		if _, taken := occupied[candidate]; taken {
			continue
		}

		fits := true
		for _, position := range assigned {
			distance := math.Abs(candidate.X-position.X) + math.Abs(candidate.Y-position.Y)
			if distance != 1 {
				fits = false
				break
			}
		}

		if fits {
			candidates = append(candidates, candidate)
		}
	}

	return candidates
}
