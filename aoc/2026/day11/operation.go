package day11

import (
	"fmt"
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
	left  string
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
				left:  conditionParts[0],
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
			condLeft, err := strconv.Atoi(op.cond.left)
			if err != nil {
				if op.cond.left != "acc" {
					return 0, err
				}

				condLeft = accumulator
			}

			condRight, err := strconv.Atoi(op.cond.right)
			if err != nil {
				if op.cond.right != "acc" {
					return 0, err
				}

				condRight = accumulator
			}

			switch op.cond.op {
			case ">":
				if condLeft <= condRight {
					continue
				}
			case "<":
				if condLeft >= condRight {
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
