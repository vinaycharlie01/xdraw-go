package editor

import (
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
)

const (
	// handleSpacing is the gap between a selected element and its border.
	handleSpacing = 2
	// reach is how close to an outline, in pixels, a click still hits it.
	reach = 0.85 * (2*2*handleSpacing - 0.00001)
	// flat is how many straight lines stand for a curve.
	flat = 12
	// a stroke is erased from further away than other elements
	eraserReach, minEraserReach = 5, 2.25
)

// threshold is how far from an outline a click still hits it.
func (e *Editor) threshold(el *element.Element) float64 {
	return math.Max(el.StrokeWidth/2+0.1, reach/e.view.Zoom)
}

// shape is the outline of an element on the canvas, without the jitter.
type shape struct {
	path    element.Path
	ellipse *geom.Ellipse
	center  geom.Point // what it is turned around
	angle   float64
	closed  bool
}

func outline(m element.Map, el *element.Element) shape {
	switch el.Type {
	case element.Line, element.Arrow, element.FreeDraw:
		return shape{path: m.Path(el), closed: el.Type != element.Arrow && element.IsLoop(el.Points, 1)}
	case element.Ellipse:
		if !el.IsWedge() {
			c := geom.Point{el.X + el.Width/2, el.Y + el.Height/2}
			return shape{
				ellipse: &geom.Ellipse{Center: c, HalfWidth: el.Width / 2, HalfHeight: el.Height / 2},
				center:  c, angle: el.Angle, closed: true,
			}
		}
	default:
	}
	s := shape{center: m.Center(el), angle: el.Angle, closed: true}
	if el.Type == element.Rect || el.Type == element.Diamond || el.Type == element.Ellipse {
		// drawn without jitter, which leaves the outline
		plain := *el
		plain.Roughness, plain.BackgroundColor, plain.StrokeStyle = 0, "transparent", element.StrokeSolid
		if sketch, err := plain.Shape(element.DefaultLook()); err == nil && len(sketch.Drawables) > 0 {
			for _, points := range flatten(sketch.Drawables[0]) {
				for i := range points[1:] {
					s.path.Segments = append(s.path.Segments, geom.Segment{at(el, points[i]), at(el, points[i+1])})
				}
			}
			return s
		}
	}
	b := m.Box(el)
	corners := [5]geom.Point{{b[0], b[1]}, {b[2], b[1]}, {b[2], b[3]}, {b[0], b[3]}, {b[0], b[1]}}
	for i := range corners[1:] {
		s.path.Segments = append(s.path.Segments, geom.Segment{corners[i], corners[i+1]})
	}
	return s
}

func at(el *element.Element, p geom.Point) geom.Point { return geom.Point{el.X + p[0], el.Y + p[1]} }

// flatten turns a sketched outline into straight lines.
func flatten(d rough.Drawable) [][]geom.Point {
	var out [][]geom.Point
	for _, set := range d.Sets {
		if set.Kind != rough.Path {
			continue
		}
		for _, o := range set.Ops {
			switch o.Kind {
			case rough.Move:
				out = append(out, []geom.Point{{o.Data[0], o.Data[1]}})
			case rough.LineTo:
				out[len(out)-1] = append(out[len(out)-1], geom.Point{o.Data[0], o.Data[1]})
			case rough.CurveTo:
				line := out[len(out)-1]
				c := geom.Curve{line[len(line)-1], {o.Data[0], o.Data[1]}, {o.Data[2], o.Data[3]}, {o.Data[4], o.Data[5]}}
				for i := 1; i <= flat; i++ {
					line = append(line, c.At(float64(i)/flat))
				}
				out[len(out)-1] = line
			}
		}
	}
	return out
}

func (s shape) distance(p geom.Point) float64 {
	p = p.Rotate(s.center, -s.angle)
	if s.ellipse != nil {
		return s.ellipse.Distance(p)
	}
	d := math.Inf(1)
	for _, l := range s.path.Segments {
		d = math.Min(d, l.Distance(p))
	}
	for _, c := range s.path.Curves {
		d = math.Min(d, c.Distance(p, geom.ClosestTolerance))
	}
	return d
}

// polygon is the outline as straight lines.
func (s shape) polygon() []geom.Point {
	var out []geom.Point
	switch {
	case s.ellipse != nil:
		for i := range 4*flat + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / (4 * flat))
			out = append(out, geom.Point{s.ellipse.Center[0] + s.ellipse.HalfWidth*cos, s.ellipse.Center[1] + s.ellipse.HalfHeight*sin})
		}
	case len(s.path.Curves) > 0:
		out = append(out, s.path.Curves[0][0])
		for _, c := range s.path.Curves {
			for i := 1; i <= flat; i++ {
				out = append(out, c.At(float64(i)/flat))
			}
		}
	default:
		for i, l := range s.path.Segments {
			if i == 0 {
				out = append(out, l[0])
			}
			out = append(out, l[1])
		}
	}
	return out
}

func (s shape) includes(p geom.Point) bool {
	if !s.closed {
		return false
	}
	p = p.Rotate(s.center, -s.angle)
	if s.ellipse != nil {
		return s.ellipse.Includes(p)
	}
	if points := s.polygon(); len(points) > 2 {
		return geom.NewPolygon(points...).Includes(p)
	}
	return false
}

// segmentDistance is how close a straight line comes to the outline.
func (s shape) segmentDistance(l geom.Segment) float64 {
	l = l.Rotate(-s.angle, s.center)
	points, d := s.polygon(), math.Inf(1)
	for i := range len(points) - 1 {
		d = math.Min(d, geom.SegmentDistance(l, geom.Segment{points[i], points[i+1]}))
	}
	return d
}

// solid tells whether the inside of an element counts as the element.
func solid(m element.Map, el *element.Element) bool {
	filled := !color.IsTransparent(el.BackgroundColor)
	switch el.Type {
	case element.Arrow, element.Frame, element.MagicFrame:
		return false
	case element.Text, element.Image, element.Iframe, element.Embeddable:
		return true
	case element.Line, element.FreeDraw:
		return (filled || m.BoundText(el) != nil) && element.IsLoop(el.Points, 1)
	default:
		return filled || m.BoundText(el) != nil
	}
}

// within tells whether a point is in the box of an element, which is turned.
func within(m element.Map, el *element.Element, p geom.Point, margin float64) bool {
	b := m.Box(el)
	p = p.Rotate(b.Center(), -el.Angle)
	return b[0]-margin <= p[0] && p[0] <= b[2]+margin && b[1]-margin <= p[1] && p[1] <= b[3]+margin
}

func (e *Editor) hits(m element.Map, el *element.Element, p geom.Point) bool {
	margin := e.threshold(el)
	if el.FrameID != nil {
		if frame := m[*el.FrameID]; frame != nil && m.IsFrameClippable(el) && !within(m, frame, p, 0) {
			return false
		}
	}
	extra := 0.0
	if el.Type == element.FreeDraw {
		extra = el.FreedrawMaxRadius()
	}
	if within(m, el, p, margin+extra) {
		s := outline(m, el)
		if solid(m, el) && s.includes(p) || s.distance(p) <= margin {
			return true
		}
	}
	label := m.BoundText(el)
	return label != nil && e.hits(m, label, p)
}

// top returns the topmost element at a place, or nil. A label stands for what
// it belongs to.
func (e *Editor) top(p geom.Point) *element.Element {
	m := e.byID()
	for i := len(e.now.elements) - 1; i >= 0; i-- {
		el := e.now.elements[i]
		if el.Locked || el.Type == element.Text && m.Container(el) != nil {
			continue
		}
		if e.hits(m, el, p) {
			return el
		}
	}
	return nil
}

// inSelection tells whether a place is in the box of a selected element, or in
// the one around all of them.
func (e *Editor) inSelection(p geom.Point) bool {
	selected := e.Selection()
	m := e.byID()
	for _, el := range selected {
		// these have no border around them
		bare := el.ID == e.now.edited || el.IsElbowArrow() || el.IsLinear() && len(el.Points) < 3
		if within(m, el, p, e.threshold(el)) && (!bare || e.hits(m, el, p)) {
			return true
		}
	}
	if len(selected) < 2 {
		return false
	}
	b := m.CommonBounds(selected)
	margin := reach / e.view.Zoom
	return b[0]-margin <= p[0] && p[0] <= b[2]+margin && b[1]-margin <= p[1] && p[1] <= b[3]+margin
}

// erases tells whether the eraser, moved along a line, reaches an element.
func (e *Editor) erases(m element.Map, el *element.Element, l geom.Segment) bool {
	margin := el.StrokeWidth / 2
	if el.Type == element.FreeDraw {
		margin = math.Max(minEraserReach, eraserReach/e.view.Zoom)
	}
	b := m.Bounds(el)
	near := element.Bounds{
		min(l[0][0], l[1][0]) - margin, min(l[0][1], l[1][1]) - margin,
		max(l[0][0], l[1][0]) + margin, max(l[0][1], l[1][1]) + margin,
	}
	if near[0] > b[2]+margin || near[2] < b[0]-margin || near[1] > b[3]+margin || near[3] < b[1]-margin {
		return false
	}
	s := outline(m, el)
	return (solid(m, el) || el.Type == element.FreeDraw) && s.includes(l[1]) || s.segmentDistance(l) <= margin
}
