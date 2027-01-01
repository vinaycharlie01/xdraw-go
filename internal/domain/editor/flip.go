package editor

import (
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// CanFlip tells whether there is something to mirror.
func (e *Editor) CanFlip() bool { return len(e.now.selected) > 0 }

// Flip mirrors what is selected about its middle: Across swaps left and right,
// and Down top and bottom. It ports actionFlip.ts.
func (e *Editor) Flip(axis Axis) {
	if e.busy() || e.writing != nil || !e.CanFlip() {
		return
	}
	ids := e.moved(e.now.elements)
	flipped := func() []*element.Element {
		return slices.DeleteFunc(slices.Clone(e.now.elements), func(el *element.Element) bool { return !ids[el.ID] })
	}
	if all(flipped(), func(el *element.Element) bool {
		return el.Type == element.Arrow && (el.StartBinding != nil || el.EndBinding != nil)
	}) { // they have to stay where they are
		e.turnAround(ids)
		e.capture()
		return
	}
	before := e.byID()
	var parts, boxed []*element.Element // what is mirrored, and what counts for the box
	for _, el := range flipped() {
		container := before.Container(el)
		wedge := container != nil && container.IsWedge()
		if container == nil || wedge {
			parts = append(parts, el) // other labels are laid out again
		}
		if !wedge {
			boxed = append(boxed, el)
		}
	}
	box := before.CommonBounds(boxed)
	if box[0] == box[2] || box[1] == box[3] {
		return
	}
	flip := geom.Point{1, 1}
	flip[axis] = -1
	e.scale(before, parts, scaling{anchor: box.Center(), scale: geom.Point{1, 1}, flip: flip, most: 1, keep: true, center: true, side: "nw"})

	// arrows can be shorter or longer now, but the middle stays
	now := e.byID()
	for i, el := range boxed {
		boxed[i] = now[el.ID]
	}
	was, is := box.Center(), now.CommonBounds(boxed).Center()
	if off := geom.VectorFrom(was, is); off != (geom.Vector{}) {
		e.change(func(el *element.Element) bool {
			el.X, el.Y = el.X+off[0], el.Y+off[1]
			return ids[el.ID]
		})
	}
	e.capture()
}

// turnAround swaps the heads of arrows.
func (e *Editor) turnAround(ids map[string]bool) {
	e.change(func(el *element.Element) bool {
		el.StartArrowhead, el.EndArrowhead = el.EndArrowhead, el.StartArrowhead
		return ids[el.ID]
	})
	for _, el := range e.now.elements {
		if ids[el.ID] && el.Elbowed {
			e.reroute(el.ID)
		}
	}
}
