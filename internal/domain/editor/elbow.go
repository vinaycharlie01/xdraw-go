package editor

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/elbow"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// leastSegment is the length below which a part of an elbow arrow has no
// handle, in pixels.
const leastSegment = PointSize / 2

// route changes an elbow arrow, and finds a new way for it.
func (e *Editor) route(id string, c elbow.Change, o elbow.Options) {
	m := e.byID()
	e.changeOne(id, func(el *element.Element) { elbow.Update(m, el, c, o) })
	e.relabel(id)
}

// reroute finds a new way for an elbow arrow between the ends it has, or where
// it is bound.
func (e *Editor) reroute(id string) {
	points := e.find(id).Points
	e.route(id, elbow.Change{Points: []geom.Point{points[0], points[len(points)-1]}}, elbow.Options{})
}

// tidyAround joins what became straight of the elbow arrows bound to a shape.
func (e *Editor) tidyAround(shape *element.Element) {
	for _, el := range e.now.elements {
		if el.IsElbowArrow() && len(el.FixedSegments) > 0 &&
			slices.ContainsFunc(shape.BoundElements, func(b element.BoundElement) bool { return b.ID == el.ID }) {
			e.route(el.ID, elbow.Change{}, elbow.Options{})
		}
	}
}

// enclosing are the shapes around the place where an end of an elbow arrow is
// pressed. The end can be put anywhere in those, and not only on their outline.
// It ports getElbowDragEnclosingIds.
func (e *Editor) enclosing(p geom.Point, b *element.Binding) map[string]bool {
	m, out := e.byID(), map[string]bool{}
	var start *element.Element
	if b != nil {
		start = m[b.ElementID]
	} else {
		start = e.attachableAt(m, p)
	}
	if start == nil {
		return out
	}
	frame := ""
	for _, el := range slices.Backward(e.now.elements) {
		switch {
		case frame != "" && (el.FrameID == nil || *el.FrameID != frame) || !el.Attachable():
		case el.IsFrameLike():
			if el.Hides() && within(m, el, p, 0) {
				frame = el.ID
			}
		case el.Locked || !m.Surrounds(el, p):
		case el.ID == start.ID:
			if b == nil || b.Mode != orbit {
				out[el.ID] = true
			}
		case insideOf(m, start, el):
			out[el.ID] = true
		}
	}
	return out
}

// insideOf reports whether a shape is in another one, but for a small part.
func insideOf(m element.Map, inner, outer *element.Element) bool {
	const part = 20
	in := math.Max(inner.Width, inner.Height) / part
	x1, y1, x2, y2 := inner.X+in, inner.Y+in, inner.X+inner.Width-in, inner.Y+inner.Height-in
	corners := []geom.Point{{x1, y1}, {x2, y1}, {x2, y2}, {x1, y2}}
	if inner.Type == element.Diamond || inner.Type == element.Ellipse {
		x, y := inner.X+inner.Width/2, inner.Y+inner.Height/2
		corners = []geom.Point{{x, y1}, {x2, y}, {x, y2}, {x1, y}}
	}
	center := m.Center(inner)
	return !slices.ContainsFunc(corners, func(p geom.Point) bool { return !m.Surrounds(outer, p.Rotate(center, inner.Angle)) })
}

// elbowHolds decides what an end of an elbow arrow at a place is bound to. It
// ports bindingStrategyForElbowArrowEndpointDragging.
func (e *Editor) elbowHolds(m element.Map, arrow *element.Element, n end, at geom.Point, k keys, d *pull) [2]hold {
	var out [2]hold
	out[n].set = true
	if !k.free {
		if hit := e.attachableAt(m, at); hit != nil {
			out[n] = hold{true, hit, orbit, at}
			if (k.inside || d.enclosing[hit.ID]) && m.Surrounds(hit, at) {
				out[n].mode = inside
			}
		}
	}
	if b := arrow.StartBinding; d.drawn && n == endEnd && !d.inside && b != nil && b.Mode == inside {
		// it orbits the shape it starts in once it leaves that
		if shape := m[b.ElementID]; shape != nil && !m.Surrounds(shape, at) {
			out[startEnd] = hold{true, shape, orbit, at}
		}
	}
	return out
}

// pullElbow is pullEnd for an elbow arrow, which is only bound once it is
// dropped.
func (e *Editor) pullElbow(id string, n end, at geom.Point, k keys, d *pull) {
	m := e.byID()
	arrow := m[id]
	holds := e.elbowHolds(m, arrow, n, at, k, d)
	within := holds[n].mode == inside
	o := elbow.Options{Dragging: true, Free: k.free, NoMiddles: !k.snaps(), At: func(p geom.Point) *element.Element {
		return e.attachableNear(m, p, attachFrom)
	}}
	o.Inside[n] = &within
	if holds[n.other()].mode == orbit {
		no := false
		o.Inside[n.other()] = &no
	}
	points := []geom.Point{arrow.Points[0], arrow.Points[len(arrow.Points)-1]}
	points[n] = geom.Point{at[0] - arrow.X, at[1] - arrow.Y}
	e.route(id, elbow.Change{Points: points}, o)
	if holds[n].to != nil {
		e.raise(id, holds[n].to)
	}
	e.suggest(holds[n].to, at, k.snaps() && !within)
}

// attachElbow is attach for an elbow arrow.
func (e *Editor) attachElbow(id string, n end, at geom.Point, k keys, d *pull) {
	m := e.byID()
	arrow, bound := m[id], false
	for i, h := range e.elbowHolds(m, arrow, n, at, k, d) {
		bound = bound || h.to != nil
		switch {
		case !h.set:
		case h.to == nil:
			e.bind(id, end(i), nil)
		case h.mode == inside:
			e.bind(id, end(i), m.BindingAt(h.to, onCanvas(m, arrow, arrow.Points[end(i).index(arrow)]), inside))
		default:
			e.bind(id, end(i), elbow.Bind(m, arrow, h.to, end(i) == endEnd, e.attachReach(), k.snaps()))
		}
	}
	if bound && len(arrow.Points) > 1 {
		e.reroute(id)
	}
}

// Segment is a part of the selected elbow arrow that can be moved.
type Segment struct {
	Index  int        // of the point it ends at
	Middle geom.Point // on the canvas
	Pinned bool       // by moving it
}

// Segments are the parts of the selected elbow arrow, if one is selected.
func (e *Editor) Segments() []Segment {
	selected := e.Selection()
	if len(selected) != 1 || !selected[0].IsElbowArrow() || selected[0].Locked {
		return nil
	}
	el := selected[0]
	var out []Segment
	for i := 1; i < len(el.Points); i++ {
		a, b := el.Points[i-1], el.Points[i]
		if geom.Distance(a, b)*e.view.Zoom < leastSegment {
			continue
		}
		middle := geom.Center(a, b)
		out = append(out, Segment{
			Index: i, Middle: geom.Point{el.X + middle[0], el.Y + middle[1]},
			Pinned: slices.ContainsFunc(el.FixedSegments, func(s element.FixedSegment) bool { return s.Index == i }),
		})
	}
	return out
}

func (e *Editor) segmentAt(p geom.Point) (Segment, bool) {
	points, _ := e.Points()
	near := func(at geom.Point) bool { return geom.Distance(at, p) < (PointSize+1)/e.view.Zoom }
	if slices.ContainsFunc(points, near) {
		return Segment{}, false
	}
	for _, s := range e.Segments() {
		if near(s.Middle) {
			return s, true
		}
	}
	return Segment{}, false
}

// moving drags a part of the selected elbow arrow. It ports moveFixedSegment.
func (e *Editor) moving(from geom.Point, index int) gesture {
	id, moved := e.Selection()[0].ID, false
	return gesture{
		move: func(at geom.Point, m Modifiers) {
			p, el := e.view.Scene(at), e.find(id)
			if !moved && geom.Distance(p, from)*e.view.Zoom < quickDrag || index >= len(el.Points) {
				return
			}
			moved = true
			p = e.onGrid(p, m)
			s := element.FixedSegment{Index: index, Start: el.Points[index-1], End: el.Points[index]}
			axis := 0
			if elbow.Level(s.Start, s.End) {
				axis = 1
			}
			to := geom.Point{p[0] - el.X, p[1] - el.Y}[axis]
			s.Start[axis], s.End[axis] = to, to
			segments := slices.DeleteFunc(slices.Clone(el.FixedSegments), func(s element.FixedSegment) bool { return s.Index == index })
			place := 0
			for place < len(segments) && segments[place].Index < index {
				place++
			}
			e.route(id, elbow.Change{Segments: slices.Insert(segments, place, s), Pinned: true}, elbow.Options{})
			if now := e.find(id).FixedSegments; place < len(now) {
				index = now[place].Index
			}
		},
		up: func(_ geom.Point, m Modifiers) {
			if moved {
				e.route(id, elbow.Change{}, elbow.Options{})
			} else {
				e.clicked(from, m)
			}
			e.capture()
		},
	}
}

// releaseSegment lets a part of the selected elbow arrow find its way again.
func (e *Editor) releaseSegment(p geom.Point) bool {
	s, ok := e.segmentAt(p)
	if !ok || !s.Pinned {
		return ok
	}
	el := e.Selection()[0]
	kept := slices.DeleteFunc(slices.Clone(el.FixedSegments), func(f element.FixedSegment) bool { return f.Index == s.Index })
	e.route(el.ID, elbow.Change{Segments: kept, Pinned: true}, elbow.Options{})
	e.capture()
	return true
}
