package day6

import (
	"github.com/Thaaaii/aoc-go/pkg/datastructures/coordinate"
)

type targetAnchor struct {
	id   int
	want coordinate.Point2D
}

var anchors = [...]targetAnchor{
	{id: 1, want: coordinate.Point2D{X: 47, Y: 30}},
	{id: 2, want: coordinate.Point2D{X: 29, Y: 59}},
	{id: 3, want: coordinate.Point2D{X: 56, Y: 35}},
}

type symmetry [4]int

// rotation, reflection operations
var latticeSymmetries = [...]symmetry{
	{1, 0, 0, 1},   // identity (x, y)
	{0, -1, 1, 0},  // rotate 90° counter-clockwise (-y, x)
	{-1, 0, 0, -1}, // rotate 180° (-x, -y)
	{0, 1, -1, 0},  // rotate 270° counter-clockwise (y, -x)
	{1, 0, 0, -1},  // reflect across x-axis (x, -y)
	{-1, 0, 0, 1},  // reflect across y-axis (-x, y)
	{0, 1, 1, 0},   // reflect across y = x (y, x)
	{0, -1, -1, 0}, // reflect across y = -x (-y, -x)
}

func (s symmetry) apply(p coordinate.Point2D) coordinate.Point2D {
	return coordinate.Point2D{
		X: s[0]*p.X + s[1]*p.Y,
		Y: s[2]*p.X + s[3]*p.Y,
	}
}
