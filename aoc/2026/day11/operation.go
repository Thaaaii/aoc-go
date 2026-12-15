package day11

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type operation struct {
	left  string
	right string
	op    string
	cond  *condition
}

type condition struct {
	right string
	op    string
}

func parseOperations(lines []string) []operation {
	operations := make([]operation, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "= ")
		parts = strings.Split(parts[1], " if ")
		opRaw := strings.Split(parts[0], " ")
		var cond *condition
		if len(parts) == 2 {
			conditionParts := strings.Split(parts[1], " ")
			cond = &condition{
				right: conditionParts[2],
				op:    conditionParts[1],
			}
		}

		operations = append(operations, operation{
			left:  opRaw[0],
			right: opRaw[2],
			op:    opRaw[1],
			cond:  cond,
		})
	}

	return operations
}

func itemToLocation(itemID int, operations []operation) (int, error) {
	accumulator := itemID
	for _, op := range operations {
		left, err := strconv.Atoi(op.left)
		if err != nil {
			if op.left != "acc" {
				return 0, err
			}

			left = accumulator
		}

		right, err := strconv.Atoi(op.right)
		if err != nil {
			if op.right != "acc" {
				return 0, err
			}

			right = accumulator
		}

		if op.cond != nil {
			condRight, err := strconv.Atoi(op.cond.right)
			if err != nil {
				if op.cond.right != "acc" {
					return 0, err
				}

				condRight = accumulator
			}

			switch op.cond.op {
			case ">":
				if accumulator <= condRight {
					continue
				}
			case "<":
				if accumulator >= condRight {
					continue
				}
			default:
				return 0, fmt.Errorf("operation is not allowed %s", op.cond.op)
			}

		}

		switch op.op {
		case "+":
			accumulator = left + right
		case "-":
			accumulator = left - right
		default:
			return 0, fmt.Errorf("operation is not allowed %s", op.op)
		}
	}

	return accumulator, nil
}

type accRange struct {
	low, high int
}

func locationsForItem(i int, outputs []accRange, operations []operation) (int, error) {
	// base case: starting point, add all possible starts from range
	if i < 0 {
		var total int
		for _, r := range outputs {
			total += r.high - r.low + 1
		}

		return total, nil
	}

	// nothing possible anymore
	if len(outputs) == 0 {
		return 0, nil
	}

	op := operations[i]
	var operand string
	switch op.op {
	case "+":
		operand = op.right
	case "-":
		operand = op.left
	default:
		return 0, fmt.Errorf("unknown operation %q", op.op)
	}

	x, err := strconv.Atoi(operand)
	if err != nil {
		return 0, err
	}

	var threshold int
	if op.cond != nil {
		threshold, err = strconv.Atoi(op.cond.right)
		if err != nil {
			return 0, err
		}
	}

	previous := make([]accRange, 0, len(outputs))
	for _, out := range outputs {
		taken := accRange{low: out.low - x, high: out.high - x}
		if op.op == "-" {
			// Subtraction flips the order of the endpoints.
			taken = accRange{low: x - out.high, high: x - out.low}
		}

		if op.cond == nil {
			previous = append(previous, taken)
			continue
		}

		skipped := out
		switch op.cond.op {
		case "<":
			taken.high = min(taken.high, threshold-1)
			skipped.low = max(skipped.low, threshold)
		case ">":
			taken.low = max(taken.low, threshold+1)
			skipped.high = min(skipped.high, threshold)
		default:
			return 0, fmt.Errorf("unknown comparison %q", op.cond.op)
		}

		if taken.low <= taken.high {
			previous = append(previous, taken)
		}
		if skipped.low <= skipped.high {
			previous = append(previous, skipped)
		}
	}

	return locationsForItem(i-1, mergeRanges(previous), operations)
}

func mergeRanges(ranges []accRange) []accRange {
	slices.SortFunc(ranges, func(a, b accRange) int {
		return cmp.Compare(a.low, b.low)
	})

	merged := ranges[:0]
	for _, r := range ranges {
		if len(merged) > 0 {
			last := &merged[len(merged)-1]
			if r.low <= last.high || r.low-1 == last.high {
				last.high = max(last.high, r.high)
				continue
			}
		}

		merged = append(merged, r)
	}

	return merged
}
