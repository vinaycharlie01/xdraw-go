package editor

import (
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// This ports the other part of App.arrowText.ts: the label of an arrow is
// dragged along it.

// slideFrom is how far a label is dragged before it moves, in pixels, so that a
// click doesn't move it off the middle.
const slideFrom = 10

// Slides tells whether dragging from a place moves the label of an arrow.
func (e *Editor) Slides(at geom.Point) bool {
	if e.tools.Active.Type != tool.Selection || e.busy() {
		return false
	}
	_, _, ok := e.labelAt(e.view.Scene(at))
	return ok
}

// Sliding tells whether the label of an arrow is being dragged.
func (e *Editor) Sliding() bool { return e.Pressed() && e.gesture.slides && e.stirred }

// labelAt finds the label of the selected arrow at a place, unless something
// else lies over it. It ports isBoundTextGrabbable.
func (e *Editor) labelAt(p geom.Point) (arrow, label *element.Element, ok bool) {
	selected := e.Selection()
	if len(selected) != 1 || selected[0].Type != element.Arrow || selected[0].Locked {
		return nil, nil, false
	}
	m := e.byID()
	arrow = selected[0]
	label = m.BoundText(arrow)
	if label == nil || clipped(m, label, p) || !within(m, label, p, e.threshold(arrow)/2) {
		return nil, nil, false
	}
	for _, el := range slices.Backward(e.now.elements) {
		switch {
		case el.ID == arrow.ID:
			return arrow, label, true
		case el.Locked || el.Type == element.Text && m.Container(el) != nil:
		case e.hits(m, el, p):
			return nil, nil, false
		}
	}
	return nil, nil, false
}

// sliding drags the label of the selected arrow along it, if it is pressed.
func (e *Editor) sliding(from geom.Point, m Modifiers) (gesture, bool) {
	arrow, label, ok := e.labelAt(from)
	if !ok || m.Alt { // that copies the arrow
		return gesture{}, false
	}
	center := geom.Point{label.X + label.Width/2, label.Y + label.Height/2}
	off := geom.VectorFrom(center, from)
	id, moved := arrow.ID, false
	return gesture{
		slides: true,
		move: func(at geom.Point, _ Modifiers) {
			p := e.view.Scene(at)
			if !moved && geom.Distance(p, from)*e.view.Zoom < slideFrom {
				return
			}
			all := e.byID()
			along, ok := all.Path(all[id]).Closest(p.Translate(off))
			if !ok {
				return
			}
			moved = true
			e.changeOne(label.ID, func(el *element.Element) {
				el.LabelPosition = &along
				place := all.LabelPosition(all[id], el)
				el.X, el.Y = place[0], place[1]
			})
		},
		up: func(_ geom.Point, m Modifiers) {
			if !moved {
				e.clicked(from, m)
			}
			e.capture()
		},
	}, true
}

// clicked is a click on the selected line where dragging would change it: Shift
// lets go of it, and on its label it starts typing. It ports
// handleSelectionOnPointerUp for it.
func (e *Editor) clicked(p geom.Point, m Modifiers) {
	if e.Edited() != nil {
		return // it would be left by accident
	}
	if m.Shift {
		e.selectOnly(nil)
		return
	}
	if arrow, _, ok := e.labelAt(p); ok && m == (Modifiers{}) {
		e.selectOnly(nil)
		e.writeIn(arrow)
	}
}
