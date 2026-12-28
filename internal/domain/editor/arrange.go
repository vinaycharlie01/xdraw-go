package editor

import (
	"cmp"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// Axis is a direction in which elements are arranged.
type Axis int

// The axes. They are places in a geom.Point.
const (
	Across Axis = iota
	Down
)

// Edge is the part of elements that is put in line.
type Edge int

// The edges, for either axis.
const (
	Start Edge = iota // left or top
	Middle
	End // right or bottom
)

// edges are what the arrow keys align.
var edges = map[string]struct {
	axis Axis
	to   Edge
}{
	"ArrowLeft": {Across, Start}, "ArrowRight": {Across, End}, "ArrowUp": {Down, Start}, "ArrowDown": {Down, End},
}

// unit is what is arranged as one: a group, or an element, with labels.
type unit struct {
	elements []*element.Element
	box      element.Bounds
}

// units are the parts of the selection to arrange: the groups and the single
// elements, or what is directly in the group if only that is selected. It ports
// getSelectedElementsByGroup.
func (e *Editor) units() []unit {
	groups, m := e.SelectedGroups(), e.byID()
	selected := e.Selection()
	// a single group is taken apart
	apart := len(groups) == 1 && all(selected, func(el *element.Element) bool { return e.groupOf(el) == groups[0] })
	places := map[string]int{}
	var out []unit
	for _, el := range selected {
		name := el.ID
		if group := e.groupOf(el); slices.Contains(groups, group) {
			if name = group; apart {
				name = el.ID
				if i := slices.Index(el.GroupIDs, group); i > 0 {
					name = el.GroupIDs[i-1]
				}
			}
		}
		at, ok := places[name]
		if !ok {
			at = len(out)
			places[name] = at
			out = append(out, unit{})
		}
		out[at].elements = append(out[at].elements, el)
		if label := m.BoundText(el); label != nil {
			out[at].elements = append(out[at].elements, label)
		}
	}
	for i := range out {
		out[i].box = m.CommonBounds(out[i].elements)
	}
	return out
}

// framed tells whether a frame is selected. The panel then has no buttons to
// arrange things, but the keys do it.
func (e *Editor) framed() bool {
	return slices.ContainsFunc(e.Selection(), (*element.Element).IsFrameLike)
}

// CanAlign tells whether there is something to align.
func (e *Editor) CanAlign() bool { return !e.framed() && len(e.units()) > 1 }

// CanDistribute tells whether there is something to distribute.
func (e *Editor) CanDistribute() bool { return !e.framed() && len(e.units()) > 2 }

// Align puts an edge or the middle of what is selected in line. It ports
// alignElements.
func (e *Editor) Align(axis Axis, to Edge) {
	units := e.units()
	if e.occupied() || len(units) < 2 {
		return
	}
	box := around(units)
	at := func(b element.Bounds) float64 {
		switch to {
		case Start:
			return b[axis]
		case End:
			return b[axis+2]
		default:
			return (b[axis] + b[axis+2]) / 2
		}
	}
	for _, u := range units {
		e.shiftUnit(u, axis, at(box)-at(u.box))
	}
	e.capture()
}

// Distribute puts the same distance between all that is selected, or between the
// middles if there is no room for that. It ports distributeElements.
func (e *Editor) Distribute(axis Axis) {
	units := e.units()
	if e.occupied() || len(units) < 3 {
		return
	}
	box := around(units)
	size := func(b element.Bounds) float64 { return b[axis+2] - b[axis] }
	middle := func(u unit) float64 { return (u.box[axis] + u.box[axis+2]) / 2 }
	slices.SortStableFunc(units, func(a, b unit) int { return cmp.Compare(middle(a), middle(b)) })
	room := size(box)
	for _, u := range units {
		room -= size(u.box)
	}
	between := float64(len(units) - 1)
	if room < 0 {
		first := slices.IndexFunc(units, func(u unit) bool { return u.box[axis] == box[axis] })
		last := slices.IndexFunc(units, func(u unit) bool { return u.box[axis+2] == box[axis+2] })
		at, step := middle(units[first]), (middle(units[last])-middle(units[first]))/between
		for i, u := range units {
			if i != first && i != last {
				at += step
				e.shiftUnit(u, axis, at-middle(u))
			}
		}
	} else {
		at := box[axis]
		for _, u := range units {
			e.shiftUnit(u, axis, at-u.box[axis])
			at += room/between + size(u.box)
		}
	}
	e.capture()
}

// around is the box around all units.
func around(units []unit) element.Bounds {
	box := units[0].box
	for _, u := range units[1:] {
		box = box.Union(u.box)
	}
	return box
}

// shiftUnit moves elements together, with what is in frames. The arrows that end at them follow.
func (e *Editor) shiftUnit(u unit, axis Axis, by float64) {
	if by == 0 {
		return
	}
	ids, move := setOf(u.elements...), geom.Vector{}
	for _, el := range e.now.elements {
		if el.FrameID != nil && ids[*el.FrameID] && !e.now.selected[el.ID] {
			ids[el.ID] = true
		}
	}
	move[axis] = by
	e.change(func(el *element.Element) bool {
		if !ids[el.ID] {
			return false
		}
		el.X, el.Y = el.X+move[0], el.Y+move[1]
		return true
	})
	e.follow(ids)
}

// occupied tells whether something is going on that the selected elements have to
// be left alone for.
func (e *Editor) occupied() bool { return e.busy() || e.writing != nil || e.Edited() != nil }
