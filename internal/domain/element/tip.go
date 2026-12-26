package element

import (
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// Tip is where a text belongs that labels an end of an arrow.
type Tip struct {
	Anchor               geom.Point // where the side of the text is that the arrow meets
	Side                 geom.Point // that side, in sizes of the text
	Align, VerticalAlign string     // they keep the side in place while the text grows
}

// LabelTip places a text at an end of an arrow so that the arrow stays as it
// is: beyond the end, on the side that the arrow already points at. The gap is
// what is left between them. An end that is where the point next to it is has no
// direction, and gets no text. It ports getTextBindingForArrowEndpoint.
func LabelTip(end, neighbour geom.Point, gap float64) (Tip, bool) {
	if end.Equal(neighbour, geom.Precision) {
		return Tip{}, false
	}
	dx, dy := end[0]-neighbour[0], end[1]-neighbour[1]
	length := math.Hypot(dx, dy)
	// An arrow is cut off where its own line meets the text with the gap around
	// it, so the anchor is further along that line, not straight away from the
	// side. Otherwise a slanted arrow would move with the first letter.
	along := gap / (math.Max(math.Abs(dx), math.Abs(dy)) / length)
	t := Tip{Anchor: geom.Point{end[0] + dx/length*along, end[1] + dy/length*along}}
	switch {
	case math.Abs(dx) >= math.Abs(dy) && dx >= 0:
		t.Side, t.Align, t.VerticalAlign = geom.Point{0, 0.5}, "left", "middle"
	case math.Abs(dx) >= math.Abs(dy):
		t.Side, t.Align, t.VerticalAlign = geom.Point{1, 0.5}, "right", "middle"
	case dy >= 0:
		t.Side, t.Align, t.VerticalAlign = geom.Point{0.5, 0}, "center", "top"
	default:
		t.Side, t.Align, t.VerticalAlign = geom.Point{0.5, 1}, "center", "bottom"
	}
	return t, true
}

// Bind is the binding of the arrow to the text.
func (t Tip) Bind(text *Element) *Binding {
	return &Binding{ElementID: text.ID, FixedPoint: normalFocus(t.Side), Mode: Orbit}
}
