package editor

import (
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// Touching tells whether a selection box selects what it touches, and not only
// what it holds.
func (e *Editor) Touching() bool { return e.touching }

// ToggleTouching changes what a selection box selects.
func (e *Editor) ToggleTouching() {
	e.touching = !e.touching
	e.revision++
}

// boxed draws the selection box, and returns what it selects. It ports
// elementsOverlappingBBox.
func (e *Editor) boxed(from, to geom.Point) map[string]bool {
	box := element.Bounds{min(from[0], to[0]), min(from[1], to[1]), max(from[0], to[0]), max(from[1], to[1])}
	e.box = &box
	all, ids := e.byID(), map[string]bool{}
	counts := func(el *element.Element) bool { return !el.Locked && el.ContainerID == nil }
	for _, el := range e.now.elements {
		if counts(el) && selects(all, el, box, e.touching) {
			ids[el.ID] = true
		}
	}
	for _, el := range e.now.elements { // what is in a frame goes with it
		if el.FrameID != nil && ids[*el.FrameID] {
			delete(ids, el.ID)
		}
	}
	whole := map[string]bool{} // whether the box selects a group
	for _, el := range e.now.elements {
		n := len(el.GroupIDs)
		if n == 0 || !counts(el) {
			continue
		}
		name := el.GroupIDs[n-1]
		if was, ok := whole[name]; !ok {
			whole[name] = ids[el.ID]
		} else if e.touching { // one element is enough, or else all have to be in it
			whole[name] = was || ids[el.ID]
		} else {
			whole[name] = was && ids[el.ID]
		}
	}
	for _, el := range e.now.elements {
		if n := len(el.GroupIDs); n > 0 && counts(el) {
			if whole[el.GroupIDs[n-1]] {
				ids[el.ID] = true
			} else {
				delete(ids, el.ID)
			}
		}
	}
	return ids
}

// selects tells whether a box selects an element: it holds what can be seen of
// it, or touches it if that is enough.
func selects(m element.Map, el *element.Element, box element.Bounds, touching bool) bool {
	half := el.StrokeWidth / 2
	b := m.VisibleBounds(el)
	b = element.Bounds{b[0] - half, b[1] - half, b[2] + half, b[3] + half}
	var label *element.Bounds
	if text := m.BoundText(el); text != nil && el.Type == element.Arrow {
		p := m.LabelPosition(el, text)
		label = &element.Bounds{p[0], p[1], p[0] + text.Width, p[1] + text.Height}
	}
	if frame := m.ContainingFrame(el); frame != nil && m.IsFrameClippable(el) && m.Bounds(el).Overlaps(m.Bounds(frame)) {
		b = b.Intersect(m.Bounds(frame))
	}
	whole := b
	if label != nil {
		whole = b.Union(*label)
	}
	switch {
	case box[0] <= whole[0] && box[1] <= whole[1] && whole[2] <= box[2] && whole[3] <= box[3]:
		return true
	case !touching:
		return false
	case label != nil && box.Overlaps(*label):
		return true
	}
	return box.Overlaps(b) && (marksIn(m, el, box) || crosses(m, el, box, half))
}

// marksIn tells whether a point of a line, or the middle of a side of a shape,
// is in a box. The middles are turned twice, as in the React app.
func marksIn(m element.Map, el *element.Element, box element.Bounds) bool {
	inBox := func(p geom.Point) bool {
		return geom.IsWithinBounds(geom.Point{box[0], box[1]}, p, geom.Point{box[2], box[3]})
	}
	if el.IsLinear() || el.Type == element.FreeDraw {
		return slices.ContainsFunc(el.Points, func(p geom.Point) bool { return inBox(onCanvas(m, el, p)) })
	}
	if el.IsWedge() {
		return false
	}
	x1, y1, x2, y2 := el.X, el.Y, el.X+el.Width, el.Y+el.Height
	x, y := (x1+x2)/2, (y1+y2)/2
	center := m.Center(el)
	return slices.ContainsFunc([]geom.Point{{x, y1}, {x2, y}, {x, y2}, {x1, y}}, func(p geom.Point) bool {
		return inBox(p.Rotate(center, el.Angle).Rotate(center, el.Angle))
	})
}

// crosses tells whether an edge of a box crosses the outline of an element.
func crosses(m element.Map, el *element.Element, box element.Bounds, offset float64) bool {
	a, b, c, d := geom.Point{box[0], box[1]}, geom.Point{box[2], box[1]}, geom.Point{box[2], box[3]}, geom.Point{box[0], box[3]}
	edges := []geom.Segment{{a, b}, {b, c}, {c, d}, {d, a}}
	if !el.IsLinear() && el.Type != element.FreeDraw {
		return slices.ContainsFunc(edges, func(l geom.Segment) bool { return len(m.Crossings(el, l, offset)) > 0 })
	}
	line := outlined{shape: outline(m, el)}
	line.sides = line.polygon()
	return slices.ContainsFunc(edges, func(l geom.Segment) bool { return line.touches(l, geom.Precision) })
}
