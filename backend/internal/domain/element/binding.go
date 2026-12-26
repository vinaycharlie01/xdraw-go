package element

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

// The modes of a binding. An end that orbits a shape stops at its outline, and
// one that is inside goes up to the place it is bound to.
const (
	Orbit  = "orbit"
	Inside = "inside"
)

const (
	// bindingGap is between an outline and an arrow.
	bindingGap = 5
	// leastShape is the size below which shapes are bound to at their center.
	leastShape = 1
	// farthest is where the place on a shape can be, in sizes of the shape.
	farthest = 10
)

// BindingGap is how far from the outline of a shape an arrow ends.
func (e *Element) BindingGap() float64 { return bindingGap + e.StrokeWidth/2 }

// Focus is the place on a shape that an arrow is bound to.
func (m Map) Focus(e *Element, b *Binding) geom.Point {
	at := normalFocus(b.FixedPoint)
	return geom.Point{e.X + at[0]*e.Width, e.Y + at[1]*e.Height}.Rotate(m.Center(e), e.Angle)
}

// normalFocus keeps a place from being too far away, or right in the middle,
// where an arrow wouldn't know its side.
func normalFocus(p geom.Point) geom.Point {
	for i := range p {
		p[i] = geom.Clamp(p[i], -farthest, farthest)
		if math.Abs(p[i]-0.5) < 0.0001 {
			p[i] = 0.5001
		}
	}
	return p
}

// BindingAt binds to a place on a shape.
func (m Map) BindingAt(e *Element, p geom.Point, mode string) *Binding {
	b := &Binding{ElementID: e.ID, Mode: mode, FixedPoint: geom.Point{0.5, 0.5}}
	if e.Width >= leastShape && e.Height >= leastShape {
		p = p.Rotate(m.Center(e), -e.Angle)
		gap := e.BindingGap()
		b.FixedPoint = geom.Point{(p[0] - e.X) / math.Max(e.Width, gap), (p[1] - e.Y) / math.Max(e.Height, gap)}
	}
	b.FixedPoint = normalFocus(b.FixedPoint)
	return b
}
