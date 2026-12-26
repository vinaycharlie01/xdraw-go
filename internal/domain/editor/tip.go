package editor

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// This ports App.arrowText.ts: a text that is written at the end of an arrow is
// attached to it, and the arrow stays where it is.

// wrapFrom is how far a new text is dragged, in pixels, to get a fixed width.
const wrapFrom = 36

// tip is an end of an arrow.
type tip struct {
	arrow *element.Element
	end   end
	at    geom.Point // on the canvas
}

// label is where a text at the end belongs. The arrow keeps its distance by the
// width of the stroke that the text has, not by its own.
func (t tip) label(m element.Map, stroke float64) (element.Tip, bool) {
	gap := 0.0 // an elbow arrow goes up to the text
	if !t.arrow.Elbowed {
		gap = (&element.Element{StrokeWidth: stroke}).BindingGap()
	}
	return element.LabelTip(t.at, onCanvas(m, t.arrow, t.arrow.Points[t.end.neighbour(t.arrow)]), gap)
}

// TipAt returns the free end of an arrow, on the canvas, that a click with the
// text tool would write at.
func (e *Editor) TipAt(at geom.Point, m Modifiers) (geom.Point, bool) {
	if e.tools.Active.Type != tool.Text || e.busy() || e.writing != nil || e.Panning() {
		return geom.Point{}, false
	}
	t, ok := e.tipAt(e.view.Scene(at), m)
	return t.at, ok
}

// tipAt finds the free end of an arrow at a place, unless something else lies
// over it. Ctrl keeps arrows from being attached, here as elsewhere.
func (e *Editor) tipAt(p geom.Point, held Modifiers) (tip, bool) {
	if held.Ctrl {
		return tip{}, false
	}
	m := e.byID()
	for i, el := range slices.Backward(e.now.elements) {
		if el.Type != element.Arrow || el.Locked || len(el.Points) < 2 {
			continue
		}
		for _, n := range [2]end{endEnd, startEnd} {
			if *n.binding(el) != nil {
				continue
			}
			t := tip{el, n, onCanvas(m, el, el.Points[n.index(el)])}
			if geom.Distance(p, t.at)*e.view.Zoom >= PointSize+1 {
				continue
			}
			if _, ok := t.label(m, 0); ok {
				return t, e.foremost(m, p, func(el *element.Element) bool { return el.Type != element.Text || m.Container(el) == nil }) <= i
			}
		}
	}
	return tip{}, false
}

// foremost is the position of the topmost element at a place among those that
// count, or -1. One that is only close gives way to the next.
func (e *Editor) foremost(m element.Map, p geom.Point, counts func(*element.Element) bool) int {
	first := -1
	for i, el := range slices.Backward(e.now.elements) {
		if !counts(el) || !e.hits(m, el, p) {
			continue
		}
		if first >= 0 || e.hitsWithin(m, el, p, 0.5) {
			return i
		}
		first = i
	}
	return first
}

// labelling writes a text at the end of an arrow. Dragging gives it a width.
func (e *Editor) labelling(t tip) gesture {
	el := e.newText(t.at)
	place, _ := t.label(e.byID(), el.StrokeWidth)
	el.X, el.Y = place.Anchor[0], place.Anchor[1] // a frame there takes it in
	el.TextAlign, el.VerticalAlign = place.Align, place.VerticalAlign
	e.place(el)
	e.selectOnly(nil)
	least, _ := e.measure("", el)
	e.changeOne(el.ID, func(el *element.Element) {
		el.Width = least
		el.X -= place.Side[0] * el.Width
		el.Y -= place.Side[1] * el.Height
	})
	least += 2 * labelPadding
	e.bind(t.arrow.ID, t.end, place.Bind(el))
	id := el.ID
	move := func(at geom.Point, _ Modifiers) {
		// only away from the arrow, and to both sides if it is centered
		far, share := e.view.Scene(at)[0]-place.Anchor[0], 1.0
		switch place.Side[0] {
		case 0:
		case 1:
			far = -far
		default:
			far, share = math.Abs(far), 2
		}
		e.changeOne(id, func(el *element.Element) {
			el.Width = math.Max(share*far, least)
			el.X = place.Anchor[0] - place.Side[0]*el.Width
			if far*e.view.Zoom > wrapFrom {
				el.AutoResize = false
			}
		})
	}
	return gesture{move: move, up: func(geom.Point, Modifiers) { e.writing = &writing{id: id} }}
}
