package day7

import (
	"fmt"
	"strings"

	"github.com/Thaaaii/aoc-go/util/datastructures"
	"github.com/Thaaaii/aoc-go/util/file"
)

func Solution() [2]any {
	buf, err := file.NewBuffer("2025/day7/input.txt")
	if err != nil {
		panic(err)
	}

	lines := buf.ReadLines()
	width := len(lines[0])
	height := len(lines)
	join := strings.Join(lines, "")
	matrix := datastructures.NewMatrixFrom1DSlice[byte](width, height, []byte(join))
	s := newSolver(matrix)

	result1 := s.solution1()
	s.resetCache()
	result2 := s.solution2()

	return [2]any{result1, result2}
}

type solver struct {
	startX int
	startY int
	matrix datastructures.Matrix[byte]
	cache  map[string]int
}

func newSolver(matrix datastructures.Matrix[byte]) *solver {
	s := &solver{
		matrix: matrix,
		cache:  make(map[string]int),
	}

	s.startX, s.startY = s.findStartingPosition()

	return s
}

func (s *solver) resetCache() {
	s.cache = make(map[string]int)
}

func (s *solver) findStartingPosition() (int, int) {
	x, y := 0, 0
	for idx, char := range s.matrix.Row(0) {
		if char == 'S' {
			x = idx
			break
		}
	}

	return x, y
}

func (s *solver) solution1() int {
	return s.startBeam1(s.startX, s.startY)
}

// Counts how many times the beam got split up (does not count for multiple beams hitting the same splitter)
func (s *solver) startBeam1(x, y int) int {
	for s.matrix.InBounds(x, y) {
		if s.matrix.At(x, y) == '^' {
			key := getKey(x, y)
			if _, ok := s.cache[key]; ok {
				return 0
			}

			partialSolution := 1 + s.startBeam1(x-1, y) + s.startBeam1(x+1, y)
			s.cache[key] = partialSolution

			return partialSolution
		}

		y++
	}

	return 0
}

func (s *solver) solution2() int {
	return s.startBeam2(s.startX, s.startY)
}

// Counts how many distinct beams will be created
func (s *solver) startBeam2(x, y int) int {
	for s.matrix.InBounds(x, y) {
		if s.matrix.At(x, y) == '^' {
			key := getKey(x, y)
			if val, ok := s.cache[key]; ok {
				return val
			}

			partialSolution := s.startBeam2(x-1, y) + s.startBeam2(x+1, y)
			s.cache[key] = partialSolution

			return partialSolution
		}

		y++
	}

	return 1
}

func getKey(x, y int) string {
	return fmt.Sprintf("%d-%d", x, y)
}
