package ui

import (
	"math"

	"github.com/egoist/mygo/ui"
)

const (
	// closeLines is how near the lines of the grid can get, in pixels. Then only
	// the bold ones are drawn.
	closeLines = 10
	// thinLine and boldLine are how wide the lines can get at a zoom of 1.
	thinLine, boldLine = 1, 4
)

// grid draws the lines that the elements snap to. It ports strokeGrid.
func (a *App) grid(p *ui.Painter, r ui.Rect) {
	g, v := a.editor.Grid(), a.editor.View()
	if !g.On || g.Size <= 0 {
		return
	}
	apart, scale := g.Size*v.Zoom, float64(p.Scale())
	thin, bold := new(ui.Path), new(ui.Path)
	width := func(most float64) float64 { return onPixels(math.Min(1, most*v.Zoom), scale) }
	for axis, room := range [2]float64{float64(r.W), float64(r.H)} {
		across := [2]float64{float64(r.H), float64(r.W)}[axis]
		// the dashes start on the grid too
		start := (math.Mod(v.Scroll[1-axis], g.Size) - 2*g.Size) * v.Zoom
		first := math.Floor(-v.Scroll[axis] / g.Size)
		for i := first; (i*g.Size+v.Scroll[axis])*v.Zoom <= room; i++ {
			path, wide := thin, width(thinLine)
			if g.Step > 1 && math.Mod(i, float64(g.Step)) == 0 {
				path, wide = bold, width(boldLine)
			} else if apart < closeLines {
				continue
			}
			at := float32(sharpAt((i*g.Size+v.Scroll[axis])*v.Zoom, wide, scale))
			if axis == 0 {
				path.MoveTo(at, float32(start)).LineTo(at, float32(across))
			} else {
				path.MoveTo(float32(start), at).LineTo(float32(across), at)
			}
		}
	}
	wide := float32(width(thinLine))
	p.StrokePath(thin.Dash(0, 3*wide, wide+2).Cap(ui.ButtCap), wide, gridThin)
	p.StrokePath(bold.Cap(ui.ButtCap), float32(width(boldLine)), gridBold)
}

// onPixels makes a width a whole number of device pixels, unless it is less than one.
func onPixels(width, scale float64) float64 {
	if width*scale < 1 {
		return width
	}
	return math.Round(width*scale) / scale
}

// sharpAt moves a line so that it covers whole device pixels.
func sharpAt(at, width, scale float64) float64 {
	n := math.Round(width * scale)
	if width*scale < 1 {
		return at
	}
	middle := math.Mod(n, 2) / 2
	return (math.Round(at*scale-middle) + middle) / scale
}
