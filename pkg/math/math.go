package math

import "golang.org/x/exp/constraints"

func Abs[T constraints.Signed | constraints.Float](num T) T {
	if num < 0 {
		return -num
	}

	return num
}
