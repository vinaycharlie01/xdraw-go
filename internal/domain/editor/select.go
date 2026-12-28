package editor

import (
	"maps"
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

func (e *Editor) selecting(at, p geom.Point, m Modifiers) gesture {
	if g, ok := e.editing(at, p, m); ok {
		return g
	}
	if g, ok := e.handling(p, m); ok {
		return g
	}
	hit, onSelected, added := e.top(p), e.inSelection(p), false
	if locked := e.lockedAt(p); locked != nil {
		if e.now.locked != locked.ID {
			e.forgetLocked()
		}
		if !e.pressedSelected { // it covers the others
			hit = nil
		}
	} else {
		e.forgetLocked()
	}
	var next *element.Element // what an Alt+click selects
	if m.Alt && !m.Ctrl && !m.Shift {
		next = e.beneath(p)
	}
	if hit != nil && next == nil && e.now.entered != "" && !in(hit, e.now.entered) && !e.now.selected[hit.ID] && !m.Ctrl {
		e.selectOnly(nil)
	}
	switch {
	case next != nil:
	case hit == nil && !onSelected:
		return e.boxing(p, m)
	case hit != nil && m.Ctrl:
		added = !e.now.selected[hit.ID]
		e.single(hit)
	case hit != nil && !e.now.selected[hit.ID] && (m.Shift || !onSelected):
		ids := map[string]bool{}
		if m.Shift {
			ids = without(e.now.selected, nil)
		}
		ids[hit.ID] = true
		e.selectOnly(e.grouped(ids))
		added = true
	}

	if m.Ctrl {
		return e.boxingOver(at, p, hit, added)
	}

	pressed, before, dragged := e.source.Now(), e.now.elements, false
	var copied geom.Vector // how far the originals were moved when they were copied
	move := func(to geom.Point, m Modifiers) {
		distance := func() geom.Vector {
			by := geom.VectorFrom(e.view.Scene(to), p)
			if m.Shift {
				if math.Abs(by[0]) < math.Abs(by[1]) {
					by[0] = 0
				} else {
					by[1] = 0
				}
			}
			return e.snapMove(before, by.Add(copied), m)
		}
		if !dragged {
			need := float64(quickDrag)
			if e.source.Now().Sub(pressed) > heldAfter {
				need = heldDrag
			}
			if m.Alt {
				need = copyDrag
			}
			if geom.Distance(at, to) < need {
				return
			}
			dragged, e.dragging = true, true
			if m.Alt {
				originals := e.now.selected
				copied = distance()
				p = e.view.Scene(to)
				e.duplicate(geom.Vector{})
				before = e.now.elements
				e.move(before, copied)
				// from now on it snaps to where the copies are, not to the
				// originals, as in the React app
				e.guiding.refs = nil
				if e.snaps(m) {
					e.references(originals)
				}
				e.aimAt(e.goal(p))
				return
			}
		}
		e.aimAt(e.goal(e.view.Scene(to)))
		e.move(before, distance())
	}
	return gesture{move: move, up: func(to geom.Point, m Modifiers) {
		if dragged {
			e.moveToFrame(e.view.Scene(to))
			if hit != nil {
				e.tidyAround(e.find(hit.ID))
			}
			e.capture()
			return
		}
		switch {
		case next != nil:
			e.selectOnly(e.grouped(setOf(next)))
		case hit == nil:
			e.selectOnly(nil)
		case m.Shift && !added:
			e.selectOnly(without(e.now.selected, e.together(hit)))
		case !m.Shift && !added:
			e.selectOnly(e.grouped(setOf(hit)))
		}
		e.capture()
	}}
}

// boxing selects what is in a box.
func (e *Editor) boxing(from geom.Point, m Modifiers) gesture {
	kept := map[string]bool{}
	if m.Shift {
		kept = e.now.selected
	} else {
		e.selectOnly(nil)
	}
	return gesture{
		move: func(at geom.Point, _ Modifiers) {
			p := e.view.Scene(at)
			ids := without(kept, nil)
			maps.Copy(ids, e.boxed(from, p))
			e.selectOnly(e.grouped(ids))
		},
		up: func(geom.Point, Modifiers) {
			e.box = nil
			e.capture()
		},
	}
}

// moved are the elements that move with the selected ones: labels, and what is
// in frames.
func (e *Editor) moved(from []*element.Element) map[string]bool {
	ids := without(e.now.selected, nil)
	for _, el := range from {
		if el.FrameID != nil && e.now.selected[*el.FrameID] {
			ids[el.ID] = true
		}
	}
	for _, el := range from {
		if el.ContainerID != nil && ids[*el.ContainerID] {
			ids[el.ID] = true
		}
	}
	return ids
}

// move puts the selected elements where they were, moved by a distance.
func (e *Editor) move(from []*element.Element, by geom.Vector) {
	ids := e.moved(from)
	for _, el := range e.Selection() {
		if !el.IsElbowArrow() {
			continue
		}
		s, t := el.StartBinding, el.EndBinding
		if len(e.now.selected) == 1 && (s != nil || t != nil) {
			return // it stays with what it is bound to
		}
		if s != nil && t != nil && (!e.now.selected[s.ElementID] || !e.now.selected[t.ElementID]) {
			delete(ids, el.ID)
		}
	}
	if selected := e.Selection(); len(selected) == 1 && len(ids) == 1 && (selected[0].StartBinding != nil || selected[0].EndBinding != nil) &&
		math.Max(math.Abs(by[0]), math.Abs(by[1])) <= unties {
		return
	}
	e.shift(from, ids, by)
}

// shift moves elements from where they were. Arrows let go of what they leave,
// unless their frame takes them along.
func (e *Editor) shift(from []*element.Element, ids map[string]bool, by geom.Vector) {
	before, taken := element.NewMap(from), map[string]bool{}
	for _, el := range e.now.elements {
		if el.Type != element.Arrow || !ids[el.ID] || el.Locked {
			continue
		}
		for _, n := range [2]end{startEnd, endEnd} {
			b := *n.binding(el)
			switch {
			case b == nil || ids[b.ElementID]:
			case el.FrameID != nil && ids[*el.FrameID]:
				taken[el.ID] = true
			default:
				e.bind(el.ID, n, nil)
			}
		}
	}
	e.change(func(el *element.Element) bool {
		was := before[el.ID]
		if was == nil || el.Locked || !ids[el.ID] {
			return false
		}
		el.X, el.Y = was.X+by[0], was.Y+by[1]
		if taken[el.ID] {
			el.Points, el.Width, el.Height = was.Points, was.Width, was.Height
			el.FixedSegments, el.StartIsSpecial, el.EndIsSpecial = was.FixedSegments, was.StartIsSpecial, was.EndIsSpecial
		}
		return true
	})
	for id := range taken {
		e.fasten(id, false)
	}
	e.follow(ids)
}

// setOrigin gives a line points of which the first may have moved.
func setOrigin(el, was *element.Element, points []geom.Point) {
	first := points[0]
	el.X, el.Y = was.X+first[0], was.Y+first[1]
	for i := range points {
		points[i] = geom.Point{points[i][0] - first[0], points[i][1] - first[1]}
	}
	setPoints(el, points)
}

// frameAt is the frame that something new at a place goes into, or nil.
func (e *Editor) frameAt(p geom.Point) *element.Element { return e.frameFor(p, nil, nil) }

// frameFor is the frame that elements go into at a place, or nil: the topmost
// there, unless something else lies on it. Then it is the frame of that, or
// still the one the elements are in. It ports getTopLayerFrameAtSceneCoords.
func (e *Editor) frameFor(p geom.Point, moved map[string]bool, current *string) *element.Element {
	m, top := e.byID(), -1
	around := map[string]*element.Element{}
	for i, el := range e.now.elements {
		if el.IsFrameLike() && !el.Locked && within(m, el, p, 0) {
			top, around[el.ID] = i, el
		}
	}
	if top < 0 {
		return nil
	}
	for i, el := range slices.Backward(e.now.elements) {
		if i <= top {
			break
		}
		if moved[el.ID] || el.ContainerID != nil && moved[*el.ContainerID] || !e.hits(m, el, p) {
			continue
		}
		if el.IsFrameLike() && !el.Locked {
			break
		}
		if current != nil && around[*current] != nil {
			return around[*current]
		}
		if el.FrameID == nil {
			return nil
		}
		return around[*el.FrameID]
	}
	return e.now.elements[top]
}

// goal is the frame that the selected elements are dropped into at a place.
func (e *Editor) goal(at geom.Point) *element.Element {
	selected := e.Selection()
	if len(selected) == 0 || slices.ContainsFunc(selected, (*element.Element).IsFrameLike) {
		return nil
	}
	current := selected[0].FrameID
	for _, el := range selected {
		if !sameFrame(el.FrameID, current) {
			current = nil
		}
	}
	return e.frameFor(at, e.now.selected, current)
}

// TargetFrame is the frame to show, because what is dragged goes into it, or
// what is drawn or about to be. It is nil if there is none.
func (e *Editor) TargetFrame() *element.Element {
	if e.target == "" {
		return nil
	}
	return e.find(e.target)
}

func (e *Editor) aimAt(frame *element.Element) {
	id := ""
	if frame != nil {
		id = frame.ID
	}
	if e.target != id {
		e.target = id
		e.revision++
	}
}

// fillsFrames tells whether what a tool draws goes into frames.
func fillsFrames(t tool.Type) bool {
	switch t {
	case tool.Rectangle, tool.Diamond, tool.Ellipse, tool.StickyNote, tool.Line, tool.Arrow, tool.Freedraw, tool.Text, tool.Frame:
		return true
	default:
		return false
	}
}

// moveToFrame puts the selected elements into the frame that they were dropped
// on, or takes them out of the one they were in.
func (e *Editor) moveToFrame(at geom.Point) {
	var id *string
	for _, el := range e.Selection() {
		if el.IsFrameLike() {
			return
		}
	}
	frame := e.goal(at)
	if frame != nil {
		id = &frame.ID
	}
	ids := e.moved(e.now.elements)
	var entering []*element.Element
	for _, el := range e.now.elements {
		if ids[el.ID] && !sameFrame(el.FrameID, id) {
			entering = append(entering, el)
		}
	}
	if e.now.entered != "" && len(entering) > 0 {
		e.leaveGroups(setOf(entering...))
	}
	for _, el := range entering {
		e.changeOne(el.ID, func(el *element.Element) { el.FrameID = id })
		if frame != nil {
			e.insertBelow(frame.ID, e.find(el.ID))
		}
	}
}

// fillFrame puts what a new frame surrounds into it.
func (e *Editor) fillFrame(id string) {
	all := e.byID()
	e.change(func(el *element.Element) bool {
		if !fits(all, el, all[id]) {
			return false
		}
		el.FrameID = &id
		return true
	})
}

// fits tells whether a new frame takes an element.
func fits(m element.Map, el, frame *element.Element) bool {
	box, b := m.Bounds(frame), m.Bounds(el)
	return !el.IsFrameLike() && el.FrameID == nil && !el.Locked &&
		b[0] >= box[0] && b[1] >= box[1] && b[2] <= box[2] && b[3] <= box[3]
}

// Enclosed are the boxes around the elements and groups that go into the frame
// that is being drawn.
func (e *Editor) Enclosed() []element.Bounds {
	frame := e.find(e.framing)
	if frame == nil {
		return nil
	}
	m, groups := e.byID(), map[string][]*element.Element{}
	var names []string
	for _, el := range e.now.elements {
		if !fits(m, el, frame) {
			continue
		}
		name := el.ID
		if n := len(el.GroupIDs); n > 0 {
			name = el.GroupIDs[n-1]
		}
		if groups[name] == nil {
			names = append(names, name)
		}
		groups[name] = append(groups[name], el)
	}
	boxes := make([]element.Bounds, len(names))
	for i, name := range names {
		boxes[i] = m.CommonBounds(groups[name])
	}
	return boxes
}
