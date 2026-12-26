package element

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/color"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

const (
	// outlineSteps is how many points stand for a corner moved outwards.
	outlineSteps = 50
	// sharp is the radius of a corner that isn't round.
	sharp = 0.01
)

// Outline is the edge of a shape that arrows attach to, before the shape is
// turned. An ellipse is Round, the others have sides and corners.
type Outline struct {
	Sides   []geom.Segment
	Corners []geom.Curve
	Round   *geom.Ellipse
}

// Attachable reports whether arrows can be bound to the element.
func (e *Element) Attachable() bool {
	switch e.Type {
	case Rect, StickyNote, Diamond, Ellipse, Image, Iframe, Embeddable, Frame, MagicFrame:
		return true
	case Text:
		return e.ContainerID == nil
	default:
		return false
	}
}

// Hides reports whether arrows can't be bound to what is below the element.
func (e *Element) Hides() bool {
	switch e.Type {
	case Image:
		return true
	case Rect, StickyNote, Iframe, Embeddable, Ellipse, Diamond:
		return !color.IsTransparent(e.BackgroundColor)
	default:
		return false
	}
}

// Outline returns the outline, or the one that far outside of it. It ports the
// deconstruct functions of element/utils.ts.
func (e *Element) Outline(offset float64) Outline {
	switch {
	case e.IsWedge():
		return e.wedgeOutline(offset)
	case e.Type == Ellipse:
		return Outline{Round: &geom.Ellipse{
			Center:    geom.Point{e.X + e.Width/2, e.Y + e.Height/2},
			HalfWidth: e.Width/2 + offset, HalfHeight: e.Height/2 + offset,
		}}
	case e.Type == Diamond:
		return joined(e.diamondCorners(), offset)
	default:
		return joined(e.boxCorners(), offset)
	}
}

// boxCorners are the corners from the top left on, clockwise.
func (e *Element) boxCorners() [4]geom.Curve {
	radius := e.CornerRadius(math.Min(e.Width, e.Height))
	if e.Type == StickyNote {
		radius = e.StickyCornerRadius()
	}
	if radius == 0 {
		radius = sharp
	}
	x1, y1, x2, y2 := e.X, e.Y, e.X+e.Width, e.Y+e.Height
	corner := func(from, at, to geom.Point) geom.Curve {
		toward := func(p geom.Point) geom.Point {
			return geom.Point{p[0] + (2.0/3)*(at[0]-p[0]), p[1] + (2.0/3)*(at[1]-p[1])}
		}
		return geom.Curve{from, toward(from), toward(to), to}
	}
	return [4]geom.Curve{
		corner(geom.Point{x1, y1 + radius}, geom.Point{x1, y1}, geom.Point{x1 + radius, y1}),
		corner(geom.Point{x2 - radius, y1}, geom.Point{x2, y1}, geom.Point{x2, y1 + radius}),
		corner(geom.Point{x2, y2 - radius}, geom.Point{x2, y2}, geom.Point{x2 - radius, y2}),
		corner(geom.Point{x1 + radius, y2}, geom.Point{x1, y2}, geom.Point{x1, y2 - radius}),
	}
}

// diamondCorners are the right, bottom, left and top corner.
func (e *Element) diamondCorners() [4]geom.Curve {
	top, right, bottom, left := e.diamondPoints()
	v, h := (top[0]-left[0])*sharp, (right[1]-top[1])*sharp
	if e.Roundness != nil {
		v, h = e.CornerRadius(math.Abs(top[0]-left[0])), e.CornerRadius(math.Abs(right[1]-top[1]))
	}
	corner := func(c geom.Point, x1, y1, x2, y2 float64) geom.Curve {
		c = geom.Point{e.X + c[0], e.Y + c[1]}
		return geom.Curve{{c[0] + x1, c[1] + y1}, c, c, {c[0] + x2, c[1] + y2}}
	}
	return [4]geom.Curve{
		corner(right, -v, -h, -v, h),
		corner(bottom, v, -h, -v, -h),
		corner(left, v, h, v, -h),
		corner(top, -v, h, v, h),
	}
}

// joined connects four corners by straight sides.
func joined(corners [4]geom.Curve, offset float64) Outline {
	var o Outline
	var starts, ends [4]geom.Point
	for i, c := range corners {
		curves := []geom.Curve{c}
		if offset > 0 {
			curves = geom.CatmullRomCubic(c.Offset(offset, outlineSteps), 0.5)
		}
		starts[i], ends[i] = curves[0][0], curves[len(curves)-1][3]
		o.Corners = append(o.Corners, curves...)
	}
	for i := range corners {
		o.Sides = append(o.Sides, geom.Segment{ends[i], starts[(i+1)%4]})
	}
	return o
}

// wedgeOutline ports deconstructEllipseArcElement.
func (e *Element) wedgeOutline(offset float64) Outline {
	center := geom.Point{e.X + e.Width/2, e.Y + e.Height/2}
	rx, ry := e.Width/2, e.Height/2
	start, end := e.Arc.Start, e.Arc.Start+e.Arc.Sweep
	at := func(angle, extra float64) geom.Point {
		return geom.Point{center[0] + (rx+extra)*jsnum.Cos(angle), center[1] + (ry+extra)*jsnum.Sin(angle)}
	}
	var o Outline
	pieces := math.Max(1, math.Ceil(e.Arc.Sweep/(math.Pi/4)))
	step := e.Arc.Sweep / pieces
	handle := (4.0 / 3) * math.Tan(step/4)
	for i := range int(pieces) {
		from := start + float64(i)*step
		to := from + step
		p, q := at(from, offset), at(to, offset)
		o.Corners = append(o.Corners, geom.Curve{
			p,
			{p[0] - handle*(rx+offset)*jsnum.Sin(from), p[1] + handle*(ry+offset)*jsnum.Cos(from)},
			{q[0] + handle*(rx+offset)*jsnum.Sin(to), q[1] - handle*(ry+offset)*jsnum.Cos(to)},
			q,
		})
	}
	if offset == 0 {
		o.Sides = []geom.Segment{{center, at(start, 0)}, {at(end, 0), center}}
		return o
	}
	// how an edge moves: across itself, away from the arc
	sideways := func(angle, away float64) geom.Vector {
		edge := geom.VectorFrom(at(angle, 0), center).Normalize()
		across := geom.Vector{-edge[1], edge[0]}
		if across.Dot(geom.Vector{-rx * jsnum.Sin(angle), ry * jsnum.Cos(angle)})*away < 0 {
			away = -1
		} else {
			away = 1
		}
		return across.Scale(away * offset)
	}
	byStart, byEnd := sideways(start, -1), sideways(end, 1)
	first, last := at(start, 0).Translate(byStart), at(end, 0).Translate(byEnd)
	o.Sides = []geom.Segment{
		{center.Translate(byStart), first},
		{first, at(start, offset)},
		{at(end, offset), last},
		{last, center.Translate(byEnd)},
		{center.Translate(byEnd), center.Translate(byStart)},
	}
	return o
}

// Crossings are where a straight line crosses the outline of a shape, or the
// one that far outside of it. It ports intersectElementWithLineSegment.
func (m Map) Crossings(e *Element, l geom.Segment, offset float64) []geom.Point {
	box := emptyBounds.grow(l[:]...)
	if !(Bounds{box[0] - offset, box[1] - offset, box[2] + offset, box[3] + offset}).Overlaps(m.Bounds(e)) {
		return nil
	}
	center := m.Center(e)
	l = l.Rotate(-e.Angle, center)
	o := e.Outline(offset)
	var out []geom.Point
	if o.Round != nil {
		out = o.Round.IntersectSegment(l)
	}
	for _, side := range o.Sides {
		if p, ok := l.Intersect(side, geom.Precision); ok {
			out = append(out, p)
		}
	}
	const pad = 1e-6 // a straight curve has no height
	near := emptyBounds.grow(l[:]...)
	for _, c := range o.Corners {
		b := curveBounds(c)
		if !(Bounds{b[0] - pad, b[1] - pad, b[2] + pad, b[3] + pad}).Overlaps(near) {
			continue
		}
		if p, ok := c.IntersectSegment(l); ok {
			out = append(out, p)
		}
	}
	for i := range out {
		out[i] = out[i].Rotate(center, e.Angle)
	}
	return out
}

// OutlineDistance is how far a point is from the outline of a shape.
func (m Map) OutlineDistance(e *Element, p geom.Point) float64 {
	p = p.Rotate(m.Center(e), -e.Angle)
	o := e.Outline(0)
	if o.Round != nil {
		return o.Round.Distance(p)
	}
	d := math.Inf(1)
	for _, side := range o.Sides {
		d = math.Min(d, side.Distance(p))
	}
	for _, c := range o.Corners {
		d = math.Min(d, c.Distance(p, geom.ClosestTolerance))
	}
	return d
}

// Surrounds reports whether a point is in a shape. It ports isPointInElement: a
// line outwards crosses the outline an odd number of times.
func (m Map) Surrounds(e *Element, p geom.Point) bool {
	b := m.Bounds(e)
	if !geom.IsWithinBounds(geom.Point{b[0], b[1]}, p, geom.Point{b[2], b[3]}) {
		return false
	}
	center := m.Center(e)
	if e.IsWedge() {
		return e.inWedge(p.Rotate(center, -e.Angle), center)
	}
	out := geom.VectorFrom(p, center)
	const tiny = 0.1 // too close to the center to have a direction
	if out.LengthSq() < tiny*tiny {
		out = geom.Vector{0, 1}
	}
	far := center.Translate(out.Normalize().Scale(math.Max(e.Width, e.Height) * 2))
	var seen []geom.Point
next:
	for _, c := range m.Crossings(e, geom.Segment{p, far}, 0) {
		for _, other := range seen {
			if c.Equal(other, geom.Precision) {
				continue next
			}
		}
		seen = append(seen, c)
	}
	return len(seen)%2 == 1
}

func (e *Element) inWedge(p, center geom.Point) bool {
	if e.Width == 0 || e.Height == 0 {
		return false
	}
	x, y := (p[0]-center[0])/(e.Width/2), (p[1]-center[1])/(e.Height/2)
	if x*x+y*y > 1 {
		return false
	}
	return geom.NormalizeRadians(math.Atan2(y, x)-e.Arc.Start) <= e.Arc.Sweep
}

// Reaches reports whether a point is in a shape or close enough to its outline.
func (m Map) Reaches(e *Element, p geom.Point, threshold float64) bool {
	b, q := m.Box(e), p.Rotate(m.Center(e), -e.Angle)
	if !geom.IsWithinBounds(geom.Point{b[0] - threshold, b[1] - threshold}, q, geom.Point{b[2] + threshold, b[3] + threshold}) {
		return false
	}
	return m.Surrounds(e, p) || m.OutlineDistance(e, p) <= threshold
}

// SideMiddles are the places on an outline that arrows snap to. A part of an
// ellipse has none.
func (m Map) SideMiddles(e *Element) []geom.Point {
	var out []geom.Point
	switch {
	case e.IsWedge():
		return nil
	case e.Type == Diamond:
		for _, c := range e.diamondCorners() {
			out = append(out, c.At(0.5))
		}
	default:
		x, y := e.X+e.Width/2, e.Y+e.Height/2
		out = []geom.Point{{e.X + e.Width, y}, {x, e.Y + e.Height}, {e.X, y}, {x, e.Y}}
	}
	center := m.Center(e)
	for i := range out {
		out[i] = out[i].Rotate(center, e.Angle)
	}
	return out
}
