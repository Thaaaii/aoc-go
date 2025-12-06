package datastructures

type Matrix[T any] struct {
	width  int
	height int
	matrix []T
}

func New[T any](width, height int) Matrix[T] {
	matrix := make([]T, width*height)

	return Matrix[T]{
		width:  width,
		height: height,
		matrix: matrix,
	}
}

func (m Matrix[T]) At(col, row int) T {
	return m.matrix[row*m.width+col]
}

func (m Matrix[T]) SetAt(col, row int, value T) {
	m.matrix[row*m.width+col] = value
}

func (m Matrix[T]) Width() int {
	return m.width
}

func (m Matrix[T]) Height() int {
	return m.height
}

func (m Matrix[T]) Size() int {
	return m.width * m.height
}
