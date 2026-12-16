package day7

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/datastructures/coordinate"
	"gonum.org/v1/gonum/mat"
)

// equation is one location instruction rewritten as a linear equation:
// A at x,y: 1 * A = (x, y)
// B is x,y from A: 1 * B + (-1) * A = (x, y)
// C between A and B: 2 * C + (-1) * A + (-1) * B = (0, 0)
type equation struct {
	terms map[string]int
	x     int
	y     int
}

func parseEquations(lines []string) ([]equation, error) {
	equations := make([]equation, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		eq, err := parseEquation(line)
		if err != nil {
			return nil, err
		}
		equations = append(equations, eq)
	}

	return equations, nil
}

func parseEquation(line string) (equation, error) {
	parts := strings.SplitN(line, " is ", 2)
	if len(parts) != 2 {
		return equation{}, fmt.Errorf("invalid instruction %q", line)
	}

	subject := strings.TrimSpace(parts[0])
	rest := strings.TrimSpace(parts[1])

	switch {
	case strings.HasPrefix(rest, "at "):
		x, y, err := parseCoordinates(strings.TrimPrefix(rest, "at "))
		if err != nil {
			return equation{}, err
		}
		return equation{
			terms: map[string]int{subject: 1},
			x:     x,
			y:     y,
		}, nil
	case strings.Contains(rest, " from "):
		from := strings.SplitN(rest, " from ", 2)
		dx, dy, err := parseCoordinates(from[0])
		if err != nil {
			return equation{}, err
		}
		base := strings.TrimSpace(from[1])
		return equation{
			terms: map[string]int{
				subject: 1,
				base:    -1,
			},
			x: dx,
			y: dy,
		}, nil
	case strings.HasPrefix(rest, "between "):
		between := strings.SplitN(strings.TrimPrefix(rest, "between "), " and ", 2)
		if len(between) != 2 {
			return equation{}, fmt.Errorf("invalid instruction %q", line)
		}
		return equation{
			terms: map[string]int{
				subject:                       2,
				strings.TrimSpace(between[0]): -1,
				strings.TrimSpace(between[1]): -1,
			},
		}, nil
	}

	return equation{}, fmt.Errorf("invalid instruction %q", line)
}

func parseCoordinates(raw string) (int, int, error) {
	coords := strings.Split(raw, ",")
	if len(coords) != 2 {
		return 0, 0, fmt.Errorf("invalid coordinates %q", raw)
	}

	x, err := strconv.Atoi(strings.TrimSpace(coords[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid x coordinate %q: %w", coords[0], err)
	}
	y, err := strconv.Atoi(strings.TrimSpace(coords[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid y coordinate %q: %w", coords[1], err)
	}

	return x, y, nil
}

func solveEquations(equations []equation, target string) (coordinate.Point2D, error) {
	indexes := make(map[string]int)
	for _, eq := range equations {
		for name := range eq.terms {
			if _, ok := indexes[name]; !ok {
				indexes[name] = len(indexes)
			}
		}
	}

	targetIndex, ok := indexes[target]
	if !ok {
		return coordinate.Point2D{}, fmt.Errorf("location %q not found", target)
	}

	rows := len(equations)
	cols := len(indexes)

	coefficients := mat.NewDense(rows, cols, nil)
	rhs := mat.NewDense(rows, 2, nil)
	for row, eq := range equations {
		for name, coefficient := range eq.terms {
			coefficients.Set(row, indexes[name], float64(coefficient))
		}
		rhs.Set(row, 0, float64(eq.x))
		rhs.Set(row, 1, float64(eq.y))
	}

	var solution mat.Dense
	if err := solution.Solve(coefficients, rhs); err != nil {
		return coordinate.Point2D{}, fmt.Errorf("solve location equations: %w", err)
	}

	return coordinate.Point2D{
		X: int(math.Round(solution.At(targetIndex, 0))),
		Y: int(math.Round(solution.At(targetIndex, 1))),
	}, nil
}
