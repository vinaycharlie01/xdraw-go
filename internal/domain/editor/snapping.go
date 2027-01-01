package editor

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/snap"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// straight is how far an element may be turned to still snap when it is resized.
const straight = 0.01

// guiding is what snapping needs while the pointer moves.
type guiding struct {
	lines []snap.Line
	// refs is what a drag snaps to. It is found once per drag, so elements
	// that move along, such as arrows, count where they were.
	refs *snap.References
	// spots are what the crosshair snaps to, at a revision.
	spots   []geom.Point
	spotsAt int
	origin  geom.Vector // from the pointer to where a new element starts
}

// Snapping tells whether elements snap to others.
func (e *Editor) Snapping() bool { return e.snapping }

// ToggleSnapping turns snapping to other elements on or off.
func (e *Editor) ToggleSnapping() {
	e.snapping = !e.snapping
	e.grid.On = false
	e.guiding = guiding{}
	e.revision++
}

// Guides are the lines to what the elements being changed are lined up with.
func (e *Editor) Guides() []snap.Line { return e.guiding.lines }

// snaps tells whether something snaps to others now: Ctrl does the opposite of
// the setting, but with a grid it only turns that off.
func (e *Editor) snaps(m Modifiers) bool { return e.snapping != m.Ctrl && (!m.Ctrl || !e.grid.On) }

func (e *Editor) snapDistance() float64 { return snap.Distance / e.view.Zoom }

func (e *Editor) guide(lines []snap.Line) {
	if slices.EqualFunc(lines, e.guiding.lines, snap.Line.Equal) {
		return
	}
	e.guiding.lines = lines
	e.revision++
}

// unguide ends snapping, when a drag does or the tool changes.
func (e *Editor) unguide() {
	e.guide(nil)
	e.guiding = guiding{}
}

// inView are the elements that can be seen, but for some.
func (e *Editor) inView(all element.Map, except map[string]bool) []*element.Element {
	from, to := e.view.Scene(geom.Point{}), e.view.Scene(e.size)
	var out []*element.Element
	for _, el := range e.now.elements {
		if except[el.ID] {
			continue
		}
		if b := all.Bounds(el); from[0] <= b[2] && from[1] <= b[3] && to[0] >= b[0] && to[1] >= b[1] {
			out = append(out, el)
		}
	}
	return out
}

// references are what a drag of some elements snaps to.
func (e *Editor) references(dragged map[string]bool) *snap.References {
	if e.guiding.refs == nil {
		all := e.byID()
		e.guiding.refs = snap.NewReferences(all, e.inView(all, dragged))
	}
	return e.guiding.refs
}

// snapMove returns how far to move the selected elements from where they were.
func (e *Editor) snapMove(from []*element.Element, by geom.Vector, m Modifiers) geom.Vector {
	if !e.snaps(m) {
		e.guide(nil)
		return e.moveOnGrid(e.movable(from), by, by, m)
	}
	var selected []*element.Element
	for _, el := range from {
		if e.now.selected[el.ID] {
			selected = append(selected, el)
		}
	}
	snapped, lines := e.references(e.now.selected).Move(selected, by, e.snapDistance())
	e.guide(lines)
	return e.moveOnGrid(e.movable(from), by, snapped, m)
}

// movable are the elements that are dragged, as they were: those selected and
// what is in frames, but not the elbow arrows that stay with others.
func (e *Editor) movable(from []*element.Element) []*element.Element {
	ids := e.moved(from)
	return slices.DeleteFunc(slices.Clone(from), func(el *element.Element) bool {
		return !ids[el.ID] || el.ContainerID != nil ||
			el.IsElbowArrow() && slices.ContainsFunc([]*element.Binding{el.StartBinding, el.EndBinding}, func(b *element.Binding) bool { return b != nil && !ids[b.ElementID] })
	})
}

// snapSide returns how much further to drag a side or corner of elements.
func (e *Editor) snapSide(were []*element.Element, side Side, by geom.Vector, m Modifiers) geom.Vector {
	if !e.canSnapSide(were, m) {
		return geom.Vector{}
	}
	box := element.NewMap(were).CommonBounds(were)
	var ends [2][]float64 // of the side on each axis
	for i, names := range [2][2]string{{"w", "e"}, {"n", "s"}} {
		switch {
		case side.has(names[0]):
			ends[i] = []float64{box[i] + by[i]}
		case side.has(names[1]):
			ends[i] = []float64{box[i+2] + by[i]}
		default:
			ends[i] = []float64{box[i], box[i+2]}
		}
	}
	var points []geom.Point
	for _, x := range ends[0] {
		for _, y := range ends[1] {
			points = append(points, geom.Point{x, y})
		}
	}
	return e.references(e.now.selected).Pull(points, e.snapDistance())
}

func (e *Editor) canSnapSide(were []*element.Element, m Modifiers) bool {
	return e.snaps(m) && len(were) > 0 && (len(were) > 1 || math.Abs(were[0].Angle) <= straight)
}

// guideBox shows what elements that were resized or drawn are lined up with.
func (e *Editor) guideBox(box element.Bounds, dragged map[string]bool, snaps bool) {
	if !snaps {
		e.guide(nil)
		return
	}
	e.guide(e.references(dragged).Lines(box))
}

// aimNew lines up the crosshair of a tool before it is pressed.
func (e *Editor) aimNew(p geom.Point, m Modifiers) {
	if !e.snaps(m) {
		e.guiding.origin = geom.Vector{}
		e.guide(nil)
		return
	}
	if e.guiding.spots == nil || e.guiding.spotsAt != e.revision {
		all := e.byID()
		e.guiding.spots = snap.Spots(all, e.inView(all, nil))
	}
	origin, lines := snap.Pointer(p, e.guiding.spots, e.snapDistance())
	e.guiding.origin = origin
	e.guide(lines)
	e.guiding.spotsAt = e.revision
}

// startsOnGuides tells whether the crosshair of a tool snaps.
func startsOnGuides(t tool.Type) bool {
	switch t {
	case tool.Rectangle, tool.Diamond, tool.Ellipse, tool.Frame, tool.Text:
		return true
	default:
		return false
	}
}
