package coordinate

type Point2D struct {
	X int
	Y int
}

func (p Point2D) Add(q Point2D) Point2D {
	return Point2D{X: p.X + q.X, Y: p.Y + q.Y}
}

func (p Point2D) Half() Point2D {
	return Point2D{X: p.X / 2, Y: p.Y / 2}
}

func (p Point2D) Direction(q Point2D) Point2D {
	return Point2D{X: q.X - p.X, Y: q.Y - p.Y}
}
