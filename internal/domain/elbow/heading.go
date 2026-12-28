package elbow

import (
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// heading is one of the four ways an arrow can go. This ports heading.ts.
type heading int

// The order is that in which the search looks at neighbours.
const (
	up heading = iota
	right
	down
	left
)

func (h heading) vector() geom.Vector {
	return [...]geom.Vector{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}[h]
}

func (h heading) horizontal() bool { return h == left || h == right }

func (h heading) flip() heading { return (h + 2) % 4 }

// headed is the way from an origin to a point.
func headed(p, origin geom.Point) heading { return headingOf(geom.VectorFrom(p, origin)) }

func headingOf(v geom.Vector) heading {
	x, y := v[0], v[1]
	switch {
	case x > math.Abs(y):
		return right
	case x <= -math.Abs(y):
		return left
	case y > math.Abs(x):
		return down
	}
	return up
}

// headedFrom is the side of a shape that a point is on. The box is around the
// shape, as it is turned.
func headedFrom(el *element.Element, box element.Bounds, p geom.Point) heading {
	middle := box.Center()
	if el.Type == element.Diamond {
		return headedFromDiamond(el, middle, p)
	}
	const cone = 2 // sizes of the box in which sides are told apart exactly
	corner := func(x, y int) geom.Point { return geom.Point{box[x], box[y]}.ScaleFrom(middle, cone) }
	topLeft, topRight, bottomLeft, bottomRight := corner(0, 1), corner(2, 1), corner(0, 3), corner(2, 3)
	switch {
	case geom.Triangle{topLeft, topRight, middle}.Includes(p):
		return up
	case geom.Triangle{topRight, bottomRight, middle}.Includes(p):
		return right
	case geom.Triangle{bottomRight, bottomLeft, middle}.Includes(p):
		return down
	}
	return left
}

func headedFromDiamond(el *element.Element, middle, p geom.Point) heading {
	const shrink = 0.95 // for round corners
	x, y, w, h := el.X, el.Y, el.Width, el.Height
	corners := [4]geom.Point{{x + w/2, y}, {x + w, y + h/2}, {x + w/2, y + h}, {x, y + h/2}}
	for i, c := range corners {
		corners[i] = middle.Translate(geom.VectorFrom(c.Rotate(middle, el.Angle), middle).Scale(shrink))
	}
	cross := func(p, from, a, b geom.Point) float64 { return geom.VectorFrom(p, from).Cross(geom.VectorFrom(a, b)) }
	at := func(i int) geom.Point { return corners[(i+4)%4] }
	for i, c := range corners {
		if cross(p, c, c, at(i+1)) <= 0 && cross(p, c, c, at(i-1)) > 0 {
			return headed(c, middle)
		}
	}
	// a side belongs to the corner that the diamond is wider towards
	wide := w > h
	side := func(wider, taller geom.Point) heading {
		if wide {
			return headed(wider, middle)
		}
		return headed(taller, middle)
	}
	between := func(a, b geom.Point) bool { return cross(p, middle, a, middle) <= 0 && cross(p, middle, b, middle) > 0 }
	switch {
	case between(at(0), at(1)):
		return side(at(0), at(1))
	case between(at(1), at(2)):
		return side(at(2), at(1))
	case between(at(2), at(3)):
		return side(at(2), at(3))
	}
	return side(at(0), at(3))
}

// Level reports whether a line between two points is level, not upright.
func Level(from, to geom.Point) bool { return headed(to, from).horizontal() }

// SideLevel reports whether the side of a shape that a point is on is the left
// or the right one, so that an arrow gets there level.
func SideLevel(el *element.Element, box element.Bounds, p geom.Point) bool {
	return headedFrom(el, box, p).horizontal()
}
