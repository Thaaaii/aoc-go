package combinatoric

import "slices"

// VariationsWithRepetition creates all possible combinations where repetition is allowed.
// It creates all combinations with sizes 0 up to maxSize for the given slice s.
func VariationsWithRepetition[T any](s []T, maxSize int) [][]T {
	if maxSize < 0 {
		return nil
	}

	result := make([][]T, 0)
	current := make([]T, 0, maxSize)

	var generate func()
	generate = func() {
		result = append(result, slices.Clone(current))
		if len(current) == maxSize {
			return
		}

		for _, item := range s {
			current = append(current, item)
			generate()
			current = current[:len(current)-1]
		}
	}

	generate()

	return result
}
