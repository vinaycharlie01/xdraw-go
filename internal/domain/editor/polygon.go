package editor

import (
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// This ports togglePolygon of actionLinearEditor.tsx, and the part of
// actionChangeBackgroundColor that closes lines.

// polygonOf closes the points of a line: the last one joins the first if it is
// close to it, and otherwise a new one does.
func polygonOf(points []geom.Point) []geom.Point {
	points = slices.Clone(points)
	last := len(points) - 1
	if len(points) < 4 || geom.Distance(points[0], points[last]) > closing {
		return append(points, points[0])
	}
	points[last] = points[0]
	return points
}

// canClose tells whether a line has enough points to be a polygon.
func canClose(el *element.Element) bool {
	n := len(el.Points)
	return el.Type == element.Line && (n > 3 || n == 3 && !el.Points[0].Equal(el.Points[2], geom.Precision))
}

// closeFilled makes polygons of the selected lines, as they got a background. It
// does nothing if one of them can't be, or something else is selected as well.
func (e *Editor) closeFilled() {
	selected := e.Selection()
	if e.writing != nil || !all(selected, canClose) {
		return
	}
	for _, el := range selected {
		e.changeOne(el.ID, func(el *element.Element) {
			el.Polygon = true
			reshape(el, polygonOf(el.Points))
		})
	}
}

// CanBreakPolygon tells whether only polygons are selected.
func (e *Editor) CanBreakPolygon() bool {
	return all(e.Selection(), func(el *element.Element) bool { return el.Type == element.Line && el.Polygon })
}

// BreakPolygon makes open lines of the selected polygons. They lose their
// background, and the points stay where they are.
func (e *Editor) BreakPolygon() {
	if !e.CanBreakPolygon() || e.busy() {
		return
	}
	for _, el := range e.Selection() {
		e.changeOne(el.ID, func(el *element.Element) { el.Polygon, el.BackgroundColor = false, transparent })
	}
	e.revision++
	e.capture()
}

// all tells whether there are elements, and each of them is as wanted.
func all(els []*element.Element, is func(*element.Element) bool) bool {
	return len(els) > 0 && !slices.ContainsFunc(els, func(el *element.Element) bool { return !is(el) })
}
