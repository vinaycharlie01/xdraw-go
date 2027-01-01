package editor

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// This ports the editing of a line point by point: linearElementEditor.ts, and
// what App.tsx and the actions do while appState.selectedLinearElement.isEditing.

const (
	// closing is how close the ends of a line are for closing it to join them,
	// rather than to add a point.
	closing = 20
	// extraPoint is how far the copy of the last point is from it.
	extraPoint = 30
)

// picking is which points of the edited line are picked. It isn't undone.
type picking struct {
	points []int       // in order
	loose  bool        // the last point follows the pointer, as Alt is held
	off    geom.Vector // from the point pressed last to the pointer
}

// Edited is the line whose points are edited, or nil.
func (e *Editor) Edited() *element.Element {
	if e.now.edited == "" {
		return nil
	}
	return e.find(e.now.edited)
}

// Picked are the points picked of the line whose points are edited.
func (e *Editor) Picked() []int { return e.picking.points }

func (e *Editor) pick(points []int) {
	e.picking.points = points
	e.revision++
}

// CanEditPoints tells whether one line is selected of which the points could be
// edited, and aren't yet.
func (e *Editor) CanEditPoints() bool {
	selected := e.Selection()
	return len(selected) == 1 && selected[0].IsLinear() && !selected[0].Elbowed && !selected[0].Locked && e.now.edited == ""
}

// EditPoints starts editing the points of the selected line.
func (e *Editor) EditPoints() {
	if !e.CanEditPoints() || e.busy() || e.writing != nil {
		return
	}
	e.now.edited, e.picking = e.Selection()[0].ID, picking{}
	e.revision++
	e.capture()
}

// leavePoints ends editing the points. A line whose ends meet is closed, and one
// without a length is gone.
func (e *Editor) leavePoints() {
	if e.Edited() == nil {
		return
	}
	e.dropLoose()
	el := e.Edited()
	e.stopEditing()
	if len(el.Points) < 2 || el.Type == element.Arrow && len(el.Points) == 2 && el.Points[0].Equal(el.Points[1], dot) {
		e.remove(setOf(el))
		return
	}
	if el.Type == element.Line && element.IsLoop(el.Points, e.view.Zoom) {
		points := slices.Clone(el.Points)
		points[len(points)-1] = points[0]
		if !el.Polygon || points[len(points)-1] != el.Points[len(points)-1] {
			e.changeOne(el.ID, func(el *element.Element) {
				el.Polygon = true
				reshape(el, points)
			})
		}
	}
	e.checkPolygon(el.ID)
}

func (e *Editor) stopEditing() {
	if e.now.edited != "" {
		e.now.edited, e.picking = "", picking{}
		e.revision++
	}
}

// checkPolygon opens a polygon that has become too short, or isn't closed.
func (e *Editor) checkPolygon(id string) {
	el := e.find(id)
	if n := len(el.Points); el.Polygon && (n <= 3 || !el.Points[0].Equal(el.Points[n-1], geom.Precision)) {
		e.changeOne(id, func(el *element.Element) { el.Polygon = false })
	}
}

// setLine gives the edited line other points, and moves its label along.
func (e *Editor) setLine(points []geom.Point) {
	e.changeOne(e.now.edited, func(el *element.Element) { reshape(el, points) })
	e.relabel(e.now.edited)
}

// movePoints puts some points of a line elsewhere. The ends of a polygon stay
// together.
func movePoints(el *element.Element, to map[int]geom.Point) []geom.Point {
	points, last := slices.Clone(el.Points), len(el.Points)-1
	for i, p := range to {
		points[i] = p
	}
	if el.Polygon {
		if p, ok := to[0]; ok {
			points[last] = p
		} else if p, ok := to[last]; ok {
			points[0] = p
		}
	}
	return points
}

// editing is what pressing does while points are edited, unless it is what it
// always does.
func (e *Editor) editing(at, p geom.Point, m Modifiers) (gesture, bool) {
	el := e.Edited()
	if el == nil {
		return gesture{}, false
	}
	if m.Alt {
		e.addPoint(p)
		return gesture{move: func(geom.Point, Modifiers) {}, up: func(geom.Point, Modifiers) { e.capture() }}, true
	}
	e.dropLoose()
	if g, ok := e.focusing(p); ok {
		return g, true
	}
	if k, ok := e.knobAt(p); ok {
		return e.draggingPoints(at, p, k, m), true
	}
	if g, ok := e.sliding(p, m); ok {
		return g, true
	}
	switch hit := e.top(p); {
	case hit != nil && hit.ID == el.ID:
		e.picking.off = geom.Vector{}
		if m.Shift {
			return e.boxingPoints(at, p), true
		}
		e.pick(nil)
		return gesture{}, false
	case hit == nil:
		// it stays selected, unless a box is drawn
		e.leavePoints()
		box := gesture{up: func(geom.Point, Modifiers) { e.capture() }}
		return gesture{
			move: func(to geom.Point, m Modifiers) {
				if box.move == nil && to != at {
					box = e.boxing(p, m)
				}
				if box.move != nil {
					box.move(to, m)
				}
			},
			up: func(to geom.Point, m Modifiers) { box.up(to, m) },
		}, true
	}
	e.leavePoints()
	if !m.Shift {
		e.selectOnly(nil)
	}
	return gesture{}, false
}

// draggingPoints moves the picked points, or a new one in the middle of two.
func (e *Editor) draggingPoints(pressed, from geom.Point, k knob, m Modifiers) gesture {
	before, i, moved := e.picking.points, k.index, false
	e.picking.off = geom.Vector{}
	known := func(i int) bool { return i >= len(e.Edited().Points) }
	switch {
	case !k.middle:
		e.picking.off = geom.VectorFrom(from, k.at)
		if m.Shift || slices.Contains(before, i) {
			picked := slices.DeleteFunc(append(slices.Clone(before), i), known)
			slices.Sort(picked)
			e.pick(slices.Compact(picked))
		} else {
			e.pick([]int{i})
		}
	case !m.Shift:
		e.pick(nil)
	}
	var angle *float64 // the line had, which Shift can keep
	var pulling pull
	return gesture{
		heeds: true,
		move: func(at geom.Point, m Modifiers) {
			if !moved && at == pressed {
				return
			}
			p := e.view.Scene(at)
			if !moved {
				moved = true
				pulling = e.pulling()
				if k.middle {
					el := e.Edited()
					e.pick([]int{i})
					e.setLine(slices.Insert(slices.Clone(el.Points), i, onLine(e.byID(), el, e.onGrid(p, m))))
					return
				}
			}
			el := e.Edited()
			pivot := el.Points[max(i-1, 1-min(i, 1))]
			if angle == nil {
				way := geom.VectorFrom(el.Points[i], pivot)
				had := math.Atan2(way[1], way[0])
				angle = &had
			}
			to := onLine(e.byID(), el, e.onGrid(p.Translate(e.picking.off.Scale(-1)), m))
			lock := m.Shift && len(e.picking.points) == 1
			if lock {
				to = lockedNear(pivot, onLine(e.byID(), el, e.onGrid(p, m)), *angle)
			}
			held := e.keysOf(m)
			held.locked = lock
			e.shiftPoints(geom.VectorFrom(to, el.Points[i]), p, held, &pulling)
		},
		up: func(at geom.Point, m Modifiers) {
			switch {
			case moved:
				e.dropPoints(e.view.Scene(at), m, &pulling)
			case k.middle:
			case m.Shift && slices.Contains(before, i):
				e.pick(slices.DeleteFunc(slices.Clone(e.picking.points), func(j int) bool { return j == i }))
			case !m.Shift:
				e.pick([]int{i})
			}
			e.near = nil
			e.capture()
		},
	}
}

// pickedEnds tells which ends of the edited line are picked.
func (e *Editor) pickedEnds() (start, finish bool) {
	return slices.Contains(e.picking.points, 0), slices.Contains(e.picking.points, len(e.Edited().Points)-1)
}

// pulling is how an end begins to be dragged.
func (e *Editor) pulling() pull {
	el := e.Edited()
	if start, _ := e.pickedEnds(); start {
		return pull{other: el.EndBinding}
	}
	return pull{other: el.StartBinding}
}

// shiftPoints moves the picked points. It ports pointDraggingUpdates.
func (e *Editor) shiftPoints(by geom.Vector, pointer geom.Point, k keys, d *pull) {
	el := e.Edited()
	to := map[int]geom.Point{}
	for _, i := range e.picking.points {
		if i < len(el.Points) {
			to[i] = el.Points[i].Translate(by)
		}
	}
	start, finish := e.pickedEnds()
	if el.Type != element.Arrow || start == finish {
		e.setLine(movePoints(el, to))
		if el.Type == element.Arrow {
			e.bent = true
			if !start {
				e.fasten(el.ID, false)
			}
		}
		return
	}
	n := startEnd
	if finish {
		n = endEnd
	}
	// the end is attached to what it is close to, and the others just move
	was := e.byID()
	places := map[int]geom.Point{}
	for i, p := range to {
		places[i] = onCanvas(was, el, p)
	}
	last := n.index(el)
	e.pullEnd(el.ID, n, places[last], pointer, k, d)
	delete(places, last)
	if len(places) == 0 {
		return
	}
	el, was = e.Edited(), e.byID()
	points := slices.Clone(el.Points)
	for i, p := range places {
		points[i] = onLine(was, el, p)
	}
	e.setLine(points)
}

// dropPoints ends moving the picked points. It closes a line whose ends meet.
func (e *Editor) dropPoints(pointer geom.Point, m Modifiers, d *pull) {
	id := e.now.edited
	start, finish := e.pickedEnds()
	if el := e.Edited(); el.Type != element.Arrow {
		if (start || finish) && element.IsLoop(el.Points, e.view.Zoom) {
			e.closeLine()
		}
		e.checkPolygon(id)
		return
	}
	switch {
	case start && finish:
		e.release(map[string]bool{id: true})
		e.leaveFrame(id)
	case start:
		e.drop(id, startEnd, pointer.Translate(e.picking.off.Scale(-1)), pointer, e.keysOf(m), d)
	case finish:
		e.drop(id, endEnd, pointer.Translate(e.picking.off.Scale(-1)), pointer, e.keysOf(m), d)
	}
}

// closeLine makes the edited line a polygon. It ports toggleLinePolygonState.
func (e *Editor) closeLine() {
	el := e.Edited()
	points := slices.Clone(el.Points)
	last := len(points) - 1
	if len(points) < 4 && slices.Contains(e.picking.points, last) {
		points[last] = points[0]
	}
	e.changeOne(el.ID, func(el *element.Element) { el.Polygon = true })
	e.setLine(polygonOf(points))
}

// boxingPoints picks the points in a box, besides those that are.
func (e *Editor) boxingPoints(pressed, from geom.Point) gesture {
	return gesture{
		move: func(at geom.Point, m Modifiers) {
			if e.box == nil && at == pressed {
				return
			}
			p := e.view.Scene(at)
			e.box = &element.Bounds{min(from[0], p[0]), min(from[1], p[1]), max(from[0], p[0]), max(from[1], p[1])}
			el, all := e.Edited(), e.byID()
			var picked []int
			for i, q := range el.Points {
				q = onCanvas(all, el, q)
				if geom.IsWithinBounds(geom.Point{e.box[0], e.box[1]}, q, geom.Point{e.box[2], e.box[3]}) ||
					m.Shift && slices.Contains(e.picking.points, i) {
					picked = append(picked, i)
				}
			}
			e.pick(picked)
		},
		up: func(geom.Point, Modifiers) {
			e.box = nil
			e.revision++
			e.capture()
		},
	}
}

// aimLoose lets a new last point follow the pointer while Alt is held.
func (e *Editor) aimLoose(p geom.Point, m Modifiers) {
	if !m.Alt {
		e.dropLoose()
		return
	}
	el, all := e.Edited(), e.byID()
	to := onLine(all, el, e.onGrid(p.Translate(e.picking.off.Scale(-1)), m))
	fixed := len(el.Points)
	if e.picking.loose {
		fixed--
	}
	if m.Shift {
		to = locked(el.Points[fixed-1], onLine(all, el, e.onGrid(p, m)))
	}
	e.endWith(append(slices.Clone(el.Points[:fixed]), to))
	e.picking.loose = true
}

// endWith gives the edited line points of which the last one changed. A polygon
// starts there too.
func (e *Editor) endWith(points []geom.Point) {
	if e.Edited().Polygon {
		points[0] = points[len(points)-1]
	}
	e.setLine(points)
}

func (e *Editor) dropLoose() {
	if !e.picking.loose {
		return
	}
	e.picking.loose = false
	points := e.Edited().Points
	e.endWith(slices.Clone(points[:len(points)-1]))
}

// addPoint adds a point at the end of the edited line, or keeps the one that
// follows the pointer.
func (e *Editor) addPoint(p geom.Point) {
	if el := e.Edited(); !e.picking.loose {
		e.endWith(append(slices.Clone(el.Points), onLine(e.byID(), el, p)))
	}
	e.picking.loose = false
	e.pick([]int{len(e.Edited().Points) - 1})
}

// removePoints removes the picked points, and the line with the last of them.
func (e *Editor) removePoints() {
	e.dropLoose()
	el, picked := e.Edited(), e.picking.points
	if len(picked) == 0 {
		return // the line isn't what one wants to be gone
	}
	if len(picked) >= len(el.Points) {
		e.remove(setOf(el))
		e.capture()
		return
	}
	var points []geom.Point
	for i, p := range el.Points {
		if !slices.Contains(picked, i) {
			points = append(points, p)
		}
	}
	if start, finish := e.pickedEnds(); el.Polygon && (start || finish) {
		points[0] = points[len(points)-1]
	}
	e.pick([]int{max(picked[0]-1, 0)})
	e.setLine(points)
	e.capture()
}

// doublePoints adds a point after each picked one, half way to the next.
func (e *Editor) doublePoints() {
	e.dropLoose()
	el := e.Edited()
	if len(e.picking.points) == 0 {
		return
	}
	var points []geom.Point
	var picked []int
	added := false // at the end
	for i, p := range el.Points {
		points = append(points, p)
		if !slices.Contains(e.picking.points, i) {
			continue
		}
		picked = append(picked, len(points))
		if added = i == len(el.Points)-1; added {
			points = append(points, geom.Point{p[0] + extraPoint, p[1] + extraPoint})
		} else {
			points = append(points, geom.Center(p, el.Points[i+1]))
		}
	}
	if added && el.Polygon {
		points[0] = points[len(points)-1]
	}
	e.pick(picked)
	e.setLine(points)
	e.capture()
}

// middles are the knobs between the points of a line, where it is long enough
// for one.
func (e *Editor) middles(m element.Map, el *element.Element) []knob {
	if el.Elbowed || len(el.Points) != 2 && e.now.edited != el.ID { // others are only bent once they are edited
		return nil
	}
	var out []knob
	path := m.Path(el)
	add := func(i int, at geom.Point, length float64) {
		if length*e.view.Zoom >= 4*PointSize {
			out = append(out, knob{at: at, index: i + 1, middle: true})
		}
	}
	for i := range len(el.Points) - 1 {
		length := geom.Distance(el.Points[i], el.Points[i+1])
		switch {
		case i < len(path.Curves):
			c := path.Curves[i]
			whole := c.Length()
			if len(el.Points) > 2 {
				length = whole
			}
			add(i, c.AtLength(0.5, whole), length)
		case i < len(path.Segments):
			add(i, geom.Center(path.Segments[i][0], path.Segments[i][1]), length)
		}
	}
	return out
}

// startsPoints handles a double click on a selected line, and tells whether it
// was one.
func (e *Editor) startsPoints(m Modifiers) bool {
	if e.tools.Active.Type != tool.Selection {
		return false
	}
	if e.Edited() != nil {
		return true
	}
	if !e.CanEditPoints() || e.Selection()[0].Type != element.Line && !m.Ctrl {
		return false
	}
	e.EditPoints()
	return true
}
