// Package snap finds what elements are lined up with while they are moved,
// resized or drawn: the edges and middles of others, and gaps of the same size.
// It ports packages/xdraw/snapping.ts.
//
// Everything is in units of the canvas. Both axes work the same, so most of it
// is written once, for axis 0, which is x, or 1, which is y.
package snap

import (
	"cmp"
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// Distance is how close, in pixels, something has to be to snap.
const Distance = 8

// Kind says how a line is drawn.
type Kind int

const (
	// Aligned goes through all of its points, which are lined up.
	Aligned Kind = iota
	// Pointing goes from a point to the pointer.
	Pointing
	// Spaced spans a gap that is as wide as another.
	Spaced
)

// Line shows what was snapped to.
type Line struct {
	Kind   Kind
	Points []geom.Point // in order; two unless it is Aligned
	Axis   int          // along which a gap is measured
}

// Equal tells whether two lines look the same.
func (l Line) Equal(o Line) bool {
	return l.Kind == o.Kind && l.Axis == o.Axis && slices.Equal(l.Points, o.Points)
}

// round gets rid of what calculating adds, so that places can be compared.
func round(x float64) float64 {
	const parts = 1e6
	return jsnum.Round(x*parts) / parts
}

func roundPoint(p geom.Point) geom.Point { return geom.Point{round(p[0]), round(p[1])} }

func roundBounds(b element.Bounds) element.Bounds {
	for i := range b {
		b[i] = round(b[i])
	}
	return b
}

// at is a point that has one coordinate on an axis and the other on the other.
func at(axis int, on, across float64) geom.Point {
	var p geom.Point
	p[axis], p[1-axis] = on, across
	return p
}

func along(b element.Bounds, axis int) geom.Range { return geom.Range{b[axis], b[axis+2]} }

func moved(b element.Bounds, by geom.Vector) element.Bounds {
	return element.Bounds{b[0] + by[0], b[1] + by[1], b[2] + by[0], b[3] + by[1]}
}

// Corners are the corners of a box.
func Corners(b element.Bounds) []geom.Point {
	return []geom.Point{{b[0], b[1]}, {b[2], b[1]}, {b[0], b[3]}, {b[2], b[3]}}
}

// spots are the places of an element, or of several as a whole, that are lined
// up with others.
func spots(all element.Map, elements []*element.Element, by geom.Vector) []geom.Point {
	var out []geom.Point
	if len(elements) == 1 {
		el := elements[0]
		b, center := all.Box(el), all.Center(el)
		if el.Type == element.Diamond || el.Type == element.Ellipse {
			out = []geom.Point{{b[0], center[1]}, {center[0], b[1]}, {b[2], center[1]}, {center[0], b[3]}}
		} else {
			out = Corners(b)
		}
		for i := range out {
			out[i] = out[i].Rotate(center, el.Angle)
		}
		out = append(out, center)
	} else {
		b := element.NewMap(elements).CommonBounds(elements)
		out = append(Corners(b), b.Center())
	}
	for i := range out {
		out[i] = roundPoint(out[i].Translate(by))
	}
	return out
}

// Spots are the places of each element that a new one can start at.
func Spots(all element.Map, elements []*element.Element) []geom.Point {
	const each = 5
	out := make([]geom.Point, 0, each*len(elements))
	for _, el := range elements {
		out = append(out, spots(all, []*element.Element{el}, geom.Vector{})...)
	}
	return out
}

// gap is the room between two boxes that lie side by side.
type gap struct {
	first, second element.Bounds
	overlap       geom.Range // of their sides that face each other
	size          float64
}

// References are what can be snapped to.
type References struct {
	points []geom.Point
	gaps   [2][]gap
}

// NewReferences prepares elements to snap to. A group counts as one of them.
func NewReferences(all element.Map, elements []*element.Element) *References {
	r := &References{}
	var boxes []element.Bounds
	for _, group := range groups(all, elements) {
		if len(group) == 1 && all.Container(group[0]) != nil {
			continue // a label belongs to its shape
		}
		r.points = append(r.points, spots(all, group, geom.Vector{})...)
		boxes = append(boxes, roundBounds(element.NewMap(group).CommonBounds(group)))
	}
	for axis := range r.gaps {
		slices.SortStableFunc(boxes, func(a, b element.Bounds) int { return cmp.Compare(a[axis], b[axis]) })
		for i, a := range boxes {
			for _, b := range boxes[i+1:] {
				overlap, ok := along(a, 1-axis).Intersection(along(b, 1-axis))
				if ok && a[axis+2] < b[axis] {
					r.gaps[axis] = append(r.gaps[axis], gap{first: a, second: b, overlap: overlap, size: b[axis] - a[axis+2]})
				}
			}
		}
	}
	return r
}

// groups puts elements of the same outermost group together, and labels with
// what they are on.
func groups(all element.Map, elements []*element.Element) [][]*element.Element {
	places := map[string]int{}
	var out [][]*element.Element
	for _, el := range elements {
		name := el.ID
		if n := len(el.GroupIDs); n > 0 {
			name = el.GroupIDs[n-1]
		}
		i, ok := places[name]
		if !ok {
			i = len(out)
			places[name], out = i, append(out, nil)
		}
		if label := all.BoundText(el); label != nil {
			out[i] = append(out[i], label)
		}
		out[i] = append(out[i], el)
	}
	return out
}

// place is where an element is next to a gap that it leaves another one like.
type place int

const (
	between place = iota // in the middle of it
	before
	after
)

// match is something that is lined up, or nearly.
type match struct {
	offset     float64 // that is missing
	this, that geom.Point
	gap        *gap // if it isn't about the points
	place      place
}

// nearest are the closest matches on each axis.
type nearest struct {
	within  [2]float64
	matches [2][]match
}

func closest(within float64) *nearest { return &nearest{within: [2]float64{within, within}} }

// offer keeps a match if none is closer. It tells whether it did.
func (n *nearest) offer(axis int, m match) bool {
	off := math.Abs(m.offset)
	if off > n.within[axis] {
		return false
	}
	if off < n.within[axis] {
		n.matches[axis] = n.matches[axis][:0]
	}
	n.within[axis] = off
	n.matches[axis] = append(n.matches[axis], m)
	return true
}

func (n *nearest) offset() geom.Vector {
	var by geom.Vector
	for axis, all := range n.matches {
		if len(all) > 0 {
			by[axis] = all[0].offset
		}
	}
	return by
}

func (n *nearest) points(these, those []geom.Point) {
	for _, this := range these {
		for _, that := range those {
			for axis := range this {
				n.offer(axis, match{offset: that[axis] - this[axis], this: this, that: that})
			}
		}
	}
}

func (n *nearest) spaces(box element.Bounds, r *References) {
	box = roundBounds(box)
	for axis, all := range r.gaps {
		size, middle := box[axis+2]-box[axis], (box[axis]+box[axis+2])/2
		for i := range all {
			g := &all[i]
			if !along(box, 1-axis).Overlaps(g.overlap) {
				continue
			}
			if g.size > size && n.offer(axis, match{offset: round(g.first[axis+2] + g.size/2 - middle), gap: g, place: between}) {
				continue
			}
			if n.offer(axis, match{offset: round(g.size - (box[axis] - g.second[axis+2])), gap: g, place: after}) {
				continue
			}
			n.offer(axis, match{offset: round(g.first[axis] - box[axis+2] - g.size), gap: g, place: before})
		}
	}
}

// aligned are the lines through the points that are lined up.
func (n *nearest) aligned() []Line {
	out := make([]Line, 0, len(n.matches))
	for axis, all := range n.matches {
		through := map[float64][]geom.Point{}
		var order []float64
		for _, m := range all {
			if m.gap != nil {
				continue
			}
			on := round(m.this[axis])
			if through[on] == nil {
				order = append(order, on)
			}
			through[on] = append(through[on], at(axis, on, round(m.this[1-axis])), at(axis, on, round(m.that[1-axis])))
		}
		for _, on := range order {
			points := through[on]
			slices.SortFunc(points, func(a, b geom.Point) int { return cmp.Compare(a[1-axis], b[1-axis]) })
			out = append(out, Line{Kind: Aligned, Points: slices.Compact(points)})
		}
	}
	return out
}

// spaced are the lines in the gaps that are the same.
func (n *nearest) spaced(box element.Bounds) []Line {
	var out []Line
	for axis, all := range n.matches {
		for _, m := range all {
			if m.gap == nil {
				continue
			}
			shared, ok := along(box, 1-axis).Intersection(m.gap.overlap)
			if !ok {
				continue
			}
			across := (shared[0] + shared[1]) / 2
			first, second := along(m.gap.first, axis), along(m.gap.second, axis)
			this := along(box, axis)
			spans := [2]geom.Range{{first[1], second[0]}}
			switch m.place {
			case between:
				spans = [2]geom.Range{{first[1], this[0]}, {this[1], second[0]}}
			case before:
				spans[1] = geom.Range{this[1], first[0]}
			case after:
				spans[1] = geom.Range{second[1], this[0]}
			}
			for _, span := range spans {
				line := Line{Kind: Spaced, Axis: axis, Points: []geom.Point{
					roundPoint(at(axis, span[0], across)), roundPoint(at(axis, span[1], across)),
				}}
				if !slices.ContainsFunc(out, line.Equal) {
					out = append(out, line)
				}
			}
		}
	}
	return out
}

// Move returns by how much to move elements so that they snap, if they would be
// moved by a distance, and what they are lined up with then.
func (r *References) Move(elements []*element.Element, by geom.Vector, within float64) (geom.Vector, []Line) {
	if len(elements) == 0 {
		return by, nil
	}
	all := element.NewMap(elements)
	box := all.CommonBounds(elements)
	find := func(within float64) *nearest {
		n := closest(within)
		n.points(spots(all, elements, by), r.points)
		n.spaces(moved(box, by), r)
		return n
	}
	by = geom.Vector(roundPoint(geom.Point(by)))
	by = geom.Vector(roundPoint(geom.Point(by.Add(find(within).offset()))))
	n := find(0)
	return by, append(n.aligned(), n.spaced(moved(box, by))...)
}

// Pull returns by how much to move points so that one of them snaps.
func (r *References) Pull(points []geom.Point, within float64) geom.Vector {
	n := closest(within)
	n.points(points, r.points)
	return n.offset()
}

// Lines are what a box is lined up with.
func (r *References) Lines(box element.Bounds) []Line {
	n := closest(0)
	n.points(Corners(roundBounds(box)), r.points)
	return n.aligned()
}

// Pointer returns by how much the pointer is off the closest spots, and the
// lines to them.
func Pointer(p geom.Point, spots []geom.Point, within float64) (geom.Vector, []Line) {
	n := closest(within)
	n.points([]geom.Point{p}, spots)
	var lines []Line
	for axis, all := range n.matches {
		for _, m := range all {
			lines = append(lines, Line{Kind: Pointing, Points: []geom.Point{m.that, at(axis, m.that[axis], p[1-axis])}})
		}
	}
	return n.offset(), lines
}
