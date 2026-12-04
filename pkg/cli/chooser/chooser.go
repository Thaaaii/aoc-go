package chooser

import (
	"fmt"

	"github.com/Thaaaii/aoc-go/pkg/solution"
)

type Year struct {
	yearChooser map[int]solution.Days
}

func NewYearChooser(days ...solution.Days) *Year {
	years := make(map[int]solution.Days, len(days))
	for _, day := range days {
		years[day.Year()] = day
	}

	return &Year{
		yearChooser: years,
	}
}

func (c *Year) GetDaysForYear(year int) (solution.Days, error) {
	days, ok := c.yearChooser[year]
	if !ok {
		return nil, fmt.Errorf("solutions for year %d do not exist\n")
	}

	return days, nil
}
