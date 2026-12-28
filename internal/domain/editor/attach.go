package editor

import (
	"cmp"
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/elbow"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// This ports element/binding.ts: which shape the end of an arrow is attached
// to, at which place, and where the arrow ends then. The place is a focus the
// arrow points at. An end that orbits a shape stops at its outline, and one
// that is inside goes up to the focus.

const (
	orbit, inside = element.Orbit, element.Inside

	attachFrom = 15 // how close to a shape an arrow is attached, in pixels
	leastArrow = 10 // shorter ones go up to the focus
	// a rectangle's diagonals, on which the focus is, end before the corners
	diagonalInset = 15
	// FocusSize is the radius of the knob that moves the focus, in pixels.
	FocusSize = 10 / 1.5 / 1.5
	FocusNear = 10 / 1.5 * 1.5
	// unties is how far a bound arrow is dragged before it lets go
	unties = 10
)

// Binding tells whether arrows are attached to what they end at.
func (e *Editor) Binding() bool { return e.binding }

// ToggleBinding turns attaching arrows on or off. Those that are stay so.
func (e *Editor) ToggleBinding() {
	e.binding = !e.binding
	e.revision++
}

// Midpoints tells whether arrows snap to the middles of sides.
func (e *Editor) Midpoints() bool { return e.midpoints }

// ToggleMidpoints turns snapping to the middles of sides on or off.
func (e *Editor) ToggleMidpoints() {
	e.midpoints = !e.midpoints
	e.revision++
}

// attaches tells whether arrows are attached now: Ctrl does the opposite of the
// setting.
func (e *Editor) attaches(m Modifiers) bool { return e.binding != m.Ctrl }

func (e *Editor) attachReach() float64 {
	return geom.Clamp(attachFrom/(math.Min(e.view.Zoom, 1)*1.5), attachFrom, attachFrom*2)
}

// Attachment is the shape an arrow would be attached to, for showing it.
type Attachment struct {
	To      *element.Element
	Pointer geom.Point
	Middle  *geom.Point // of a side, that the arrow snaps to
	Snaps   bool        // to middles
	Elbow   bool        // it is an elbow arrow, which can snap to any side
}

// Attachment returns what the end of an arrow would be attached to now, or nil.
func (e *Editor) Attachment() *Attachment {
	if e.near == nil || !e.attaches(e.held) || e.find(e.near.To.ID) == nil {
		return nil
	}
	return e.near
}

// CloseMiddles are the middles of the sides of the shape an arrow would be
// attached to, that it can snap to but doesn't: all of them for an elbow arrow,
// and for others the closest, when the pointer is next to it.
func (e *Editor) CloseMiddles() []geom.Point {
	near := e.Attachment()
	if near == nil || !near.Snaps {
		return nil
	}
	m := e.byID()
	middles := m.SideMiddles(near.To)
	if near.Middle != nil {
		middles = slices.DeleteFunc(middles, func(p geom.Point) bool { return p.Equal(*near.Middle, geom.Precision) })
		if !near.Elbow {
			return nil
		}
	}
	if near.Elbow {
		return middles
	}
	if len(middles) == 0 || m.Reaches(near.To, near.Pointer, 0) {
		return nil
	}
	middle, _ := closest(middles, near.Pointer)
	if geom.Distance(middle, near.Pointer) > 2*(e.attachReach()+near.To.StrokeWidth/2) {
		return nil
	}
	return []geom.Point{middle}
}

func (e *Editor) suggest(to *element.Element, pointer geom.Point, snaps bool) {
	e.near = nil
	if selected := e.Selection(); to != nil && (len(selected) == 1 && selected[0].IsElbowArrow() || e.tools.Active.Type == tool.Arrow && e.arrowType == Elbow) {
		e.near = &Attachment{To: to, Pointer: pointer, Snaps: snaps, Elbow: true}
		if middle, _, ok := elbow.Middle(e.byID(), to, pointer, e.attachReach()); ok && snaps {
			e.near.Middle = &middle
		}
	} else if to != nil {
		e.near = &Attachment{To: to, Pointer: pointer, Snaps: snaps}
		if middle, ok := e.sideMiddle(e.byID(), to, pointer); ok && snaps {
			e.near.Middle = &middle
		}
	}
	e.revision++
}

// hover shows what an arrow would start from.
func (e *Editor) hover(p geom.Point) {
	m := e.byID()
	if hit := e.attachableAt(m, p); hit != nil && !m.Surrounds(hit, p) {
		e.suggest(hit, p, e.midpoints)
	} else if e.near != nil {
		e.suggest(nil, p, false)
	}
}

// candidate is a shape close to a point, which is that far inside of its
// outline, or outside if it is negative.
type candidate struct {
	el       *element.Element
	distance float64
}

// attachableAt ports getHoveredElementForBinding.
func (e *Editor) attachableAt(m element.Map, p geom.Point) *element.Element {
	return e.attachableNear(m, p, e.attachReach())
}

// attachableNear is attachableAt with another distance from the shapes.
func (e *Editor) attachableNear(m element.Map, p geom.Point, reach float64) *element.Element {
	found := e.candidates(m, p, reach)
	if len(found) == 0 {
		return nil
	}
	slices.SortStableFunc(found, func(a, b candidate) int { return cmp.Compare(math.Abs(a.distance), math.Abs(b.distance)) })
	closest := found[0]
	if closest.distance < 0 {
		return closest.el
	}
	area := func(b element.Bounds) float64 { return math.Max(0.00001, (b[2]-b[0])*(b[3]-b[1])) }
	box := m.Bounds(closest.el)
	// a smaller shape over the closest one goes first
	for _, c := range found[1:] {
		if c.distance < 0 {
			continue
		}
		b := m.Bounds(c.el)
		w := math.Max(0, math.Min(b[2], box[2])-math.Max(b[0], box[0]))
		h := math.Max(0, math.Min(b[3], box[3])-math.Max(b[1], box[1]))
		if w*h/area(b) > 0.25 && area(b)/area(box) < 0.75 {
			return c.el
		}
	}
	return closest.el
}

func (e *Editor) candidates(m element.Map, p geom.Point, reach float64) []candidate {
	var out []candidate
	for _, el := range slices.Backward(e.now.elements) {
		if !el.Attachable() {
			continue
		}
		if frame := m.ContainingFrame(el); frame != nil && frame.IsFrameLike() && !within(m, frame, p, 0) {
			continue
		}
		d := borderDistance(m, el, p, reach)
		if d <= -reach {
			continue
		}
		if !el.Locked {
			out = append(out, candidate{el, d})
		}
		if d >= 0 && el.Hides() {
			break
		}
	}
	return out
}

func borderDistance(m element.Map, el *element.Element, p geom.Point, reach float64) float64 {
	around := element.Bounds{p[0] - reach, p[1] - reach, p[0] + reach, p[1] + reach}
	if !around.Overlaps(m.Bounds(el)) {
		return math.Inf(-1)
	}
	d := m.OutlineDistance(el, p)
	switch in := m.Surrounds(el, p); {
	case in && el.IsFrameLike(), !in && d > reach:
		return math.Inf(-1)
	case in:
		return d
	}
	return -d
}

// sideMiddle is the middle of a side that a point next to a shape snaps to.
func (e *Editor) sideMiddle(m element.Map, el *element.Element, p geom.Point) (geom.Point, bool) {
	reach := e.attachReach() + el.StrokeWidth/2
	for _, middle := range m.SideMiddles(el) {
		if geom.Distance(middle, p) <= reach && !m.Reaches(el, p, 0) {
			return middle, true
		}
	}
	return geom.Point{}, false
}

// end is one of the two ends of an arrow.
type end int

const (
	startEnd end = iota
	endEnd
)

func (n end) other() end { return 1 - n }

func (n end) binding(el *element.Element) **element.Binding {
	if n == startEnd {
		return &el.StartBinding
	}
	return &el.EndBinding
}

func (n end) index(el *element.Element) int {
	if n == startEnd {
		return 0
	}
	return len(el.Points) - 1
}

// neighbour is the point next to the end.
func (n end) neighbour(el *element.Element) int {
	if n == startEnd {
		return 1
	}
	return len(el.Points) - 2
}

// bound returns what an end is bound to, and its focus there.
func (n end) bound(m element.Map, el *element.Element) (*element.Element, geom.Point) {
	b := *n.binding(el)
	if b == nil || m[b.ElementID] == nil {
		return nil, geom.Point{}
	}
	return m[b.ElementID], m.Focus(m[b.ElementID], b)
}

// onCanvas is where a point of a line is on the canvas.
func onCanvas(m element.Map, el *element.Element, p geom.Point) geom.Point {
	p = geom.Point{el.X + p[0], el.Y + p[1]}
	if el.Angle == 0 {
		return p
	}
	return p.Rotate(m.Center(el), el.Angle)
}

// onLine is the opposite of onCanvas.
func onLine(m element.Map, el *element.Element, p geom.Point) geom.Point {
	if el.Angle != 0 {
		p = p.Rotate(m.Center(el), -el.Angle)
	}
	return geom.Point{p[0] - el.X, p[1] - el.Y}
}

// project ports projectFixedPointOntoDiagonal: an arrow next to a shape points
// to the middle of a side, or else to where it would cross a diagonal.
func (e *Editor) project(m element.Map, arrow *element.Element, p geom.Point, el *element.Element, n end, snaps bool) (geom.Point, bool) {
	if snaps {
		if middle, ok := e.sideMiddle(m, el, p); ok {
			return middle, true
		}
	}
	if arrow.Width < 3 && arrow.Height < 3 { // it has no direction yet
		return geom.Point{}, false
	}
	from := onCanvas(m, arrow, arrow.Points[n.neighbour(arrow)])
	if len(arrow.Points) == 2 {
		if shape, focus := n.other().bound(m, arrow); shape != nil {
			from = focus
		}
	}
	if el.IsWedge() {
		return throughWedge(m, el, from, p)
	}
	diagonals := diagonalsOf(m, el)
	way := geom.VectorFrom(p, from)
	longest := math.Max(geom.Distance(diagonals[0][0], diagonals[0][1]), geom.Distance(diagonals[1][0], diagonals[1][1]))
	line := geom.Segment{from.Translate(way.Scale(2*way.Length() + longest)), from}
	var best geom.Point
	closest := math.Inf(1)
	for _, d := range diagonals {
		if at, ok := d.Intersect(line, geom.Precision); ok && geom.Distance(from, at) <= closest {
			best, closest = at, geom.Distance(from, at)
		}
	}
	return best, !math.IsInf(closest, 1) && m.Surrounds(el, best)
}

// diagonalsOf are the diagonals of a shape with corners, or the lines through
// the middle of others.
func diagonalsOf(m element.Map, el *element.Element) [2]geom.Segment {
	x, y, w, h := el.X, el.Y, el.Width, el.Height
	lines := [2]geom.Segment{{{x, y}, {x + w, y + h}}, {{x + w, y}, {x, y + h}}}
	if el.Type == element.Diamond || el.Type == element.Ellipse {
		lines = [2]geom.Segment{{{x + w/2, y}, {x + w/2, y + h}}, {{x, y + h/2}, {x + w, y + h/2}}}
	}
	center := m.Center(el)
	for i, l := range lines {
		l = geom.Segment{l[0].Rotate(center, el.Angle), l[1].Rotate(center, el.Angle)}
		if el.Type == element.Rect {
			by := geom.VectorFrom(l[1], l[0]).Normalize().Scale(diagonalInset)
			l = geom.Segment{l[0].Translate(by), l[1].Translate(by.Scale(-1))}
		}
		lines[i] = l
	}
	return lines
}

// throughWedge is the middle of the way of an arrow through a wedge.
func throughWedge(m element.Map, el *element.Element, from, p geom.Point) (geom.Point, bool) {
	way := geom.VectorFrom(p, from)
	far := from.Translate(way.Normalize().Scale(way.Length() + math.Max(el.Width, el.Height)*2))
	at := m.Crossings(el, geom.Segment{from, far}, 0)
	slices.SortFunc(at, func(p, q geom.Point) int { return cmp.Compare(geom.DistanceSq(p, from), geom.DistanceSq(q, from)) })
	for i := range len(at) - 1 {
		if middle := geom.Center(at[i], at[i+1]); geom.Distance(at[i], at[i+1]) > 1 && m.Surrounds(el, middle) {
			return middle, true
		}
	}
	return geom.Point{}, false
}

// hold is what happens to an end of an arrow: nothing, unless set. Then it is
// bound to the focus on a shape, or let go if there is none.
type hold struct {
	set   bool
	to    *element.Element
	mode  string
	focus geom.Point
}

// pull is the dragging of an end of an arrow.
type pull struct {
	drawn    bool             // the arrow is being drawn
	inside   bool             // it was started with Alt
	from     *geom.Point      // where it was started
	other    *element.Binding // of the other end, before
	fallback *geom.Point      // the focus of the other end once this one is away

	enclosing map[string]bool // shapes that an end of an elbow arrow can be in
}

// keys are the modifiers that matter for an end being dragged.
type keys struct {
	locked, inside bool
	free           bool // it isn't attached to anything
	anywhere       bool // it doesn't snap to the middles of sides
}

func (e *Editor) keysOf(m Modifiers) keys {
	return keys{locked: m.Shift, inside: m.Alt, free: !e.attaches(m), anywhere: !e.midpoints || e.grid.On}
}

// snaps tells whether the end that is dragged snaps to the middles of sides. The
// other one does so with a locked angle too.
func (k keys) snaps() bool { return !k.locked && !k.anywhere }

// holds decides what the ends of an arrow are bound to with an end at a place.
// It ports getBindingStrategyForDraggingBindingElementEndpoints_simple.
func (e *Editor) holds(m element.Map, arrow *element.Element, n end, at, pointer geom.Point, k keys, d *pull) [2]hold {
	var out [2]hold
	if len(arrow.Points) < 2 {
		return out
	}
	out[n].set = true
	if k.free {
		return out
	}
	seen := at
	if k.locked {
		seen = pointer
	}
	hit := e.attachableAt(m, seen)
	shape, focus := n.other().bound(m, arrow)
	was := *n.other().binding(arrow)
	if shape != nil && shape == hit && (!d.drawn || d.from != nil) {
		if d.drawn {
			focus = *d.from
		}
		out[n] = hold{true, hit, inside, at}
		out[n.other()] = hold{true, hit, inside, focus}
		return out
	}
	if k.inside {
		if hit != nil {
			out[n] = hold{true, hit, inside, at}
		}
		return out
	}
	if hit != nil {
		out[n] = hold{true, hit, inside, at}
		if !m.Surrounds(hit, seen) {
			out[n].mode = orbit
			to := at
			if e.grid.On && !k.locked {
				to = e.outlineOnGrid(m, hit, pointer, onCanvas(m, arrow, arrow.Points[n.neighbour(arrow)]))
			}
			if p, ok := e.project(m, arrow, to, hit, n, k.snaps()); ok {
				out[n].focus = p
			}
		}
	}
	if shape == nil {
		return out
	}
	wasInside := d.other != nil && d.other.Mode == inside
	if d.drawn && d.inside || !d.drawn && wasInside && was.Mode == inside {
		return out
	}
	tip := onCanvas(m, arrow, arrow.Points[n.other().index(arrow)])
	switch {
	case was.Mode == inside && !wasInside && !d.drawn:
		out[n.other()] = hold{true, shape, orbit, focus}
	case d.fallback != nil && !m.Reaches(shape, focus, 0) && !m.Reaches(shape, at, e.attachReach()):
		out[n.other()] = hold{true, shape, orbit, *d.fallback}
	case k.locked:
		if p, ok := e.project(m, arrow, tip, shape, n.other(), !k.anywhere); ok {
			tip = p
		}
		out[n.other()] = hold{true, shape, orbit, tip}
	}
	return out
}

// tipOf is where an arrow ends that is bound to a shape, as a point of the
// arrow. It ports updateBoundPoint.
func tipOf(m element.Map, arrow *element.Element, n end, dragging bool) (geom.Point, bool) {
	b := *n.binding(arrow)
	shape, focus := n.bound(m, arrow)
	last := len(arrow.Points) - 1
	if shape == nil || last < 1 || arrow.Points[last].Equal(geom.Point{}, geom.Precision) {
		return geom.Point{}, false
	}
	if b.Mode == inside {
		return onLine(m, arrow, focus), true
	}
	other, otherFocus := n.other().bound(m, arrow)
	next := onCanvas(m, arrow, arrow.Points[n.neighbour(arrow)])
	toward := next
	if last == 1 && other != nil {
		toward = otherFocus
	}
	way := geom.Segment{focus, toward}
	stop, stops := closest(m.Crossings(shape, way, shape.BindingGap()), toward)
	target := focus
	if stops {
		target = stop
	}
	// without a head at this end it goes up to the outline even when short
	resolved := focus
	heads := [2]*element.Arrowhead{arrow.StartArrowhead, arrow.EndArrowhead}
	if heads[n] == nil && heads[n.other()] != nil {
		resolved = target
	}
	if other == nil {
		if geom.Distance(next, target) <= leastArrow {
			target = focus
		}
		return onLine(m, arrow, target), true
	}
	if stops && !dragging && other.Width*other.Height < shape.Width*shape.Height*2 && m.Reaches(other, stop, other.BindingGap()) {
		return onLine(m, arrow, resolved), true
	}
	facing := otherFocus
	if p, ok := closest(m.Crossings(other, way, other.BindingGap()), focus); ok {
		facing = p
	}
	if geom.Distance(facing, target) <= leastArrow {
		target = resolved
	}
	return onLine(m, arrow, target), true
}

func closest(points []geom.Point, to geom.Point) (geom.Point, bool) {
	if len(points) == 0 {
		return geom.Point{}, false
	}
	return slices.MinFunc(points, func(a, b geom.Point) int { return cmp.Compare(geom.DistanceSq(a, to), geom.DistanceSq(b, to)) }), true
}

// reshape gives a line other points. When it is turned, it stays where it is,
// though the center it is turned around moves.
func reshape(el *element.Element, points []geom.Point) {
	was := *el
	setOrigin(el, &was, points)
	if was.Angle == 0 {
		return
	}
	center, now := element.Map{was.ID: &was}.Center(&was), element.Map{el.ID: el}.Center(el)
	turned := now.Rotate(center, was.Angle)
	el.X += turned[0] - now[0]
	el.Y += turned[1] - now[1]
}

// pullEnd moves an end of an arrow to a place on the canvas, for now: what it
// is bound to only knows once it is dropped.
func (e *Editor) pullEnd(id string, n end, at, pointer geom.Point, k keys, d *pull) {
	e.bent = true
	m := e.byID()
	if m[id].Elbowed {
		e.pullElbow(id, n, at, k, d)
		return
	}
	next := *m[id]
	next.Points = slices.Clone(next.Points)
	holds := e.holds(m, &next, n, at, pointer, k, d)
	next.Points[n.index(&next)] = onLine(m, &next, at)
	for i, h := range holds {
		if !h.set {
			continue
		}
		*end(i).binding(&next) = nil
		if h.to != nil {
			*end(i).binding(&next) = m.BindingAt(h.to, h.focus, h.mode)
		}
	}
	for _, i := range [2]end{endEnd, startEnd} {
		if p, ok := tipOf(m, &next, i, i == n); ok {
			next.Points[i.index(&next)] = p
		}
	}
	points := slices.Clone(next.Points)
	e.changeOne(id, func(el *element.Element) {
		el.StartBinding, el.EndBinding = next.StartBinding, next.EndBinding
		reshape(el, points)
	})
	if holds[n].to != nil {
		e.raise(id, holds[n].to)
	}
	e.suggest(holds[n].to, pointer, k.snaps())
	m = e.byID()
	arrow := m[id]
	if other, _ := n.other().bound(m, arrow); d.fallback == nil && other != nil && other != holds[n].to {
		if p, ok := e.project(m, arrow, geom.Point{arrow.X, arrow.Y}, other, startEnd, k.snaps()); ok {
			d.fallback = &p
		}
	}
	e.relabel(id)
}

// fasten puts the ends of an arrow where its bindings say. An arrow with both
// ends on a shape that moved goes with it.
func (e *Editor) fasten(id string, moved bool) {
	m := e.byID()
	arrow := m[id]
	if arrow.Elbowed {
		e.reroute(id)
		return
	}
	points := slices.Clone(arrow.Points)
	changed := false
	for _, n := range [2]end{startEnd, endEnd} {
		if p, ok := tipOf(m, arrow, n, false); ok {
			points[n.index(arrow)] = p
			changed = true
		}
	}
	if !changed {
		return
	}
	if s, t := arrow.StartBinding, arrow.EndBinding; moved && s != nil && t != nil && s.ElementID == t.ElementID {
		for i := 1; i < len(points)-1; i++ {
			points[i] = points[i].Translate(geom.Vector(points[0]))
		}
	}
	e.changeOne(id, func(el *element.Element) { reshape(el, points) })
	e.relabel(id)
}

// release lets arrows go of everything.
func (e *Editor) release(ids map[string]bool) {
	for id := range ids {
		if el := e.find(id); el != nil && el.Type == element.Arrow {
			e.bind(id, startEnd, nil)
			e.bind(id, endEnd, nil)
		}
	}
}

// drop ends the dragging of an end of an arrow. It closes a loop.
func (e *Editor) drop(id string, n end, at, pointer geom.Point, k keys, d *pull) {
	m := e.byID()
	if el := m[id]; !el.Elbowed && element.IsLoop(el.Points, e.view.Zoom) {
		points := slices.Clone(el.Points)
		points[n.index(el)] = points[n.other().index(el)]
		e.changeOne(id, func(el *element.Element) { reshape(el, points) })
	}
	if k.locked {
		m = e.byID()
		at = onCanvas(m, m[id], m[id].Points[n.index(m[id])])
	}
	e.attach(id, n, at, pointer, k, d)
	e.leaveFrame(id)
}

// raise puts an arrow above the shape it is attached to.
func (e *Editor) raise(id string, shape *element.Element) {
	over := func(el *element.Element) bool {
		return el.ID == shape.ID || el.ContainerID != nil && *el.ContainerID == shape.ID && el.Type == element.Text
	}
	i := slices.IndexFunc(e.now.elements, over)
	j := slices.IndexFunc(e.now.elements, func(el *element.Element) bool { return el.ID == id })
	if j < 0 || j > i {
		return
	}
	next := slices.Clone(e.now.elements)
	arrow := next[j]
	next = slices.Insert(slices.Delete(next, j, j+1), i, arrow)
	e.order(next, map[string]bool{id: true})
}

// attach binds the ends of an arrow for good, with an end at a place. It ports
// bindOrUnbindBindingElement.
func (e *Editor) attach(id string, n end, at, pointer geom.Point, k keys, d *pull) {
	m := e.byID()
	if m[id].Elbowed {
		e.attachElbow(id, n, at, k, d)
		return
	}
	holds := e.holds(m, m[id], n, at, pointer, k, d)
	focused := false
	for i, h := range holds {
		switch {
		case !h.set:
		case h.to == nil:
			e.bind(id, end(i), nil)
		default:
			e.bind(id, end(i), m.BindingAt(h.to, h.focus, h.mode))
			focused = true
		}
	}
	if !focused {
		return
	}
	m = e.byID()
	arrow := m[id]
	points := slices.Clone(arrow.Points)
	for i, h := range holds {
		if p, ok := tipOf(m, arrow, end(i), false); ok && h.to != nil {
			points[end(i).index(arrow)] = p
		}
	}
	e.changeOne(id, func(el *element.Element) { reshape(el, points) })
	e.relabel(id)
}

// bind binds an end of an arrow, or lets it go, and tells the shapes.
func (e *Editor) bind(id string, n end, b *element.Binding) {
	arrow := e.find(id)
	was, other := *n.binding(arrow), *n.other().binding(arrow)
	if was == nil && b == nil {
		return
	}
	e.change(func(el *element.Element) bool {
		knows := slices.ContainsFunc(el.BoundElements, func(b element.BoundElement) bool { return b.ID == id })
		switch {
		case el.ID == id:
			*n.binding(el) = b
			return true
		case b != nil && el.ID == b.ElementID:
			if !knows {
				el.BoundElements = append(slices.Clone(el.BoundElements), element.BoundElement{ID: id, Type: element.Arrow})
			}
			return !knows
		case was != nil && el.ID == was.ElementID && (other == nil || other.ElementID != el.ID):
			el.BoundElements = slices.DeleteFunc(slices.Clone(el.BoundElements), func(b element.BoundElement) bool { return b.ID == id })
			return knows
		}
		return false
	})
}

// leaveFrame takes an arrow out of a frame that none of its ends is in.
func (e *Editor) leaveFrame(id string) {
	m := e.byID()
	arrow := m[id]
	if arrow == nil || len(arrow.GroupIDs) > 0 {
		return
	}
	frame := m.ContainingFrame(arrow)
	if frame == nil || !frame.IsFrameLike() {
		return
	}
	box := m.Box(frame)
	for _, n := range [2]end{startEnd, endEnd} {
		if shape, _ := n.bound(m, arrow); shape != nil {
			if shape.FrameID != nil && *shape.FrameID == frame.ID {
				return
			}
			continue
		}
		p := onCanvas(m, arrow, arrow.Points[n.index(arrow)])
		if geom.IsWithinBounds(geom.Point{box[0], box[1]}, p, geom.Point{box[2], box[3]}) {
			return
		}
	}
	e.changeOne(id, func(el *element.Element) { el.FrameID = nil })
}

// Focuses are the places that the selected arrow points at, where they can be
// dragged, and the ends that belong to them.
func (e *Editor) Focuses() (focuses, tips []geom.Point) {
	for _, n := range e.focused() {
		m, arrow := e.byID(), e.Selection()[0]
		_, focus := n.bound(m, arrow)
		focuses, tips = append(focuses, focus), append(tips, onCanvas(m, arrow, arrow.Points[n.index(arrow)]))
	}
	return focuses, tips
}

// focused are the ends of the selected arrow with a knob for the focus. It ports
// isFocusPointVisible.
func (e *Editor) focused() []end {
	selected := e.Selection()
	if !e.attaches(e.held) || len(selected) != 1 || selected[0].Type != element.Arrow || selected[0].Elbowed || selected[0].Locked || len(selected[0].Points) != 2 {
		return nil
	}
	m, arrow := e.byID(), selected[0]
	near := FocusNear / e.view.Zoom
	var out []end
	for _, n := range [2]end{startEnd, endEnd} {
		shape, focus := n.bound(m, arrow)
		if shape == nil || !m.Reaches(shape, focus, shape.BindingGap()) {
			continue
		}
		tip := onCanvas(m, arrow, arrow.Points[n.index(arrow)])
		if geom.Distance(focus, tip) >= near {
			out = append(out, n)
		}
	}
	return out
}

// focusing drags the place that an arrow points at, if it is pressed. It ports
// arrows/focus.ts.
func (e *Editor) focusing(from geom.Point) (gesture, bool) {
	focuses, _ := e.Focuses()
	for i, n := range e.focused() {
		if geom.Distance(focuses[i], from) > FocusNear/e.view.Zoom {
			continue
		}
		off := geom.VectorFrom(from, focuses[i])
		id := e.Selection()[0].ID
		other := *n.other().binding(e.Selection()[0])
		return gesture{
			heeds: true,
			move: func(at geom.Point, m Modifiers) {
				e.focus(id, n, e.view.Scene(at).Translate(off.Scale(-1)), e.keysOf(m), other)
			},
			up: func(geom.Point, Modifiers) { e.capture() },
		}, true
	}
	return gesture{}, false
}

func (e *Editor) focus(id string, n end, p geom.Point, k keys, wasOther *element.Binding) {
	m := e.byID()
	var hit *element.Element
	if !k.free {
		hit = e.attachableAt(m, p)
	}
	if hit == nil {
		points := slices.Clone(m[id].Points)
		points[n.index(m[id])] = onLine(m, m[id], e.onGrid(p, Modifiers{}))
		e.changeOne(id, func(el *element.Element) { reshape(el, points) })
		e.bind(id, n, nil)
	} else {
		mode := orbit
		if k.inside {
			mode = inside
		}
		e.bind(id, n, m.BindingAt(hit, p, mode))
	}
	m = e.byID()
	arrow := *m[id]
	mine, theirs := n.binding(&arrow), n.other().binding(&arrow)
	if *theirs != nil && (*theirs).Mode == inside && wasOther != nil && wasOther.Mode == orbit {
		*theirs = wasOther
	}
	same := *mine != nil && *theirs != nil && (*mine).ElementID == (*theirs).ElementID
	with := func(b *element.Binding, mode string) *element.Binding {
		c := *b
		c.Mode = mode
		return &c
	}
	points := slices.Clone(arrow.Points)
	now := arrow
	if *mine != nil && same {
		*n.binding(&now) = with(*mine, inside)
	}
	if at, ok := tipOf(m, &now, n, true); ok {
		points[n.index(&arrow)] = at
	}
	if *theirs != nil && (*theirs).Mode == orbit && !k.free {
		// it still sees the binding the other end had
		b := *theirs
		if same {
			b = with(b, inside)
		}
		*n.other().binding(&now) = b
		if at, ok := tipOf(m, &now, n.other(), false); ok {
			points[n.other().index(&arrow)] = at
		}
	}
	e.changeOne(id, func(el *element.Element) {
		el.StartBinding, el.EndBinding = now.StartBinding, now.EndBinding
		reshape(el, points)
	})
	if hit != nil {
		e.raise(id, hit)
	}
	e.relabel(id)
}

// refocus binds an arrow to where its ends are now.
func (e *Editor) refocus(ids map[string]bool) {
	m := e.byID()
	e.change(func(el *element.Element) bool {
		if el.Type != element.Arrow || el.Elbowed || !ids[el.ID] {
			return false
		}
		changed := false
		for _, n := range [2]end{startEnd, endEnd} {
			shape, _ := n.bound(m, el)
			if shape == nil {
				continue
			}
			b := n.binding(el)
			*b = m.BindingAt(shape, onCanvas(m, el, el.Points[n.index(el)]), (*b).Mode)
			changed = true
		}
		return changed
	})
}
