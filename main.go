package main

import (
	"flag"
	"fmt"
	"time"

	aoc2025 "github.com/Thaaaii/aoc-go/2025"
	aoc2026 "github.com/Thaaaii/aoc-go/2026"
)

var YearChooser = map[int]func(int) [2]any{
	2025: aoc2025.GetSolution,
	2026: aoc2026.GetSolution,
}

func main() {
	year := flag.Int("year", 2015, "year")
	day := flag.Int("day", 1, "day")
	flag.Parse()

	aoc, ok := YearChooser[*year]
	if !ok {
		fmt.Printf("solutions for year %d do not exist\n", *year)
		return
	}

	now := time.Now()
	result := aoc(*day)
	fmt.Println("Execution time: ", time.Since(now))
	fmt.Println(result)
}
