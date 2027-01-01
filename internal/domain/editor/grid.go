package editor

import (
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/elbow"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// Grid is what one draws on when it is on. New elements start on it, and what
// is moved, resized or bent ends on it.
type Grid struct {
	On   bool
	Size float64 // between two lines
	Step int     // every so many lines one is stronger
}

func defaultGrid() Grid { return Grid{Size: 20, Step: 5} }

// Grid returns the grid.
func (e *Editor) Grid() Grid { return e.grid }

// ToggleGrid shows or hides the grid. It takes the place of snapping to
// elements.
func (e *Editor) ToggleGrid() {
	e.grid.On = !e.grid.On
	e.snapping = false
	e.guiding = guiding{}
	e.revision++
}

// round is the closest line of the grid.
func (g Grid) round(x float64) float64 { return math.Floor(x/g.Size+0.5) * g.Size }

// onGrid is the closest place on the grid, or the same place if there is no grid
// or Ctrl is held.
func (e *Editor) onGrid(p geom.Point, m Modifiers) geom.Point {
	if !e.grid.On || m.Ctrl {
		return p
	}
	return geom.Point{e.grid.round(p[0]), e.grid.round(p[1])}
}

// moveOnGrid returns how far to move elements so that their top left corner is
// on the grid, but on an axis on which they already snap to something.
func (e *Editor) moveOnGrid(moved []*element.Element, by, snapped geom.Vector, m Modifiers) geom.Vector {
	if !e.grid.On || m.Ctrl || len(moved) == 0 {
		return snapped
	}
	box := element.NewMap(moved).CommonBounds(moved)
	for i := range by {
		if snapped[i] == by[i] {
			snapped[i] = e.grid.round(box[i]+by[i]) - box[i]
		}
	}
	return snapped
}

// outlineOnGrid is where an arrow meets a line of the grid at the outline of a
// shape, close to a place. It ports snapBoundPointToGrid.
func (e *Editor) outlineOnGrid(m element.Map, shape *element.Element, p, next geom.Point) geom.Point {
	box, gap := m.Bounds(shape), shape.BindingGap()
	level := elbow.SideLevel(shape, box, p)
	if shape.Type == element.Ellipse || shape.Type == element.Diamond {
		level = elbow.Level(p, next)
	}
	extent, center := math.Max(shape.Width, shape.Height)+gap*2, box.Center()
	along, across := 1, 0 // the axis that snaps, and the one the line of the grid runs on
	if level {
		along, across = 0, 1
	}
	at := p
	at[across] = e.grid.round(p[across])
	line := geom.Segment{at, at}
	line[0][along], line[1][along] = center[along]-extent, center[along]+extent
	if q, ok := closest(m.Crossings(shape, line, gap), p); ok {
		return q
	}
	return at
}
