package day9

import "github.com/Thaaaii/aoc-go/pkg/datastructures/coordinate"

type openings uint8

const (
	up openings = 1 << iota
	down
	left
	right
)

type direction struct {
	offset   coordinate.Point2D
	outgoing openings
	incoming openings
}

var directions = [...]direction{
	{offset: coordinate.Point2D{Y: -1}, outgoing: up, incoming: down},
	{offset: coordinate.Point2D{Y: 1}, outgoing: down, incoming: up},
	{offset: coordinate.Point2D{X: -1}, outgoing: left, incoming: right},
	{offset: coordinate.Point2D{X: 1}, outgoing: right, incoming: left},
}

type trace struct {
	openings openings
	baseTime int
}

var traces = map[byte]trace{
	'|': {openings: up | down, baseTime: 2},
	'-': {openings: left | right, baseTime: 3},
	'F': {openings: down | right, baseTime: 5},
	'7': {openings: down | left, baseTime: 7},
	'L': {openings: up | right, baseTime: 11},
	'J': {openings: up | left, baseTime: 13},
}
