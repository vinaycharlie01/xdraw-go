package diagram

type point struct{ X, Y float64 }

// box is an axis-aligned rectangle.
type box struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// right returns the x of the right edge.
func (b box) right() float64 { return b.X + b.Width }

// bottom returns the y of the bottom edge.
func (b box) bottom() float64 { return b.Y + b.Height }

// center returns the middle point.
func (b box) center() point { return point{X: b.X + b.Width/2, Y: b.Y + b.Height/2} }

// union returns the smallest rectangle covering both.
func (b box) union(o box) box {
	x, y := min(b.X, o.X), min(b.Y, o.Y)
	return box{X: x, Y: y, Width: max(b.right(), o.right()) - x, Height: max(b.bottom(), o.bottom()) - y}
}

// contains reports whether o lies entirely inside b.
func (b box) contains(o box) bool {
	return o.X >= b.X && o.Y >= b.Y && o.right() <= b.right() && o.bottom() <= b.bottom()
}

// at returns the absolute position of a point given as ratios of the size.
func (b box) at(ratio point) point {
	return point{X: b.X + b.Width*ratio.X, Y: b.Y + b.Height*ratio.Y}
}

func boundsOf(points []point) box {
	if len(points) == 0 {
		return box{}
	}
	lo, hi := points[0], points[0]
	for _, p := range points[1:] {
		lo = point{X: min(lo.X, p.X), Y: min(lo.Y, p.Y)}
		hi = point{X: max(hi.X, p.X), Y: max(hi.Y, p.Y)}
	}
	return box{X: lo.X, Y: lo.Y, Width: hi.X - lo.X, Height: hi.Y - lo.Y}
}
