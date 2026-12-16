package day8

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day8/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	lines := buf.ReadLines()
	if len(lines) != 3 {
		return [2]any{}, fmt.Errorf("input line count is %d and not 3", len(lines))
	}

	startSequence := []byte(strings.Split(lines[0], ": ")[1])
	passwordStartRaw := strings.Split(lines[1], ": ")[1]
	passwordLengthRaw := strings.Split(lines[2], ": ")[1]

	passwordStart, err := strconv.Atoi(passwordStartRaw)
	if err != nil {
		return [2]any{}, err
	}
	passwordStart-- // 0 index slice access

	passwordLength, err := strconv.Atoi(passwordLengthRaw)
	if err != nil {
		return [2]any{}, err
	}

	result1 := getPassword(passwordStart, passwordLength, startSequence)

	return [2]any{result1}, nil
}
func getPassword(passwordStart, passwordLength int, startSequence []byte) string {
	sequence := make([]byte, 0, passwordStart+passwordLength)
	sequence = append(sequence, startSequence...)

	step := 0
	minLength := passwordLength + passwordStart
	for len(sequence) < minLength {
		stepSequence := slices.Clone(sequence[step : 1+step+step])
		slices.Reverse(stepSequence)
		sequence = append(sequence, stepSequence...)
		step++
	}

	return string(sequence[passwordStart : passwordStart+passwordLength])
}
