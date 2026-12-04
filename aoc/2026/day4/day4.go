package day4

import (
	"math"
	"slices"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day4/input.txt")
	if err != nil {
		return [2]any{}, nil
	}

	barcodes := buf.ReadLines()

	result1 := 0
	for _, barcode := range barcodes {
		result1 += minOperationsForBarcode(barcode)
	}

	joined := strings.Join(barcodes, "")
	result2 := minOperationsForBarcode(joined)

	return [2]any{result1, result2}, nil
}

func minOperationsForBarcode(barcode string) int {
	availableColors := make(map[rune]struct{})
	for _, color := range barcode {
		if color == '?' {
			continue
		}
		availableColors[color] = struct{}{}
	}

	windowSize := len(availableColors)
	if windowSize == 0 {
		return 1
	}

	for windowSize <= len(barcode) {
		if hasValidSequenceWindow(barcode, windowSize) {
			return windowSize
		}

		windowSize++
	}

	return math.MaxInt
}

func hasValidSequenceWindow(barcode string, windowSize int) bool {
	// Prefill with ?.
	pattern := slices.Repeat([]rune{'?'}, windowSize)
	for slidingWindow := range slices.Chunk([]rune(barcode), windowSize) {
		for i, color := range slidingWindow {
			if color == '?' {
				continue
			}

			// Place known colors into the pattern.
			if pattern[i] == '?' {
				pattern[i] = color
				continue
			}

			if pattern[i] != color {
				return false
			}
		}
	}

	return true
}
