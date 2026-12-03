package aoc2026

import (
	"fmt"

	"github.com/Thaaaii/aoc-go/aoc/2026/day1"
	"github.com/Thaaaii/aoc-go/aoc/2026/day2"
)

var dayChooser = map[int]func() [2]any{
	1: day1.Solution,
	2: day2.Solution,
}

func GetSolution(day int) [2]any {
	if sol, ok := dayChooser[day]; ok {
		return sol()
	}

	panic(fmt.Errorf("no solution for day %d found in map", day))
}
