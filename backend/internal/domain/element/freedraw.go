package element

import (
	"math"
	"strings"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/freehand"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/laser"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/rough"
)

const (
	variableSize      = 4.25 // stroke widths
	constantSize      = 1.4  // stroke widths
	collisionDetail   = 0.2
	defaultStreamline = 0.5
	fillDetail        = 0.75
)

func (e *Element) isConstantWidth() bool {
	return e.StrokeOptions != nil && e.StrokeOptions.Variability == VariabilityConstant
}

func (e *Element) streamline() float64 {
	if e.StrokeOptions != nil && e.StrokeOptions.Streamline != nil {
		return *e.StrokeOptions.Streamline
	}
	return defaultStreamline
}

func (e *Element) strokeInput(withPressure bool) []freehand.Input {
	input := make([]freehand.Input, len(e.Points))
	for i, p := range e.Points {
		input[i] = freehand.At(p)
		if withPressure && i < len(e.Pressures) {
			input[i].Pressure = e.Pressures[i]
		}
	}
	return input
}

// FreedrawOutline is the outline of a freedraw stroke.
func (e *Element) FreedrawOutline() []geom.Point {
	if e.isConstantWidth() {
		o := laser.DefaultOptions()
		o.Size = e.StrokeWidth * constantSize
		o.Streamline = e.streamline()
		o.Simplify = 0
		o.SizeMapping = func(d laser.SizeDetails) float64 { return max(0.1, d.Pressure) }
		pointer := laser.New(o)
		for _, p := range e.Points {
			pointer.Add(laser.Point{p[0], p[1], 1})
		}
		outline := pointer.Outline()
		out := make([]geom.Point, len(outline))
		for i, p := range outline {
			out[i] = geom.Point{p[0], p[1]}
		}
		return out
	}
	simulate := e.SimulatePressure == nil || *e.SimulatePressure
	recorded := e.SimulatePressure == nil || !*e.SimulatePressure
	input := e.strokeInput(recorded)
	if len(input) == 0 && recorded {
		input = []freehand.Input{{Pressure: 0.5}}
	}
	return freehand.Outline(input, freehand.Options{
		SimulatePressure: simulate,
		Size:             e.StrokeWidth * variableSize,
		Thinning:         0.6,
		Smoothing:        0.5,
		Streamline:       e.streamline(),
		Easing:           func(t float64) float64 { return jsnum.Sin(t * math.Pi / 2) },
		Last:             true,
	})
}

// FreedrawMaxRadius is the most a freedraw stroke reaches from its points.
func (e *Element) FreedrawMaxRadius() float64 {
	if e.isConstantWidth() {
		return e.StrokeWidth * constantSize
	}
	return float64(e.StrokeWidth*variableSize) + 3
}

// FreedrawCenterline is the smoothed trail of a freedraw stroke.
func (e *Element) FreedrawCenterline() []geom.Point {
	points := freehand.Points(e.strokeInput(false), freehand.Options{
		Size: e.StrokeWidth * variableSize, Streamline: e.streamline(), Last: true,
	})
	out := make([]geom.Point, len(points))
	for i, p := range points {
		out[i] = p.Point
	}
	return out
}

func (e *Element) freedrawFillPoints() []geom.Point { return geom.Simplify(e.Points, fillDetail) }

// FreedrawFill is the area a closed freedraw stroke fills, without the jitter.
func (e *Element) FreedrawFill() geom.Polygon {
	o := rough.DefaultOptions()
	o.Roughness = 0
	o.DisableMultiStroke = true
	var points []geom.Point
	for _, op := range pathOps(rough.Curve(e.freedrawFillPoints(), o)) {
		for d := op.Args(); len(d) > 0; d = d[2:] {
			points = append(points, geom.Point{d[0], d[1]})
		}
	}
	return geom.NewPolygon(geom.PointsOnBezier(points, 0.5, 0)...)
}

// strokePath joins the points of an outline by quadratic curves.
func strokePath(points []geom.Point) string {
	if len(points) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(points) * 28)
	write := func(p geom.Point) {
		b.WriteByte(' ')
		b.WriteString(truncated(p[0]))
		b.WriteByte(',')
		b.WriteString(truncated(p[1]))
	}
	b.WriteByte('M')
	write(points[0])
	b.WriteString(" Q")
	for i, p := range points {
		write(p)
		write(geom.Center(p, points[(i+1)%len(points)]))
	}
	b.WriteString(" L")
	write(points[0])
	b.WriteString(" Z")
	return b.String()
}

// truncated prints a number with at most two decimals, cutting off the rest of
// its digits and a negative exponent.
func truncated(v float64) string {
	s := jsnum.String(v)
	dot := strings.IndexByte(s, '.')
	if dot < 0 {
		return s
	}
	end := dot + 1
	for end < len(s) && end < dot+3 && '0' <= s[end] && s[end] <= '9' {
		end++
	}
	return s[:end] + strings.TrimLeft(s[end:], "0123456789e-")
}
