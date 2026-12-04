package day1

import (
	"maps"
	"slices"
	"strconv"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

type itemCount struct {
	id    int
	count int
}

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day1/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	itemMap := make(map[int]*itemCount)
	itemsRaw := buf.ReadLines()
	for _, itemRaw := range itemsRaw {
		if itemRaw == "" {
			continue
		}

		id, err := strconv.Atoi(itemRaw)
		if err != nil {
			panic(err)
		}

		if _, ok := itemMap[id]; !ok {
			itemMap[id] = &itemCount{id: id}
			continue
		}

		itemMap[id].count++
	}

	itemCounts := slices.Collect(maps.Values(itemMap))
	slices.SortFunc(itemCounts, func(a, b *itemCount) int {
		if a.count < b.count {
			return -1
		}

		if a.count > b.count {
			return 1
		}

		return 0
	})

	result1 := 1
	mostCommon := itemCounts[len(itemCounts)-3:]
	for _, item := range mostCommon {
		result1 *= item.id
	}

	result2 := 1
	leastCommon := itemCounts[:3]
	for _, item := range leastCommon {
		result2 *= item.id
	}

	return [2]any{result1, result2}, nil
}
