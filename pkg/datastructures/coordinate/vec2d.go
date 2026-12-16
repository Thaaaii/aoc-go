package coordinate

type Vec2D struct {
	X int
	Y int
}

func (p Vec2D) Add(q Vec2D) Vec2D {
	return Vec2D{X: p.X + q.X, Y: p.Y + q.Y}
}

func (p Vec2D) Half() Vec2D {
	return Vec2D{X: p.X / 2, Y: p.Y / 2}
}

func (p Vec2D) Direction(q Vec2D) Vec2D {
	return Vec2D{X: q.X - p.X, Y: q.Y - p.Y}
}
