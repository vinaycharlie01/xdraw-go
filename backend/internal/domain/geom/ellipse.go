package geom

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// Includes reports whether p lies in the ellipse or on its outline.
func (e Ellipse) Includes(p Point) bool {
	x := (p[0] - e.Center[0]) / e.HalfWidth
	y := (p[1] - e.Center[1]) / e.HalfHeight
	return float64(x*x)+float64(y*y) <= 1
}

// Touches reports whether p is within threshold of the outline.
func (e Ellipse) Touches(p Point, threshold float64) bool { return e.Distance(p) <= threshold }

// Distance is the distance from p to the outline.
func (e Ellipse) Distance(p Point) float64 {
	a, b := e.HalfWidth, e.HalfHeight
	d := Vector(p).Add(Vector(e.Center).Scale(-1))

	// Exact for a circle, and avoids the iteration below, which is 0/0 at
	// the center.
	if a == b {
		return math.Abs(jsnum.Hypot(d[0], d[1]) - a)
	}

	px, py := math.Abs(d[0]), math.Abs(d[1])
	tx, ty := 0.707, 0.707
	for range 3 {
		x, y := a*tx, b*ty
		ex := float64((float64(a*a)-float64(b*b))*jsnum.Pow(tx, 3)) / a
		ey := float64((float64(b*b)-float64(a*a))*jsnum.Pow(ty, 3)) / b
		qx, qy := px-ex, py-ey
		r := jsnum.Hypot(y-ey, x-ex)
		q := jsnum.Hypot(qy, qx)
		if q == 0 {
			break
		}
		tx = min(1, max(0, (float64(qx*r)/q+ex)/a))
		ty = min(1, max(0, (float64(qy*r)/q+ey)/b))
		t := jsnum.Hypot(ty, tx)
		tx /= t
		ty /= t
	}

	// Map the first-quadrant solution back to the point's quadrant.
	closest := Point{a * tx, b * ty}
	if d[0] < 0 {
		closest[0] = -closest[0]
	}
	if d[1] < 0 {
		closest[1] = -closest[1]
	}
	return Distance(Point(d), closest)
}

// IntersectSegment returns where the segment meets the outline, from its start.
func (e Ellipse) IntersectSegment(s Segment) []Point {
	rx2, ry2 := float64(e.HalfWidth*e.HalfWidth), float64(e.HalfHeight*e.HalfHeight)
	dir, diff := VectorFrom(s[1], s[0]), VectorFrom(s[0], e.Center)
	mDir := Vector{dir[0] / rx2, dir[1] / ry2}
	mDiff := Vector{diff[0] / rx2, diff[1] / ry2}

	a, b, c := dir.Dot(mDir), dir.Dot(mDiff), diff.Dot(mDiff)-1
	d := float64(b*b) - float64(a*c)

	var ts []float64
	if d > 0 {
		ts = []float64{(-b - math.Sqrt(d)) / a, (-b + math.Sqrt(d)) / a}
	} else if d == 0 {
		ts = []float64{-b / a}
	}
	var out []Point
	for _, t := range ts {
		if t >= 0 && t <= 1 {
			out = append(out, s.PointAt(t))
		}
	}
	return out
}

// IntersectLine returns where the infinite line meets the outline.
func (e Ellipse) IntersectLine(l Line) []Point {
	cx, cy := e.Center[0], e.Center[1]
	x1, y1 := l[0][0]-cx, l[0][1]-cy
	x2, y2 := l[1][0]-cx, l[1][1]-cy
	dx, dy := x2-x1, y2-y1
	w2, h2 := float64(e.HalfWidth*e.HalfWidth), float64(e.HalfHeight*e.HalfHeight)
	a := float64(dx*dx)/w2 + float64(dy*dy)/h2
	b := 2 * (float64(x1*dx)/w2 + float64(y1*dy)/h2)
	c := float64(x1*x1)/w2 + float64(y1*y1)/h2 - 1
	root := math.Sqrt(float64(b*b) - float64(4*a*c))

	var out []Point
	for _, t := range [2]float64{(-b + root) / (2 * a), (-b - root) / (2 * a)} {
		p := Point{x1 + float64(t*dx) + cx, y1 + float64(t*dy) + cy}
		if !math.IsNaN(p[0]) && !math.IsNaN(p[1]) {
			out = append(out, p)
		}
	}
	if len(out) == 2 && out[0].Equal(out[1], Precision) {
		return out[:1]
	}
	return out
}
