package day7

import (
	"github.com/Thaaaii/aoc-go/pkg/datastructures/point"
)

type location interface {
	coordinates() point.Point2D
}

type between struct {
	locations map[string]location
	a         string
	b         string
}

func newBetween(a, b string, locations map[string]location) *between {
	return &between{
		a:         a,
		b:         b,
		locations: locations,
	}
}

func (b *between) coordinates() point.Point2D {
	coordA := b.locations[b.a]
	coordB := b.locations[b.b]
	loc := coordA.coordinates().Add(coordB.coordinates()).Half()

	return loc
}

type at struct {
	loc point.Point2D
}

func newAt(x, y int) *at {
	return &at{
		loc: point.Point2D{X: x, Y: y},
	}
}

func (a *at) coordinates() point.Point2D {
	return a.loc
}

type from struct {
	locations    map[string]location
	direction    point.Point2D
	relativeFrom string
}

func newFrom(x, y int, relativeFrom string, locations map[string]location) *from {
	return &from{
		direction:    point.Point2D{X: x, Y: y},
		locations:    locations,
		relativeFrom: relativeFrom,
	}
}

func (f *from) coordinates() point.Point2D {
	relativeFrom := f.locations[f.relativeFrom]
	return f.direction.Add(relativeFrom.coordinates())
}
