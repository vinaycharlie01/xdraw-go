package ui

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/snap"
)

const (
	degrees = 180 / math.Pi
	// borderGap is between an element and its border.
	borderGap    = 4
	handleRadius = 2
	pointRadius  = editor.PointSize / 2
	sideRadius   = 4
)

// paint draws the drawing, and what shows the selection over it.
func (a *App) paint(p *ui.Painter, r ui.Rect) {
	e, v := a.editor, a.editor.View()
	dark := p.Theme().Dark
	p.Fill(r, paint(color.Themed(e.Background(), dark), 1), 0)
	a.grid(p, r)
	zoom := float32(v.Zoom)
	from, to := v.Scene(geom.Point{}), v.Scene(geom.Point{float64(r.W), float64(r.H)})
	p.Transform(ui.Matrix{A: zoom, D: zoom, X: float32(v.Scroll[0]) * zoom, Y: float32(v.Scroll[1]) * zoom}, func() {
		a.painter.elements(p, e.Elements(), e.Files(), v.Zoom, element.Bounds{from[0], from[1], to[0], to[1]}, func(el *element.Element) float64 {
			if e.Erasing(el) {
				return faint
			}
			return 1
		})
	})
	a.attachment(p)
	a.highlights(p)
	a.selection(p)
	if at, ok := a.tipLit(); ok {
		a.lights(p, at)
	}
	a.guides(p)
	if b := e.Box(); b != nil {
		from, to := v.Pixel(geom.Point{b[0], b[1]}), v.Pixel(geom.Point{b[2], b[3]})
		area := rect(from[0], from[1], to[0]-from[0], to[1]-from[1])
		p.Fill(area, boxColor, 0)
		p.StrokePath(outlineOf(element.Bounds{from[0], from[1], to[0], to[1]}, 0.5, 0), 1, selectionColor)
	}
	a.lasso(p)
}

const (
	lassoDash   = 7
	lassoPeriod = 14
	lassoCycle  = 300 // ms
)

// lasso draws the path being drawn to select, dashed, with the dashes running.
func (a *App) lasso(p *ui.Painter) {
	path := a.editor.Lasso()
	if len(path) < 2 {
		return
	}
	v := a.editor.View()
	line := new(ui.Path)
	for i, pt := range path {
		q := v.Pixel(pt)
		if i == 0 {
			line.MoveTo(float32(q[0]), float32(q[1]))
		} else {
			line.LineTo(float32(q[0]), float32(q[1]))
		}
	}
	start := v.Pixel(path[0])
	line.LineTo(float32(start[0]), float32(start[1]))
	phase := float32(time.Now().UnixMilli()%lassoCycle) / lassoCycle
	fill := new(ui.Path)
	*fill = *line
	p.FillPath(fill.Close(), boxColor)
	p.StrokePath(line.Join(ui.RoundJoin).Cap(ui.RoundCap).Dash(-phase*lassoPeriod, lassoDash, lassoDash), 1, selectionColor)
	p.AnimationFrame()
}

// guides shows what is lined up. It ports renderSnaps.ts.
func (a *App) guides(p *ui.Painter) {
	const cross, end = 2, 8 // how far the marks reach
	lines, v := a.editor.Guides(), a.editor.View()
	if len(lines) == 0 {
		return
	}
	path := new(ui.Path)
	line := func(x1, y1, x2, y2 float64) {
		path.MoveTo(float32(x1), float32(y1)).LineTo(float32(x2), float32(y2))
	}
	for _, l := range lines {
		from, to := v.Pixel(l.Points[0]), v.Pixel(l.Points[len(l.Points)-1])
		line(from[0], from[1], to[0], to[1])
		switch l.Kind {
		case snap.Aligned, snap.Pointing:
			marked := l.Points
			if l.Kind == snap.Pointing {
				marked = marked[:1]
			}
			for _, at := range marked {
				q := v.Pixel(at)
				line(q[0]-cross, q[1]-cross, q[0]+cross, q[1]+cross)
				line(q[0]+cross, q[1]-cross, q[0]-cross, q[1]+cross)
			}
		case snap.Spaced:
			across := func(at geom.Point, by, reach float64) {
				if l.Axis == 0 {
					line(at[0]+by, at[1]-reach, at[0]+by, at[1]+reach)
				} else {
					line(at[0]-reach, at[1]+by, at[0]+reach, at[1]+by)
				}
			}
			middle := geom.Center(from, to)
			across(from, 0, end)
			across(middle, -end/4, end/2)
			across(middle, end/4, end/2)
			across(to, 0, end)
		}
	}
	p.StrokePath(path.Cap(ui.ButtCap), 1, guideColor)
}

// outlineOf returns a box moved by some pixels, turned around its center.
func outlineOf(b element.Bounds, by float64, angle geom.Radians) *ui.Path {
	path, center := new(ui.Path), b.Center()
	for i, corner := range [4]geom.Point{{b[0], b[1]}, {b[2], b[1]}, {b[2], b[3]}, {b[0], b[3]}} {
		q := corner.Rotate(center, angle)
		if x, y := float32(q[0]+by), float32(q[1]+by); i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	return path.Close().Join(ui.MiterJoin)
}

// frameOutline is a box with the corners of a frame, in pixels.
func frameOutline(from, to geom.Point) *ui.Path {
	x1, y1, x2, y2 := float32(from[0]), float32(from[1]), float32(to[0]), float32(to[1])
	return new(ui.Path).MoveTo(x1+frameRadius, y1).LineTo(x2-frameRadius, y1).QuadTo(x2, y1, x2, y1+frameRadius).
		LineTo(x2, y2-frameRadius).QuadTo(x2, y2, x2-frameRadius, y2).
		LineTo(x1+frameRadius, y2).QuadTo(x1, y2, x1, y2-frameRadius).
		LineTo(x1, y1+frameRadius).QuadTo(x1, y1, x1+frameRadius, y1).Close()
}

// border draws a line around a box on the canvas, a bit away from it.
func (a *App) border(p *ui.Painter, b element.Bounds, c s.Color, dash ...float32) {
	a.turnedBorder(p, b, borderGap, 0, c, dash...)
}

func (a *App) turnedBorder(p *ui.Painter, b element.Bounds, gap float64, angle geom.Radians, c s.Color, dash ...float32) {
	v := a.editor.View()
	from, to := v.Pixel(geom.Point{b[0], b[1]}), v.Pixel(geom.Point{b[2], b[3]})
	path := outlineOf(element.Bounds{from[0] - gap, from[1] - gap, to[0] + gap, to[1] + gap}, 0, angle)
	if len(dash) > 0 {
		path.Dash(0, dash...).Cap(ui.ButtCap)
	}
	p.StrokePath(path, 1, c)
}

// attachment shows the shape that an arrow would be attached to. It ports
// renderBindingHighlightForBindableElement_simple.
func (a *App) attachment(p *ui.Painter) {
	e, v := a.editor, a.editor.View()
	near := e.Attachment()
	if near == nil {
		return
	}
	m, el := element.NewMap(e.Elements()), near.To
	pixel := func(q geom.Point) (x, y float32) {
		at := v.Pixel(q.Rotate(m.Center(el), el.Angle))
		return float32(at[0]), float32(at[1])
	}
	width := geom.Clamp(el.StrokeWidth, 1.75, 4) * v.Zoom / math.Max(0.25, v.Zoom)
	draw := func() {
		path := new(ui.Path)
		switch o := el.Outline(0); {
		case el.IsFrameLike():
			from, to := v.Pixel(geom.Point{el.X, el.Y}), v.Pixel(geom.Point{el.X + el.Width, el.Y + el.Height})
			path = frameOutline(from, to)
			width = 2
		case o.Round != nil:
			const parts = 72
			for i := range parts {
				sin, cos := math.Sincos(2 * math.Pi * float64(i) / parts)
				x, y := pixel(geom.Point{o.Round.Center[0] + o.Round.HalfWidth*cos, o.Round.Center[1] + o.Round.HalfHeight*sin})
				if i == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
			path.Close()
		default:
			for _, side := range o.Sides {
				path.MoveTo(pixel(side[0]))
				path.LineTo(pixel(side[1]))
			}
			for _, c := range o.Corners {
				path.MoveTo(pixel(c[0]))
				x1, y1 := pixel(c[1])
				x2, y2 := pixel(c[2])
				x3, y3 := pixel(c[3])
				path.CubeTo(x1, y1, x2, y2, x3, y3)
			}
		}
		p.StrokePath(path, float32(width), attachColor)
	}
	if frame := m.ContainingFrame(el); frame != nil && frame.IsFrameLike() {
		from, to := v.Pixel(geom.Point{frame.X, frame.Y}), v.Pixel(geom.Point{frame.X + frame.Width, frame.Y + frame.Height})
		p.Clip(rect(from[0], from[1], to[0]-from[0], to[1]-from[1]), frameRadius, draw)
	} else {
		draw()
	}
	side := func(q geom.Point, c s.Color) {
		at := v.Pixel(q)
		p.FillPath(new(ui.Path).Circle(float32(at[0]), float32(at[1]), sideRadius), c)
	}
	for _, q := range e.CloseMiddles() {
		side(q, sideColor)
	}
	if near.Middle != nil {
		side(*near.Middle, attachColor)
	}
}

func (a *App) selection(p *ui.Painter) {
	e, v := a.editor, a.editor.View()
	selected := e.Selection()
	if len(selected) == 0 {
		return
	}
	defer a.focuses(p)
	if e.Edited() != nil {
		// drawn twice as in the React app, so that the line hardly shines through
		a.points(p)
		a.points(p)
		if !e.Pressed() {
			a.glow(p)
		}
		return
	}
	a.glow(p)
	if e.Drawing() {
		return
	}
	m := element.NewMap(e.Elements())
	alone := len(selected) == 1
	if !alone || !selected[0].IsLinear() || len(selected[0].Points) > 2 && !selected[0].Elbowed {
		groups, rest := e.Outlines()
		for _, el := range rest {
			gap := float64(borderGap)
			if el.Type == element.Image {
				gap = 0
			}
			if el.Locked {
				a.turnedBorder(p, m.Box(el), gap, el.Angle, lockedColor, 8, 4)
			} else {
				a.turnedBorder(p, m.Box(el), gap, el.Angle, selectionColor)
			}
		}
		for _, g := range groups {
			c := groupColor
			if g.Locked {
				c = lockedColor
			}
			a.border(p, g.Box, c, 8, 4)
		}
	}
	if !alone {
		a.border(p, m.CommonBounds(selected), selectionColor, 2, 2)
	}
	a.points(p)
	for _, part := range e.Segments() {
		q := v.Pixel(part.Middle)
		if part.Pinned {
			dot(p, q, pointRadius, pointFill, pointEdge)
		} else {
			p.FillPath(new(ui.Path).Circle(float32(q[0]), float32(q[1]), pointRadius), middleFill)
		}
	}
	if e.Writing() != nil {
		return
	}
	for _, h := range e.Handles() {
		q := v.Pixel(h.Center)
		const half = editor.HandleSize / 2
		if h.Side == editor.Rotation {
			dot(p, q, half, knobFill, selectionColor)
			continue
		}
		p.Transform(ui.Rotation(float32(h.Angle*degrees)).Then(ui.Translation(float32(q[0]), float32(q[1]))), func() {
			// the line lies half outside of the square
			p.Fill(rect(-half-0.5, -half-0.5, editor.HandleSize+1, editor.HandleSize+1), selectionColor, handleRadius+0.5)
			p.Fill(rect(-half+0.5, -half+0.5, editor.HandleSize-1, editor.HandleSize-1), knobFill, handleRadius-0.5)
		})
	}
}

// points shows the points of the selected line, larger while they are edited. It
// ports renderLinearPointHandles.
func (a *App) points(p *ui.Painter) {
	e, v := a.editor, a.editor.View()
	points, middles := e.Points()
	edited, picked := e.Edited(), e.Picked()
	last := len(points) - 1
	for i, at := range points {
		radius, chosen := float32(pointRadius), slices.Contains(picked, i)
		polygon := e.Selection()[0].Polygon && i == last // the ends are one
		if edited != nil {
			radius = editor.PointSize
			chosen = chosen || polygon && slices.Contains(picked, 0)
		}
		fill := pointFill
		if chosen {
			fill = focusHover
		}
		if i > 0 && !polygon {
			other := points[i-1]
			if i == last {
				other = points[0]
			}
			if at.Equal(other, 2/v.Zoom) { // both are to be seen
				radius *= 1.5
				if !chosen {
					fill = s.RGBA(0, 0, 0, 0)
				}
			}
		}
		dot(p, v.Pixel(at), radius, fill, pointEdge)
	}
	for _, at := range middles {
		q := v.Pixel(at)
		p.FillPath(new(ui.Path).Circle(float32(q[0]), float32(q[1]), pointRadius), middleFill)
	}
}

// glow marks the point of a line under the pointer, unless it is picked.
func (a *App) glow(p *ui.Painter) {
	if at, ok := a.editor.KnobAt(a.at); ok {
		points, _ := a.editor.Points()
		for _, i := range a.editor.Picked() {
			if i < len(points) && points[i] == at {
				return
			}
		}
		a.lights(p, at)
	}
}

func (a *App) lights(p *ui.Painter, at geom.Point) {
	q := a.editor.View().Pixel(at)
	p.FillPath(new(ui.Path).Circle(float32(q[0]), float32(q[1]), editor.PointSize), knobGlow)
}

// tipLit is the end of an arrow under the pointer that a click writes at.
func (a *App) tipLit() (geom.Point, bool) {
	if !a.over {
		return geom.Point{}, false
	}
	return a.editor.TipAt(a.at, a.mods)
}

// focuses shows where the selected arrow points at.
func (a *App) focuses(p *ui.Painter) {
	e, v := a.editor, a.editor.View()
	focuses, tips := e.Focuses()
	for i, at := range focuses {
		from, to := v.Pixel(tips[i]), v.Pixel(at)
		line := new(ui.Path).MoveTo(float32(from[0]), float32(from[1])).LineTo(float32(to[0]), float32(to[1]))
		p.StrokePath(line.Dash(0, 4, 4).Cap(ui.ButtCap), 1, focusEdge)
		fill := pointFill
		if geom.Distance(to, a.at) < editor.FocusNear {
			fill = focusHover
		}
		dot(p, to, editor.FocusSize, fill, focusEdge)
	}
}

func dot(p *ui.Painter, at geom.Point, radius float32, fill, edge s.Color) {
	path := new(ui.Path).Circle(float32(at[0]), float32(at[1]), radius)
	p.FillPath(path, fill)
	p.StrokePath(path, 1, edge)
}
