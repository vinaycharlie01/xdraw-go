package element

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
)

// Look is what a shape depends on besides its element.
type Look struct {
	Dark      bool
	Exporting bool
	// Background is the canvas color, which fills outlined arrowheads.
	Background string
	// EmbedAllowed reports whether an embeddable's link may be shown; nil
	// means none may.
	EmbedAllowed func(id string) bool
	// Work limits all shapes together; nil limits only each one.
	Work *rough.Work
}

// DefaultLook is a light canvas on the screen.
func DefaultLook() Look { return Look{Background: "#ffffff"} }

// Shape is how an element is drawn, bottom to top.
type Shape struct {
	// Drawables are sketched. The first one of a line or an arrow is its
	// path; the others are arrowheads.
	Drawables []rough.Drawable
	// Stroke is the outline of a freedraw stroke as SVG path data, to be
	// filled in the stroke color.
	Stroke string
}

// What a point of a freedraw stroke and of its outline take of a rough.Work.
const strokeCost, outlineCost = 10, 4

// maxElbowCoordinate is where an elbow arrow counts as broken.
const maxElbowCoordinate = 1e6

// Shape draws the element. Types that aren't sketched, such as text, give an
// empty shape. One that takes too much work gives rough.ErrTooMuch.
func (e *Element) Shape(look Look) (Shape, error) {
	look.Work = rough.NewWork(rough.ShapeWork, look.Work)
	s, err := e.shape(look)
	if err == nil && look.Work.TooMuch() {
		return Shape{}, fmt.Errorf("draw %s %q: %w", e.Type, e.ID, rough.ErrTooMuch)
	}
	return s, err
}

func (e *Element) shape(look Look) (Shape, error) {
	one := func(d rough.Drawable, err error) (Shape, error) {
		if err != nil {
			return Shape{}, fmt.Errorf("draw %s %q: %w", e.Type, e.ID, err)
		}
		return Shape{Drawables: []rough.Drawable{d}}, nil
	}
	switch e.Type {
	case Rect, Iframe, Embeddable:
		return one(e.rectangle(look))
	case Diamond:
		return one(e.diamond(look))
	case Ellipse:
		o := e.roughOptions(false, look)
		if e.IsWedge() {
			return one(rough.EllipseArc(e.Width/2, e.Height/2, e.Width, e.Height, e.Arc.Start, e.Arc.Sweep, o), nil)
		}
		return one(rough.Ellipse(e.Width/2, e.Height/2, e.Width, e.Height, o), nil)
	case Line, Arrow:
		return e.linear(look)
	case FreeDraw:
		var s Shape
		if IsLoop(e.Points, 1) {
			o := e.roughOptions(false, look)
			o.Stroke = rough.None
			s.Drawables = append(s.Drawables, rough.Curve(e.freedrawFillPoints(), o))
		}
		// sharp turns are rounded, which can make many points of each
		if !look.Work.Take(strokeCost * len(e.Points)) {
			return s, nil
		}
		outline := e.FreedrawOutline()
		if look.Work.Take(outlineCost * len(outline)) {
			s.Stroke = strokePath(outline)
		}
		return s, nil
	default: // the others need nothing here
	}
	return Shape{}, nil
}

func dashed(strokeWidth float64) []float64 { return []float64{8, 8 + strokeWidth} }
func dotted(strokeWidth float64) []float64 { return []float64{1.5, 6 + strokeWidth} }

// adjustedRoughness calms down small shapes, which would look messy.
func (e *Element) adjustedRoughness() float64 {
	longer, shorter := max(e.Width, e.Height), min(e.Width, e.Height)
	if shorter >= 20 && longer >= 50 ||
		shorter >= 15 && e.Roundness != nil && e.Type.canRound() ||
		e.IsLinear() && longer >= 50 {
		return e.Roughness
	}
	divisor := 2.0
	if longer < 10 {
		divisor = 3
	}
	return min(e.Roughness/divisor, 2.5)
}

func (e *Element) roughOptions(continuous bool, look Look) rough.Options {
	dark := look.Dark
	o := rough.DefaultOptions()
	o.Work = look.Work
	o.Seed = jsnum.ToInt32(e.Seed)
	o.StrokeWidth = e.StrokeWidth
	if e.StrokeStyle != StrokeSolid {
		// a second stroke would fill the gaps between dashes; a wider single
		// one looks the same as two
		o.DisableMultiStroke = true
		o.StrokeWidth += 0.5
	}
	switch e.StrokeStyle {
	case StrokeDashed:
		o.StrokeLineDash = dashed(e.StrokeWidth)
	case StrokeDotted:
		o.StrokeLineDash = dotted(e.StrokeWidth)
	}
	o.FillWeight = e.StrokeWidth / 2
	o.HachureGap = e.StrokeWidth * 4
	o.Roughness = e.adjustedRoughness()
	o.Stroke = color.Themed(e.StrokeColor, dark)
	o.PreserveVertices = continuous || e.Roughness < Cartoonist

	fill := false
	switch e.Type {
	case Rect, Iframe, Embeddable, Diamond, Ellipse:
		o.FillStyle = e.FillStyle
		fill = !color.IsTransparent(e.BackgroundColor)
		if e.Type == Ellipse {
			o.CurveFitting = 1
		}
	case Line, FreeDraw:
		if IsLoop(e.Points, 1) {
			o.FillStyle = e.FillStyle
			fill = e.BackgroundColor != transparent
		}
	default: // the others need nothing here
	}
	if fill {
		o.Fill = color.Themed(e.BackgroundColor, dark)
	}
	return o
}

// placeholder gives web pages that aren't shown a visible look.
func (e *Element) placeholder(look Look) *Element {
	noFill, noStroke := color.IsTransparent(e.BackgroundColor), color.IsTransparent(e.StrokeColor)
	allowed := look.EmbedAllowed != nil && look.EmbedAllowed(e.ID)
	c := *e
	switch {
	case e.IsIframeLike() && noFill && noStroke && (look.Exporting || e.Type == Embeddable && !allowed):
		c.Roughness = Architect
		c.BackgroundColor = "#d3d3d3"
		c.FillStyle = rough.FillSolid
	case e.Type == Iframe:
		if noStroke {
			c.StrokeColor = "#000000"
		}
		if noFill {
			c.BackgroundColor = "#f4f4f6"
		}
	}
	return &c
}

// path builds SVG path data from commands and coordinates. Numbers of one
// command are paired: "C x y, x y, x y".
type path struct{ b strings.Builder }

func (p *path) String() string { return p.b.String() }

func (p *path) add(command byte, numbers ...float64) {
	if p.b.Len() > 0 {
		p.b.WriteByte(' ')
	}
	p.b.WriteByte(command)
	for i, n := range numbers {
		if i > 0 && i%2 == 0 {
			p.b.WriteByte(',')
		}
		p.b.WriteByte(' ')
		p.b.WriteString(jsnum.String(n))
	}
}

func (e *Element) rectangle(look Look) (rough.Drawable, error) {
	styled := e.placeholder(look)
	w, h := e.Width, e.Height
	if e.Roundness == nil {
		return rough.Rectangle(0, 0, w, h, styled.roughOptions(false, look)), nil
	}
	r := e.CornerRadius(min(w, h))
	var p path
	p.add('M', r, 0)
	p.add('L', w-r, 0)
	p.add('Q', w, 0, w, r)
	p.add('L', w, h-r)
	p.add('Q', w, h, w-r, h)
	p.add('L', r, h)
	p.add('Q', 0, h, 0, h-r)
	p.add('L', 0, r)
	p.add('Q', 0, 0, r, 0)
	return rough.SVGPath(p.String(), styled.roughOptions(true, look))
}

// diamondPoints are the top, right, bottom and left corners.
func (e *Element) diamondPoints() (top, right, bottom, left geom.Point) {
	// the 1 keeps the coordinates from being 0
	x, y := math.Floor(e.Width/2)+1, math.Floor(e.Height/2)+1
	return geom.Point{x, 0}, geom.Point{e.Width, y}, geom.Point{x, e.Height}, geom.Point{0, y}
}

func (e *Element) diamond(look Look) (rough.Drawable, error) {
	top, right, bottom, left := e.diamondPoints()
	if e.Roundness == nil {
		return rough.Polygon([]geom.Point{top, right, bottom, left}, e.roughOptions(false, look)), nil
	}
	v := e.CornerRadius(math.Abs(top[0] - left[0]))
	h := e.CornerRadius(math.Abs(right[1] - top[1]))
	var p path
	corner := func(c geom.Point, x, y float64) { p.add('C', c[0], c[1], c[0], c[1], x, y) }
	p.add('M', top[0]+v, top[1]+h)
	p.add('L', right[0]-v, right[1]-h)
	corner(right, right[0]-v, right[1]+h)
	p.add('L', bottom[0]+v, bottom[1]-h)
	corner(bottom, bottom[0]-v, bottom[1]-h)
	p.add('L', left[0]+v, left[1]+h)
	corner(left, left[0]+v, left[1]-h)
	p.add('L', top[0]-v, top[1]+h)
	corner(top, top[0]+v, top[1]+h)
	return rough.SVGPath(p.String(), e.roughOptions(true, look))
}

// linePoints are the points of a line, at least one.
func (e *Element) linePoints() []geom.Point {
	if len(e.Points) == 0 {
		return []geom.Point{{0, 0}}
	}
	return e.Points
}

func (e *Element) linear(look Look) (Shape, error) {
	var s Shape
	o := e.roughOptions(false, look)
	points := e.linePoints()
	switch {
	case e.IsElbowArrow():
		if slices.ContainsFunc(points, func(p geom.Point) bool {
			return !(math.Abs(p[0]) <= maxElbowCoordinate && math.Abs(p[1]) <= maxElbowCoordinate)
		}) {
			break // not drawn
		}
		d, err := rough.SVGPath(elbowPath(points, elbowRadius), e.roughOptions(true, look))
		if err != nil {
			return s, fmt.Errorf("draw elbow arrow %q: %w", e.ID, err)
		}
		s.Drawables = append(s.Drawables, d)
	case e.Roundness != nil:
		s.Drawables = append(s.Drawables, rough.Curve(points, o))
	case o.Fill != "":
		s.Drawables = append(s.Drawables, rough.Polygon(points, o))
	default:
		s.Drawables = append(s.Drawables, rough.LinearPath(points, o))
	}
	if e.Type != Arrow || len(s.Drawables) == 0 {
		return s, nil
	}
	h := headStyle{e: e, line: s.Drawables[0], options: o, look: look}
	if e.StartArrowhead != nil {
		s.Drawables = append(s.Drawables, h.draw(true, *e.StartArrowhead)...)
	}
	if e.EndArrowhead != nil {
		s.Drawables = append(s.Drawables, h.draw(false, *e.EndArrowhead)...)
	}
	return s, nil
}

// elbowRadius rounds the corners of elbow arrows.
const elbowRadius = 16

// isHorizontal reports whether going from origin to p is mostly sideways.
func isHorizontal(p, origin geom.Point) bool {
	x, y := p[0]-origin[0], p[1]-origin[1]
	return x > math.Abs(y) || x <= -math.Abs(y)
}

func elbowPath(route []geom.Point, radius float64) string {
	// A jog too short to see is drawn straight, as its two corners would make
	// a knot: a segment under 1px between two longer ones heading the same
	// way.
	isJog := func(i int) bool {
		if i < 2 || i > len(route)-2 {
			return false
		}
		a, b, c, d := route[i-2], route[i-1], route[i], route[i+1]
		return geom.Distance(b, c) < 1 && geom.Distance(a, b) >= 1 && geom.Distance(c, d) >= 1 &&
			geom.VectorFrom(b, a).Dot(geom.VectorFrom(d, c)) > 0
	}
	points := make([]geom.Point, 0, len(route))
	for i, p := range route {
		if !isJog(i) && !isJog(i+1) {
			points = append(points, p)
		}
	}
	// towards is the point a corner's radius away from it.
	towards := func(corner, other geom.Point, horizontal bool, distance float64) geom.Point {
		axis := 1
		if horizontal {
			axis = 0
		}
		if other[axis] < corner[axis] {
			distance = -distance
		}
		corner[axis] += distance
		return corner
	}
	var p path
	p.add('M', points[0][0], points[0][1])
	for i := 1; i < len(points)-1; i++ {
		prev, point, next := points[i-1], points[i], points[i+1]
		r := min(radius, geom.Distance(point, next)/2, geom.Distance(point, prev)/2)
		from := towards(point, prev, isHorizontal(point, prev), r)
		to := towards(point, next, isHorizontal(next, point), r)
		p.add('L', from[0], from[1])
		p.add('Q', point[0], point[1], to[0], to[1])
	}
	last := points[len(points)-1]
	p.add('L', last[0], last[1])
	return p.String()
}
