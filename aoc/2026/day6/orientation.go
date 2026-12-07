package day6

import (
	"github.com/Thaaaii/aoc-go/pkg/datastructures/point"
)

type targetAnchor struct {
	id   int
	want point.Point2D
}

var anchors = [...]targetAnchor{
	{id: 1, want: point.Point2D{X: 47, Y: 30}},
	{id: 2, want: point.Point2D{X: 29, Y: 59}},
	{id: 3, want: point.Point2D{X: 56, Y: 35}},
}

type symmetry [4]int

var latticeSymmetries = [...]symmetry{
	{1, 0, 0, 1},
	{1, 0, 0, -1},
	{-1, 0, 0, 1},
	{-1, 0, 0, -1},
	{0, 1, 1, 0},
	{0, 1, -1, 0},
	{0, -1, 1, 0},
	{0, -1, -1, 0},
}

func (s symmetry) apply(p point.Point2D) point.Point2D {
	return point.Point2D{
		X: s[0]*p.X + s[1]*p.Y,
		Y: s[2]*p.X + s[3]*p.Y,
	}
}
