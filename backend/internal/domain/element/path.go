package element

import (
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/rough"
)

// Path is the course of a line, an arrow or a freedraw stroke's outline on the
// canvas, without the jitter. It is made of either segments or curves.
type Path struct {
	Segments []geom.Segment
	Curves   []geom.Curve
}

// Path returns the element's course. Elbow arrows are taken as their unrounded
// corners.
func (m Map) Path(e *Element) Path {
	var p Path
	if e.IsElbowArrow() {
		for i := 1; i < len(e.Points); i++ {
			a, b := e.Points[i-1], e.Points[i]
			p.Segments = append(p.Segments, geom.Segment{{e.X + a[0], e.Y + a[1]}, {e.X + b[0], e.Y + b[1]}})
		}
		return p
	}
	center := m.Center(e)
	// going through coordinates relative to the element rounds as upstream
	place := func(q geom.Point) geom.Point {
		q = geom.Point{e.X + q[0], e.Y + q[1]}.Rotate(center, e.Angle)
		return geom.Point{e.X + (q[0] - e.X), e.Y + (q[1] - e.Y)}
	}
	polyline := func(points []geom.Point) {
		for i := 1; i < len(points); i++ {
			p.Segments = append(p.Segments, geom.Segment{place(points[i-1]), place(points[i])})
		}
	}
	if e.Type == FreeDraw {
		outline := e.FreedrawOutline()
		if len(outline) >= 2 && e.isConstantWidth() {
			outline = geom.Simplify(outline, collisionDetail)
		}
		if len(outline) < 2 {
			return p
		}
		if outline[0] != outline[len(outline)-1] {
			outline = append(outline[:len(outline):len(outline)], outline[0])
		}
		polyline(outline)
		return p
	}
	points := e.linePoints()
	if e.Roundness == nil {
		polyline(points)
		return p
	}
	o := rough.DefaultOptions()
	o.Seed = 1 // any, as nothing is random without roughness
	o.DisableMultiStroke = true
	o.DisableMultiStrokeFill = true
	o.Roughness = 0
	o.PreserveVertices = true
	ops := pathOps(rough.Curve(points, o))
	ops = ops[:min(len(ops), len(e.Points))]
	var at geom.Point
	for i, op := range ops {
		d := op.Data
		if i == 0 {
			at = place(geom.Point{d[0], d[1]})
			continue
		}
		end := place(geom.Point{d[4], d[5]})
		p.Curves = append(p.Curves, geom.Curve{at, place(geom.Point{d[0], d[1]}), place(geom.Point{d[2], d[3]}), end})
		at = end
	}
	return p
}

// lengths are the arc lengths of the parts, and their sum.
func (p Path) lengths() (parts []float64, total float64) {
	for _, c := range p.Curves {
		parts = append(parts, c.Length())
	}
	if len(p.Curves) == 0 {
		for _, s := range p.Segments {
			parts = append(parts, geom.Distance(s[0], s[1]))
		}
	}
	for _, l := range parts {
		total += l
	}
	return parts, total
}

// Length is the length of the whole path.
func (p Path) Length() float64 { _, total := p.lengths(); return total }

// At returns the point a fraction of the length along the path. ok is false
// for an empty path.
func (p Path) At(fraction float64) (point geom.Point, ok bool) {
	parts, total := p.lengths()
	if len(parts) == 0 || !geom.IsFinite(fraction) {
		return point, false
	}
	target := geom.Clamp(fraction, 0, 1) * total
	i, before := 0, 0.0
	// rounding can put the target past the end; the last part catches it
	for i < len(parts)-1 && !(target <= before+parts[i]) {
		before += parts[i]
		i++
	}
	if parts[i] != 0 {
		fraction = geom.Clamp((target-before)/parts[i], 0, 1)
	} else {
		fraction = 0
	}
	if len(p.Curves) > 0 {
		return p.Curves[i].AtLength(fraction, parts[i]), true
	}
	return p.Segments[i].PointAt(fraction), true
}

// Closest returns how far along the path, from 0 to 1, its point closest to q
// is. ok is false for a path without a length.
func (p Path) Closest(q geom.Point) (fraction float64, ok bool) {
	parts, total := p.lengths()
	if len(parts) == 0 || total == 0 {
		return 0, false
	}
	best, along, before := 0.0, 0.0, 0.0
	found := false
	for i, length := range parts {
		var distance, within float64
		if len(p.Curves) > 0 {
			c := p.Curves[i]
			t := c.ClosestParameter(q, geom.ClosestTolerance)
			distance, within = geom.Distance(q, c.At(t)), c.LengthTo(t)
		} else {
			s := p.Segments[i]
			t := s.ClosestParameter(q)
			distance, within = geom.Distance(q, s.PointAt(t)), t*length
		}
		if !found || distance < best {
			found, best, along = true, distance, before+within
		}
		before += length
	}
	return geom.Clamp(along/total, 0, 1), true
}

// LabelPosition is the top left corner of a line's or an arrow's label.
func (m Map) LabelPosition(e, label *Element) geom.Point {
	if len(e.Points) < 2 {
		return geom.Point{label.X, label.Y}
	}
	center, ok := geom.Point{}, false
	if e.Type == Arrow && label.LabelPosition != nil {
		center, ok = m.Path(e).At(*label.LabelPosition)
	}
	if !ok {
		center = m.labelCenter(e)
	}
	return geom.Point{center[0] - label.Width/2, center[1] - label.Height/2}
}

// labelCenter is the middle point, or the middle of the middle segment.
func (m Map) labelCenter(e *Element) geom.Point {
	n := len(e.Points)
	if n%2 == 1 {
		p := e.Points[n/2]
		return geom.Point{e.X + p[0], e.Y + p[1]}.Rotate(m.Center(e), e.Angle)
	}
	i := n/2 - 1
	if e.IsElbowArrow() {
		p := geom.Center(e.Points[i], e.Points[i+1])
		return geom.Point{e.X + p[0], e.Y + p[1]}
	}
	p := m.Path(e)
	if len(p.Curves) > i {
		return p.Curves[i].AtLength(0.5, p.Curves[i].Length())
	}
	return geom.Center(p.Segments[i][0], p.Segments[i][1])
}
