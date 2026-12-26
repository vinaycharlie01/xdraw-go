package elbow

import (
	"cmp"
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

// Bind binds an end of an elbow arrow to the outline of a shape: the start, or
// the end if last. Reach is how far from a shape arrows are bound. Middles says
// whether it snaps to the middles of sides.
func Bind(m element.Map, arrow, shape *element.Element, last bool, reach float64, middles bool) *element.Binding {
	return m.BindingAt(shape, snap(m, arrow, shape, last, reach, middles), element.Orbit)
}

// snap is where an end of an arrow meets the outline of a shape. It ports
// bindPointToSnapToElementOutline for elbow arrows.
func snap(m element.Map, arrow, shape *element.Element, last bool, reach float64, middles bool) geom.Point {
	p := arrow.Points[0]
	if last {
		p = arrow.Points[len(arrow.Points)-1]
	}
	p = geom.Point{arrow.X + p[0], arrow.Y + p[1]}
	edge := p
	if shape.Type != element.Ellipse && shape.Type != element.Diamond {
		edge = avoidCorner(m, shape, p)
	}
	box := aabb(m, shape, sides{})
	var at geom.Point
	var ok bool
	if shape.IsWedge() {
		at, ok = snapToWedge(m, shape, box, p)
	} else {
		at, ok = snapToSide(m, shape, box, p, edge, reach, middles)
	}
	if !ok || geom.DistanceSq(edge, at) < geom.Precision {
		return edge
	}
	return at
}

func snapToSide(m element.Map, shape *element.Element, box element.Bounds, p, edge geom.Point, reach float64, middles bool) (geom.Point, bool) {
	center := box.Center()
	aim, horizontal := p, headedFrom(shape, box, p).horizontal()
	if middles {
		if middle, onAxis, ok := Middle(m, shape, edge, reach); ok {
			aim = middle
			if onAxis {
				horizontal = headed(middle, center).horizontal()
			} else {
				horizontal = headedFrom(shape, box, p).horizontal()
			}
		}
	}
	cross := func(horizontal bool, gap float64) (geom.Point, bool) {
		from := geom.Point{aim[0], center[1]}
		if horizontal {
			from = geom.Point{center[0], aim[1]}
		}
		far := from.Translate(geom.VectorFrom(aim, from).Normalize().Scale(math.Max(shape.Width, shape.Height) * 2))
		found := m.Crossings(shape, geom.Segment{from, far}, gap)
		if len(found) == 0 {
			return geom.Point{}, false
		}
		return slices.MinFunc(found, func(a, b geom.Point) int { return cmp.Compare(geom.DistanceSq(a, aim), geom.DistanceSq(b, aim)) }), true
	}
	if at, ok := cross(horizontal, shape.BindingGap()); ok {
		return at, true
	}
	return cross(!horizontal, baseGap)
}

// snapToWedge finds the last place that the line through a point crosses a part
// of an ellipse, on the side the point is on.
func snapToWedge(m element.Map, shape *element.Element, box element.Bounds, p geom.Point) (geom.Point, bool) {
	gap := shape.BindingGap()
	reach := math.Max(shape.Width, shape.Height)*2 + gap*2
	outermost := func(h heading) (geom.Point, bool) {
		way := h.vector()
		found := m.Crossings(shape, geom.Segment{p.Translate(way.Scale(-reach)), p.Translate(way.Scale(reach))}, gap)
		if len(found) == 0 {
			return geom.Point{}, false
		}
		return slices.MaxFunc(found, func(a, b geom.Point) int { return cmp.Compare(geom.Vector(a).Dot(way), geom.Vector(b).Dot(way)) }), true
	}
	h, center := headedFrom(shape, box, p), box.Center()
	if at, ok := outermost(h); ok {
		return at, true
	}
	other := right
	switch {
	case h.horizontal() && p[1] < center[1]:
		other = up
	case h.horizontal():
		other = down
	case p[0] < center[0]:
		other = left
	}
	return outermost(other)
}

// avoidCorner moves a point that is across from a corner of a rectangle next to
// one of the sides that meet there.
func avoidCorner(m element.Map, shape *element.Element, p geom.Point) geom.Point {
	center, gap := m.Center(shape), shape.BindingGap()
	q := p.Rotate(center, -shape.Angle)
	x1, y1, x2, y2 := shape.X, shape.Y, shape.X+shape.Width, shape.Y+shape.Height
	var to geom.Point
	switch {
	case q[0] < x1 && q[1] < y1:
		to = geom.Point{x1, y1 - gap}
		if q[1]-y1 > -gap {
			to = geom.Point{x1 - gap, y1}
		}
	case q[0] < x1 && q[1] > y2:
		to = geom.Point{x1 - gap, y2}
		if q[0]-x1 > -gap {
			to = geom.Point{x1, y2 + gap}
		}
	case q[0] > x2 && q[1] > y2:
		to = geom.Point{x2 + gap, y2}
		if q[0]-x1 < shape.Width+gap {
			to = geom.Point{x2, y2 + gap}
		}
	case q[0] > x2 && q[1] < y1:
		to = geom.Point{x2 + gap, y1}
		if q[0]-x1 < shape.Width+gap {
			to = geom.Point{x2, y1 - gap}
		}
	default:
		return p
	}
	return to.Rotate(center, shape.Angle)
}

// Middle is the middle of a side that a point snaps to. Those of the sides of a
// diamond, unlike its corners, are not on an axis. It ports
// getElbowArrowSnapMidPoint.
func Middle(m element.Map, shape *element.Element, p geom.Point, reach float64) (at geom.Point, onAxis, ok bool) {
	const part = 0.05 // of a side, around its middle
	if shape.IsWedge() {
		return geom.Point{}, false, false
	}
	most := reach + shape.StrokeWidth/2
	acrossX, acrossY := geom.Clamp(part*shape.Width, 5, most), geom.Clamp(part*shape.Height, 5, most)
	center, gap := m.Center(shape), shape.BindingGap()
	p = p.Rotate(center, -shape.Angle)
	if geom.Distance(center, p) < gap {
		return geom.Point{}, false, false
	}
	middles := m.SideMiddles(shape) // right, bottom, left, top
	x, y, w, h := shape.X, shape.Y, shape.Width, shape.Height
	level := p[1] > center[1]-acrossY && p[1] < center[1]+acrossY
	upright := p[0] > center[0]-acrossX && p[0] < center[0]+acrossX
	switch {
	case p[0] <= x+w/2 && level:
		return middles[2], true, true
	case p[1] <= y+h/2 && upright:
		return middles[3], true, true
	case p[0] >= x+w/2 && level:
		return middles[0], true, true
	case p[1] >= y+h/2 && upright:
		return middles[1], true, true
	case shape.Type != element.Diamond:
		return geom.Point{}, false, false
	}
	for _, way := range []geom.Point{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		side := geom.Point{x + (2+way[0])*w/4, y + (2+way[1])*h/4}
		if geom.Distance(geom.Point{side[0] + way[0]*gap, side[1] + way[1]*gap}, p) < math.Max(acrossX, acrossY) {
			return side.Rotate(center, shape.Angle), false, true
		}
	}
	return geom.Point{}, false, false
}
