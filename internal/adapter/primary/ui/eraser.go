package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

const (
	// eraserRadius is that of the circle that is the pointer of the eraser.
	eraserRadius = 5
	// faint is how visible what the eraser is about to delete still is.
	faint = 0.2
)

var (
	trailColor = s.LightDark(s.RGBA(0, 0, 0, 0.2), s.RGBA(255, 255, 255, 0.2))
	eraserFill = pair("#ffffff", "#000000")
	eraserEdge = pair("#000000", "#ffffff")
)

// erases tells whether the pointer is the circle of the eraser.
func (a *App) erases() bool {
	return a.editor.Tools().Active.Type == tool.Eraser && !a.editor.Panning()
}

// eraser is a layer over the window with the trail and the pointer of the
// eraser. It is painted alone while the trail fades, without the drawing.
func (a *App) eraser() {
	ui.Box().Ref(&a.overlay).PassThrough(true).
		Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill)).
		Draw(func(p *ui.Painter, _ ui.Rect) {
			outline, fades := a.editor.Trail()
			if len(outline) > 3 {
				p.FillPath(smooth(outline, a.editor.View()), trailColor)
			}
			if fades {
				p.AnimationFrame()
			}
			if a.erases() && (a.over || a.pressed) {
				circle := new(ui.Path).Circle(float32(a.at[0]), float32(a.at[1]), eraserRadius)
				p.FillPath(circle, eraserFill)
				p.StrokePath(circle, 1, eraserEdge)
			}
		})
}

// smooth returns a closed outline on the canvas as curves through the middles
// of its sides. It ports getSvgPathFromStroke.
func smooth(outline []geom.Point, v editor.View) *ui.Path {
	path := new(ui.Path)
	start := v.Pixel(outline[0])
	path.MoveTo(float32(start[0]), float32(start[1]))
	for i := 1; i < len(outline)-1; i++ {
		side := v.Pixel(outline[i])
		middle := geom.Center(side, v.Pixel(outline[i+1]))
		path.QuadTo(float32(side[0]), float32(side[1]), float32(middle[0]), float32(middle[1]))
	}
	return path.Close()
}
