package aoc2026

import (
	"fmt"

	"github.com/Thaaaii/aoc-go/aoc/2026/day1"
	"github.com/Thaaaii/aoc-go/aoc/2026/day10"
	"github.com/Thaaaii/aoc-go/aoc/2026/day11"
	"github.com/Thaaaii/aoc-go/aoc/2026/day2"
	"github.com/Thaaaii/aoc-go/aoc/2026/day3"
	"github.com/Thaaaii/aoc-go/aoc/2026/day4"
	"github.com/Thaaaii/aoc-go/aoc/2026/day5"
	"github.com/Thaaaii/aoc-go/aoc/2026/day6"
	"github.com/Thaaaii/aoc-go/aoc/2026/day7"
	"github.com/Thaaaii/aoc-go/aoc/2026/day8"
	"github.com/Thaaaii/aoc-go/aoc/2026/day9"
	"github.com/Thaaaii/aoc-go/pkg/solution"
)

type chooser struct {
	year      int
	solutions map[int]solution.SolutionFunc
}

func NewChooser() solution.Days {
	return &chooser{
		year: 2026,
		solutions: map[int]solution.SolutionFunc{
			1:  day1.Solution,
			2:  day2.Solution,
			3:  day3.Solution,
			4:  day4.Solution,
			5:  day5.Solution,
			6:  day6.Solution,
			7:  day7.Solution,
			8:  day8.Solution,
			9:  day9.Solution,
			10: day10.Solution,
			11: day11.Solution,
		},
	}
}

func (c *chooser) GetSolution(day int) ([2]any, error) {
	if sol, ok := c.solutions[day]; ok {
		return sol()
	}

	return [2]any{}, fmt.Errorf("solution for year %d and day %d does not exist", c.year, day)
}

func (c *chooser) Year() int {
	return c.year
}
