package editor

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

const (
	minZoom, maxZoom = 0.1, 30
	zoomStep         = 0.1
	zoomDigits       = 6
	// wheelStep is the most that one event of a wheel counts.
	wheelStep = 10
)

// View says which part of the canvas is shown: how far it is moved, in units of
// the canvas, and how many pixels a unit is.
type View struct {
	Scroll geom.Point
	Zoom   float64
}

// Scene returns the place on the canvas that is shown at a pixel.
func (v View) Scene(p geom.Point) geom.Point {
	return geom.Point{p[0]/v.Zoom - v.Scroll[0], p[1]/v.Zoom - v.Scroll[1]}
}

// Pixel returns the pixel at which a place on the canvas is shown.
func (v View) Pixel(p geom.Point) geom.Point {
	return geom.Point{(p[0] + v.Scroll[0]) * v.Zoom, (p[1] + v.Scroll[1]) * v.Zoom}
}

// zoomTo zooms while the canvas stays in place at a pixel.
func (e *Editor) zoomTo(zoom float64, at geom.Point) {
	next := View{Zoom: geom.Clamp(roundTo(zoom, zoomDigits), minZoom, maxZoom)}
	for i, p := range at {
		base := e.view.Scroll[i] + (p - p/e.view.Zoom)
		next.Scroll[i] = base + -(p - p/next.Zoom)
	}
	e.show(next)
}

func (e *Editor) show(next View) {
	if next != e.view {
		e.view = next
		e.revision++
	}
}

func (e *Editor) scroll(by geom.Vector) {
	next := e.view
	next.Scroll[0] += by[0] / e.view.Zoom
	next.Scroll[1] += by[1] / e.view.Zoom
	e.show(next)
}

// Wheel pans, or zooms while Ctrl is held, which is also how browsers report
// pinching.
func (e *Editor) Wheel(at geom.Point, delta geom.Vector, m Modifiers) {
	if m.Shift && delta[0] == 0 {
		delta = geom.Vector{delta[1], 0}
	}
	if !m.Ctrl {
		e.scroll(delta.Scale(-1))
		return
	}
	d := delta[1]
	if d == 0 {
		return
	}
	size := math.Abs(d)
	capped := d
	if size > wheelStep {
		capped = wheelStep * sign(d)
	}
	zoom := e.view.Zoom - capped/100
	// faster the more it is zoomed in, but not for the small steps of a pinch
	zoom += math.Log10(math.Max(1, e.view.Zoom)) * -sign(d) * math.Min(1, size/20)
	e.zoomTo(zoom, at)
}
