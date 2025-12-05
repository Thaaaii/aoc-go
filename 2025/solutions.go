package aoc2025

import (
	"fmt"

	"github.com/Thaaaii/aoc-go/2025/day1"
	"github.com/Thaaaii/aoc-go/2025/day4"
	"github.com/Thaaaii/aoc-go/2025/day5"
)

var dayChooser = map[int]func() [2]any{
	1: day1.Solution,
	2: nil,
	3: nil,
	4: day4.Solution,
	5: day5.Solution,
}

func GetSolution(day int) [2]any {
	if sol, ok := dayChooser[day]; ok {
		return sol()
	}

	panic(fmt.Errorf("no solution for day %d found in map", day))
}
