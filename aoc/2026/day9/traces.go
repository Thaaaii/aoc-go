package day9

import "github.com/Thaaaii/aoc-go/pkg/datastructures/point"

type openings uint8

const (
	up openings = 1 << iota
	down
	left
	right
)

type direction struct {
	offset   point.Point2D
	outgoing openings
	incoming openings
}

var directions = [...]direction{
	{offset: point.Point2D{Y: -1}, outgoing: up, incoming: down},
	{offset: point.Point2D{Y: 1}, outgoing: down, incoming: up},
	{offset: point.Point2D{X: -1}, outgoing: left, incoming: right},
	{offset: point.Point2D{X: 1}, outgoing: right, incoming: left},
}

type trace struct {
	openings openings
	baseTime int64
}

var traces = map[byte]trace{
	'|': {openings: up | down, baseTime: 2},
	'-': {openings: left | right, baseTime: 3},
	'F': {openings: down | right, baseTime: 5},
	'7': {openings: down | left, baseTime: 7},
	'L': {openings: up | right, baseTime: 11},
	'J': {openings: up | left, baseTime: 13},
}
