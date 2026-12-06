package day5

import (
	"strconv"
	"strings"

	"github.com/Thaaaii/aoc-go/pkg/combinatoric"
	"github.com/Thaaaii/aoc-go/pkg/file"
)

func Solution() ([2]any, error) {
	buf, err := file.NewBuffer("aoc/2026/day5/input.txt")
	if err != nil {
		return [2]any{}, err
	}

	parts := strings.FieldsFunc(buf.ReadAll(), func(r rune) bool {
		return r == '[' || r == ']'
	})

	opCodes := parts[:0]
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			opCodes = append(opCodes, trimmed)
		}
	}

	operations := make([]operation, 0, len(opCodes))
	for _, op := range opCodes {
		parsedOperation, err := parseOperation(op)
		if err != nil {
			return [2]any{}, err
		}

		operations = append(operations, parsedOperation)
	}

	result1, err := solution1(operations)
	if err != nil {
		return [2]any{}, err
	}

	result2, err := solution2(operations)
	if err != nil {
		return [2]any{}, err
	}

	return [2]any{result1, result2}, nil
}

func solution1(operations []operation) (int, error) {
	combinations := combinatoric.VariationsWithRepetition(operations, 3)
	resultCache := make(map[string]struct{})
	for _, combination := range combinations {
		start := "0"
		for _, op := range combination {
			res, err := op.apply(start)
			if err != nil {
				return 0, err
			}

			start = res
		}

		resultCache[start] = struct{}{}
	}

	result := 0
	for stringResult := range resultCache {
		intResult, err := strconv.Atoi(stringResult)
		if err != nil {
			return 0, err
		}

		result += intResult
	}

	return result, nil
}

func solution2(operations []operation) (int, error) {
	resultCache := make(map[string]struct{})
	if err := dfs("0", operations, resultCache); err != nil {
		return 0, err
	}

	result := 0
	for stringResult := range resultCache {
		intResult, err := strconv.Atoi(stringResult)
		if err != nil {
			return 0, err
		}

		result += intResult
	}

	return result, nil
}

func dfs(value string, operations []operation, results map[string]struct{}) error {
	for _, op := range operations {
		res, err := op.apply(value)
		if err != nil {
			return err
		}

		intRes, err := strconv.Atoi(res)
		if err != nil {
			return err
		}

		if intRes >= 10_000 || res == value {
			continue
		}

		if _, ok := results[res]; ok {
			continue
		}

		results[res] = struct{}{}
		if err = dfs(res, operations, results); err != nil {
			return err
		}
	}

	return nil
}
