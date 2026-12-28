package element

import (
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
)

// Bounds is an axis-aligned box: left, top, right, bottom.
type Bounds [4]float64

// emptyBounds holds nothing; growing it by a point gives that point.
var emptyBounds = Bounds{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}

func (b Bounds) grow(points ...geom.Point) Bounds {
	for _, p := range points {
		b = Bounds{min(b[0], p[0]), min(b[1], p[1]), max(b[2], p[0]), max(b[3], p[1])}
	}
	return b
}

// Union is the box around both.
func (b Bounds) Union(o Bounds) Bounds {
	return b.grow(geom.Point{o[0], o[1]}, geom.Point{o[2], o[3]})
}

// Center is the middle of the box.
func (b Bounds) Center() geom.Point { return geom.Point{(b[0] + b[2]) / 2, (b[1] + b[3]) / 2} }

// corners are the top left, top right, bottom right and bottom left corners.
func (b Bounds) corners() [4]geom.Point {
	return [4]geom.Point{{b[0], b[1]}, {b[2], b[1]}, {b[2], b[3]}, {b[0], b[3]}}
}

func (b Bounds) translate(x, y float64) Bounds {
	return Bounds{b[0] + x, b[1] + y, b[2] + x, b[3] + y}
}

// curveBounds is the box around a Bézier curve. A curve without a turning
// point on an axis, or with an unreliable one, is measured at its ends.
func curveBounds(c geom.Curve) Bounds {
	b := emptyBounds.grow(c[0], c[3])
	for axis := range 2 {
		p0, p1, p2, p3 := c[0][axis], c[1][axis], c[2][axis], c[3][axis]
		i, j, k := p1-p0, p2-p1, p3-p2
		qa := float64(3*i) - float64(6*j) + float64(3*k)
		qb := float64(6*j) - float64(6*i)
		qc := 3 * i
		root := float64(qb*qb) - float64(4*qa*qc)
		if !(root >= 0) {
			continue
		}
		t1 := -qc / qb
		t2 := t1
		if qa != 0 {
			t1 = (-qb + math.Sqrt(root)) / (2 * qa)
			t2 = (-qb - math.Sqrt(root)) / (2 * qa)
		}
		for _, t := range [2]float64{t1, t2} {
			if !(t >= 0 && t <= 1) {
				continue
			}
			rest := 1 - t
			v := float64(jsnum.Pow(rest, 3)*p0) + float64(3*jsnum.Pow(rest, 2)*t*p1) +
				float64(3*rest*jsnum.Pow(t, 2)*p2) + float64(jsnum.Pow(t, 3)*p3)
			b[axis], b[axis+2] = min(b[axis], v), max(b[axis+2], v)
		}
	}
	return b
}

// opsBounds is the box around the curves of a path.
func opsBounds(ops []rough.Op, transform func(geom.Point) geom.Point) Bounds {
	b := emptyBounds
	var at geom.Point
	for _, op := range ops {
		d := op.Data
		switch op.Kind {
		case rough.Move:
			at = geom.Point{d[0], d[1]}
		case rough.CurveTo:
			end := geom.Point{d[4], d[5]}
			b = b.Union(curveBounds(geom.Curve{
				transform(at), transform(geom.Point{d[0], d[1]}), transform(geom.Point{d[2], d[3]}), transform(end),
			}))
			at = end
		default: // the others need nothing here
		}
	}
	return b
}

// linePathOps are the sketched path of a line or an arrow, as on screen.
func (e *Element) linePathOps() []rough.Op {
	outline := *e
	outline.FillStyle = rough.FillSolid // only the path counts, and this fill is the fastest
	s, err := outline.linear(Look{})
	if err != nil || len(s.Drawables) == 0 {
		return nil
	}
	return pathOps(s.Drawables[0])
}

// Box is the element's own box, before it is rotated around its center.
func (m Map) Box(e *Element) Bounds {
	switch {
	case e.Type == FreeDraw:
		return emptyBounds.grow(e.Points...).translate(e.X, e.Y)
	case e.IsLinear():
		return opsBounds(e.linePathOps(), func(p geom.Point) geom.Point { return p }).translate(e.X, e.Y)
	case e.Type == Text:
		if c := m.Container(e); c != nil && c.Type == Arrow {
			p := m.LabelPosition(c, e)
			return Bounds{p[0], p[1], p[0] + e.Width, p[1] + e.Height}
		}
	}
	return Bounds{e.X, e.Y, e.X + e.Width, e.Y + e.Height}
}

// Center is what the element is rotated around.
func (m Map) Center(e *Element) geom.Point {
	b := m.Box(e)
	if e.IsLinear() || e.Type == FreeDraw {
		return b.Center()
	}
	return geom.Point{b[0] + e.Width/2, b[1] + e.Height/2}
}

// BoxWithLabel is Box, for lines and arrows with room for their label.
func (m Map) BoxWithLabel(e *Element) Bounds {
	b := m.Box(e)
	if label := m.BoundText(e); label != nil && e.IsLinear() {
		return m.withLabel(e, b, label)
	}
	return b
}

// Bounds is the box around the element as it is on the canvas.
func (m Map) Bounds(e *Element) Bounds {
	center := m.Center(e)
	turned := func(p geom.Point) geom.Point { return p.Rotate(center, e.Angle) }
	switch {
	case e.Type == FreeDraw:
		local := geom.Point{center[0] - e.X, center[1] - e.Y}
		b := emptyBounds
		for _, p := range e.Points {
			b = b.grow(p.Rotate(local, e.Angle))
		}
		return b.translate(e.X, e.Y)
	case e.IsLinear():
		return m.linearBounds(e, turned)
	}
	b := m.Box(e)
	switch e.Type {
	case Diamond:
		return emptyBounds.grow(
			turned(geom.Point{center[0], b[1]}), turned(geom.Point{center[0], b[3]}),
			turned(geom.Point{b[0], center[1]}), turned(geom.Point{b[2], center[1]}))
	case Ellipse:
		w, h := (b[2]-b[0])/2, (b[3]-b[1])/2
		sin, cos := jsnum.Sin(e.Angle), jsnum.Cos(e.Angle)
		hw, hh := jsnum.Hypot(w*cos, h*sin), jsnum.Hypot(h*cos, w*sin)
		return Bounds{center[0] - hw, center[1] - hh, center[0] + hw, center[1] + hh}
	default: // the others need nothing here
	}
	out := emptyBounds
	for _, c := range b.corners() {
		out = out.grow(turned(c))
	}
	return out
}

func (m Map) linearBounds(e *Element, turned func(geom.Point) geom.Point) Bounds {
	place := func(p geom.Point) geom.Point { return turned(geom.Point{e.X + p[0], e.Y + p[1]}) }
	var b Bounds
	if len(e.Points) < 2 {
		b = emptyBounds.grow(place(e.linePoints()[0]))
	} else {
		ops := e.linePathOps()
		if ops == nil {
			// a broken elbow arrow is measured as straight lines
			ops = pathOps(rough.LinearPath(e.Points, e.roughOptions(false, Look{})))
		}
		b = opsBounds(ops, place)
	}
	if label := m.BoundText(e); label != nil {
		return m.withLabel(e, b, label)
	}
	return b
}

// VisibleBounds is Bounds, for a wedge without the rest of its ellipse.
func (m Map) VisibleBounds(e *Element) Bounds {
	if !e.IsWedge() {
		return m.Bounds(e)
	}
	return emptyBounds.grow(e.ellipseOutline()...)
}

// ellipseOutline are points around an ellipse, or a wedge of one.
func (e *Element) ellipseOutline() []geom.Point {
	const n = 90
	pi := math.Pi
	step := pi * 2 / n
	center := geom.Point{e.X + e.Width/2, e.Y + e.Height/2}
	at := func(t float64) geom.Point {
		return geom.Point{
			center[0] + float64(e.Width/2*jsnum.Cos(t)),
			center[1] + float64(e.Height/2*jsnum.Sin(t)),
		}.Rotate(center, e.Angle)
	}
	var out []geom.Point
	if e.Arc == nil {
		for i := range n {
			out = append(out, at(float64(i)*step))
		}
		return out
	}
	steps := max(1, math.Ceil(e.Arc.Sweep/step))
	out = append(out, center)
	for i := 0.0; i <= steps; i++ {
		out = append(out, at(e.Arc.Start+float64(i/steps*e.Arc.Sweep)))
	}
	return append(out, center)
}

// CommonBounds is the box around all elements, or zero without any.
func (m Map) CommonBounds(elements []*Element) Bounds {
	return common(elements, m.Bounds)
}

// CommonVisibleBounds is CommonBounds by VisibleBounds.
func (m Map) CommonVisibleBounds(elements []*Element) Bounds {
	return common(elements, m.VisibleBounds)
}

func common(elements []*Element, bounds func(*Element) Bounds) Bounds {
	if len(elements) == 0 {
		return Bounds{}
	}
	b := emptyBounds
	for _, e := range elements {
		b = b.Union(bounds(e))
	}
	return b
}

// withLabel makes room for the label of a line.
func (m Map) withLabel(e *Element, b Bounds, label *Element) Bounds {
	x1, y1, x2, y2 := b[0], b[1], b[2], b[3]
	center := b.Center()
	p := m.LabelPosition(e, label)
	topLeft := geom.Point{x1, y1}.Rotate(center, e.Angle)
	topRight := geom.Point{x2, y1}.Rotate(center, e.Angle)

	corners := Bounds{p[0], p[1], p[0] + label.Width, p[1] + label.Height}.corners()
	for i := range corners {
		corners[i] = corners[i].Rotate(center, -e.Angle)
	}
	tl, tr, br, bl := corners[0], corners[1], corners[2], corners[3]
	switch {
	case topLeft[0] < topRight[0] && topLeft[1] >= topRight[1]:
		return Bounds{min(x1, bl[0]), min(y1, tl[1]), max(x2, tr[0], br[0]), max(y2, br[1])}
	case topLeft[0] >= topRight[0] && topLeft[1] > topRight[1]:
		return Bounds{min(x1, br[0]), min(y1, bl[1]), max(x2, tl[0], tr[0]), max(y2, tr[1])}
	case topLeft[0] >= topRight[0]:
		return Bounds{min(x1, tr[0]), min(y1, br[1]), max(x2, bl[0]), max(y2, tl[1])}
	case topLeft[1] <= topRight[1]:
		return Bounds{min(x1, tr[0], tl[0]), min(y1, tr[1]), max(x2, br[0]), max(y2, bl[1])}
	}
	return b
}

// Intersect is what the boxes have in common.
func (b Bounds) Intersect(o Bounds) Bounds {
	return Bounds{max(b[0], o[0]), max(b[1], o[1]), min(b[2], o[2]), min(b[3], o[3])}
}

// Overlaps reports whether the boxes have an area in common.
func (b Bounds) Overlaps(o Bounds) bool {
	return b[0] < o[2] && b[2] > o[0] && b[1] < o[3] && b[3] > o[1]
}

// Roots are the elements that aren't in a frame, and the frames.
func Roots(elements []*Element) []*Element {
	frames := Map{}
	for _, e := range elements {
		if e.IsFrameLike() {
			frames[e.ID] = e
		}
	}
	var out []*Element
	for _, e := range elements {
		if frames[e.ID] != nil || frames.ContainingFrame(e) == nil {
			out = append(out, e)
		}
	}
	return out
}

// OverlappingFrame are the elements that can be seen in a frame. The label of
// an arrow is shown with the arrow.
func (m Map) OverlappingFrame(elements []*Element, frame *Element) []*Element {
	box := m.Bounds(frame)
	var out []*Element
	for _, e := range elements {
		target := e
		if c := m.Container(e); e.Type == Text && c != nil && c.Type == Arrow {
			target = c
		}
		elsewhere := target.FrameID != nil && *target.FrameID != "" && *target.FrameID != frame.ID
		if (!elsewhere || !m.IsFrameClippable(target)) && m.Bounds(target).Overlaps(box) {
			out = append(out, e)
		}
	}
	return out
}
