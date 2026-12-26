package editor

import (
	"maps"
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/laser"
)

const (
	// eraserReach is how far from a freehand stroke the eraser reaches, in
	// pixels, and minEraserReach on the canvas.
	eraserReach, minEraserReach = 5, 2.25
	// strokeReach is how far the box of a freehand stroke is looked beyond.
	strokeReach = 15
)

// erasing is what the eraser did since it was pressed.
type erasing struct {
	marked map[string]bool // what goes when it is released
	trail  *laser.Trail
	marks  int // grows with every change of marked
	// shapes are the outlines that were needed so far, as they cost the most.
	// Elements are replaced rather than changed.
	shapes map[*element.Element]*outlined
}

// outlined is the outline of an element.
type outlined struct {
	shape
	sides []geom.Point
	solid bool
}

// Erasing tells whether an element goes when the eraser is released. What is in
// a frame goes with it.
func (e *Editor) Erasing(el *element.Element) bool {
	return e.erasing.marked[el.ID] || el.FrameID != nil && e.erasing.marked[*el.FrameID]
}

// Marks grows with every change of what the eraser is about to delete, which
// doesn't change the drawing yet.
func (e *Editor) Marks() int { return e.erasing.marks }

// Trail is the outline of what the eraser leaves behind on the canvas, or nil.
// It tells whether that fades, and so has to be drawn again.
func (e *Editor) Trail() (outline []geom.Point, fades bool) {
	if e.erasing.trail == nil {
		return nil, false
	}
	now := e.source.Now()
	return e.erasing.trail.Outline(now, e.view.Zoom), e.erasing.trail.Fading(now)
}

// erase marks what the eraser is moved over, and with Alt takes the marks off
// again. A click deletes what is there. It ports eraser/index.ts, and what
// App.tsx does with the eraser when the pointer is released.
func (e *Editor) erase(at geom.Point, _ Modifiers) gesture {
	from := e.view.Scene(at)
	e.erasing.marked, e.erasing.trail = map[string]bool{}, laser.NewTrail(from, e.source.Now())
	e.erasing.shapes = map[*element.Element]*outlined{}
	last, clicked := at, true
	move := func(to geom.Point, m Modifiers) {
		if to == last {
			return
		}
		p := e.view.Scene(to)
		e.erasing.trail.Add(p, e.source.Now())
		e.mark(geom.Segment{from, p}, !m.Alt)
		last, from, clicked = to, p, false
	}
	return gesture{move: move, up: func(to geom.Point, m Modifiers) {
		move(to, m)
		gone := e.erasing.marked
		if clicked {
			for _, el := range e.under(from) {
				gone[el.ID] = true
			}
		}
		for _, el := range e.now.elements {
			if e.Erasing(el) {
				gone[el.ID] = true
			}
		}
		e.erasing.marked, e.erasing.trail, e.erasing.shapes = nil, nil, nil
		e.erasing.marks++
		e.remove(gone)
		e.capture()
	}}
}

// mark marks what the eraser reaches on its way, or takes the marks off.
func (e *Editor) mark(way geom.Segment, on bool) {
	all, marked := e.byID(), e.erasing.marked
	for _, el := range e.now.elements {
		if el.Locked || marked[el.ID] == on || !e.erases(all, el, way) {
			continue
		}
		if ids := e.together(el); on {
			maps.Copy(marked, ids)
		} else {
			maps.DeleteFunc(marked, func(id string, _ bool) bool { return ids[id] })
		}
		e.erasing.marks++
	}
}

// under are all elements at a place, without labels.
func (e *Editor) under(p geom.Point) []*element.Element {
	var out []*element.Element
	m := e.byID()
	for _, el := range e.now.elements {
		if !el.Locked && (el.Type != element.Text || m.Container(el) == nil) && e.hits(m, el, p) {
			out = append(out, el)
		}
	}
	return out
}

// erases tells whether the eraser, moved along a line, reaches an element.
func (e *Editor) erases(m element.Map, el *element.Element, l geom.Segment) bool {
	// how far from its outline, and from the box around it, the eraser reaches
	reach, around := 0.0, el.StrokeWidth/2
	switch {
	case el.Type == element.FreeDraw:
		reach, around = math.Max(minEraserReach, eraserReach/e.view.Zoom), strokeReach
	case el.Type == element.Arrow || el.Type == element.Line && !el.Polygon:
		reach = math.Max(el.StrokeWidth, el.StrokeWidth*2/e.view.Zoom)
	}
	b := m.Bounds(el)
	if around *= 2; min(l[0][0], l[1][0]) > b[2]+around || max(l[0][0], l[1][0]) < b[0]-around ||
		min(l[0][1], l[1][1]) > b[3]+around || max(l[0][1], l[1][1]) < b[1]-around {
		return false
	}
	s := e.erasing.shapes[el]
	if s == nil {
		s = &outlined{shape: outline(m, el), solid: solid(m, el) || el.Type == element.FreeDraw}
		s.sides = s.polygon()
		e.erasing.shapes[el] = s
	}
	return s.solid && s.includes(l[1]) || s.touches(l, reach)
}

// touches tells whether a line comes as close to the outline as it reaches.
func (s *outlined) touches(l geom.Segment, reach float64) bool {
	l = l.Rotate(-s.angle, s.center)
	low := geom.Point{min(l[0][0], l[1][0]) - reach, min(l[0][1], l[1][1]) - reach}
	high := geom.Point{max(l[0][0], l[1][0]) + reach, max(l[0][1], l[1][1]) + reach}
	for i := range len(s.sides) - 1 {
		a, b := s.sides[i], s.sides[i+1]
		if max(a[0], b[0]) < low[0] || min(a[0], b[0]) > high[0] || max(a[1], b[1]) < low[1] || min(a[1], b[1]) > high[1] {
			continue // most are far away
		}
		if geom.SegmentDistance(l, geom.Segment{a, b}) <= reach {
			return true
		}
	}
	return false
}
