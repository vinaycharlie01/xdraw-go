// Package rough draws shapes that look sketched by hand. It ports
// packages/sloppy, itself a port of roughjs 4.6.4, hachure-fill 0.5.2,
// path-data-parser 0.1.0 and points-on-path 0.2.1 (MIT License, Copyright (c)
// Preet Shihn).
//
// The look of every existing drawing depends on the exact sequence of random
// draws, so the order of the calls in this package is part of its behavior.
package rough

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/jsnum"
)

// Point is a coordinate pair.
type Point = geom.Point

// None is the color that draws nothing.
const None = "none"

// Fill styles.
const (
	FillHachure    = "hachure"
	FillCrossHatch = "cross-hatch"
	FillSolid      = "solid"
	FillZigzag     = "zigzag"
	FillDots       = "dots"
	FillDashed     = "dashed"
	FillZigzagLine = "zigzag-line"
)

// Options control the look of a shape. Start from DefaultOptions.
type Options struct {
	MaxRandomnessOffset    float64
	Roughness              float64
	Bowing                 float64
	Stroke                 string
	StrokeWidth            float64
	CurveFitting           float64
	CurveTightness         float64
	CurveStepCount         float64
	Fill                   string // empty for no fill
	FillStyle              string
	FillWeight             float64 // negative for half the stroke width
	HachureAngle           float64
	HachureGap             float64 // negative for four stroke widths
	Simplification         float64
	DashOffset             float64
	DashGap                float64
	ZigzagOffset           float64
	Seed                   int32 // 0 for a different look each time
	StrokeLineDash         []float64
	StrokeLineDashOffset   float64
	FillLineDash           []float64
	FillLineDashOffset     float64
	DisableMultiStroke     bool
	DisableMultiStrokeFill bool
	PreserveVertices       bool
	FillShapeRoughnessGain float64

	// Work limits what is drawn; nil allows ShapeWork. A fill that takes more
	// is left out, or cut short.
	Work *Work

	// Unseeded stands in for Math.random; nil is math/rand.
	Unseeded func() float64

	// rand is created by the first draw and shared by later copies.
	rand *jsnum.Random
}

// DefaultOptions returns rough.js's defaults.
func DefaultOptions() Options {
	return Options{
		MaxRandomnessOffset:    2,
		Roughness:              1,
		Bowing:                 1,
		Stroke:                 "#000",
		StrokeWidth:            1,
		CurveFitting:           0.95,
		CurveStepCount:         9,
		FillStyle:              FillHachure,
		FillWeight:             -1,
		HachureAngle:           -41,
		HachureGap:             -1,
		DashOffset:             -1,
		DashGap:                -1,
		ZigzagOffset:           -1,
		FillShapeRoughnessGain: 0.8,
	}
}

func (o *Options) unseeded() float64 {
	if o.Unseeded != nil {
		return o.Unseeded()
	}
	return rand.Float64() //nolint:gosec // decides looks, not secrets
}

func (o *Options) random() float64 {
	if o.rand == nil {
		o.rand = jsnum.NewRandom(o.Seed, o.unseeded)
	}
	return o.rand.Next()
}

// OpKind is a drawing instruction.
type OpKind uint8

// Drawing instructions, with how many numbers each takes.
const (
	Move    OpKind = iota // 2
	LineTo                // 2
	CurveTo               // 6
)

// Op is one drawing instruction and its coordinates.
type Op struct {
	Kind OpKind
	Data [6]float64
}

func moveTo(x, y float64) Op { return Op{Kind: Move, Data: [6]float64{x, y}} }
func lineTo(x, y float64) Op { return Op{Kind: LineTo, Data: [6]float64{x, y}} }

// Args returns the coordinates the instruction uses.
func (o Op) Args() []float64 {
	if o.Kind == CurveTo {
		return o.Data[:]
	}
	return o.Data[:2]
}

// SetKind says how a set of instructions is painted.
type SetKind uint8

const (
	// Path is stroked in the stroke color.
	Path SetKind = iota
	// FillPath is filled in the fill color.
	FillPath
	// FillSketch is stroked in the fill color.
	FillSketch
)

// OpSet is a list of instructions painted together.
type OpSet struct {
	Kind SetKind
	Ops  []Op
}

// SVGPath returns the d attribute. Negative decimals keep every digit.
func (s OpSet) SVGPath(decimals int) string {
	var b strings.Builder
	b.Grow(len(s.Ops) * 64)
	num := func(v float64) {
		if decimals >= 0 {
			v = jsnum.Fixed(v, decimals)
		}
		b.WriteString(jsnum.String(v))
	}
	for i, op := range s.Ops {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte("MLC"[op.Kind])
		for k, v := range op.Args() {
			if k > 0 {
				if k%2 == 0 {
					b.WriteByte(',')
				}
				b.WriteByte(' ')
			}
			num(v)
		}
	}
	return b.String()
}

// Drawable is a finished shape.
type Drawable struct {
	Shape   string
	Options Options
	Sets    []OpSet
}

// FillStrokeWidth is the line width of a sketched fill.
func (o Options) FillStrokeWidth() float64 {
	if o.FillWeight < 0 {
		return o.StrokeWidth / 2
	}
	return o.FillWeight
}

// Line draws a line.
func Line(x1, y1, x2, y2 float64, o Options) Drawable {
	return Drawable{"line", o, []OpSet{{Path, doubleLine(x1, y1, x2, y2, &o, false)}}}
}

// LinearPath draws an open path of straight lines.
func LinearPath(points []Point, o Options) Drawable {
	return Drawable{"linearPath", o, []OpSet{{Path, linearPath(points, false, &o)}}}
}

// Rectangle draws a rectangle.
func Rectangle(x, y, width, height float64, o Options) Drawable {
	d := Polygon([]Point{{x, y}, {x + width, y}, {x + width, y + height}, {x, y + height}}, o)
	d.Shape = "rectangle"
	return d
}

// Polygon draws a closed path of straight lines.
func Polygon(points []Point, o Options) Drawable {
	outline := OpSet{Path, linearPath(points, true, &o)}
	var sets []OpSet
	if o.Fill != "" {
		if o.FillStyle == FillSolid {
			sets = append(sets, solidFill([][]Point{points}, &o))
		} else {
			// The fillers rotate the points in place and back.
			sets = append(sets, patternFill([][]Point{slices.Clone(points)}, &o))
		}
	}
	return finish("polygon", sets, outline, o)
}

func finish(shape string, sets []OpSet, outline OpSet, o Options) Drawable {
	if o.Stroke != None {
		sets = append(sets, outline)
	}
	return Drawable{shape, o, sets}
}

// Ellipse draws an ellipse around the center (x, y).
func Ellipse(x, y, width, height float64, o Options) Drawable {
	params := newEllipseParams(width, height, &o)
	outline, estimated := ellipseWithParams(x, y, params, &o)
	var sets []OpSet
	if o.Fill != "" {
		if o.FillStyle == FillSolid {
			ops, _ := ellipseWithParams(x, y, params, &o)
			sets = append(sets, OpSet{FillPath, ops})
		} else {
			sets = append(sets, patternFill([][]Point{estimated}, &o))
		}
	}
	return finish("ellipse", sets, OpSet{Path, outline}, o)
}

// Circle draws a circle around the center (x, y).
func Circle(x, y, diameter float64, o Options) Drawable {
	d := Ellipse(x, y, diameter, diameter, o)
	d.Shape = "circle"
	return d
}

// EllipseArc draws a wedge of an ellipse centered at (x, y): the arc starting
// at start and running over sweep (radians, clockwise on screen, 0 = 3
// o'clock), closed through the center.
func EllipseArc(x, y, width, height, start, sweep float64, o Options) Drawable {
	arc := newEllipseArc(x, y, width, height, start, sweep, &o)
	var sets []OpSet
	if o.Fill != "" {
		sets = append(sets, arc.fill(&o))
	}
	return finish("ellipseArc", sets, OpSet{Path, arc.ops}, o)
}

// Curve draws a smooth curve through the points.
func Curve(points []Point, o Options) Drawable {
	outline := OpSet{Path, curveThrough(points, &o)}
	var sets []OpSet
	if o.Fill != "" && o.Fill != None && len(points) >= 3 {
		if o.FillStyle == FillSolid {
			sets = append(sets, OpSet{FillPath, merged(curveThrough(points, o.fillShape()))})
		} else if bezier, err := geom.CurveToBezier(points, 0); err == nil {
			sets = append(sets, patternFill([][]Point{o.pointsOn(bezier, 10, (1+o.Roughness)/2)}, &o))
		}
	}
	return finish("curve", sets, outline, o)
}

// fillShape is the options for the outline of a solid fill.
func (o *Options) fillShape() *Options {
	f := *o
	f.DisableMultiStroke = true
	if f.Roughness != 0 {
		f.Roughness += o.FillShapeRoughnessGain
	}
	return &f
}

// merged joins the subpaths into one.
func merged(ops []Op) []Op {
	out := make([]Op, 0, len(ops))
	for i, op := range ops {
		if i == 0 || op.Kind != Move {
			out = append(out, op)
		}
	}
	return out
}

// SVGPath draws SVG path data.
func SVGPath(d string, o Options) (Drawable, error) {
	if d == "" {
		return Drawable{Shape: "path", Options: o}, nil
	}
	d = strings.ReplaceAll(d, "\n", " ")
	d = afterMinus.ReplaceAllString(d, "-")

	segments, err := parsePath(d)
	if err != nil {
		return Drawable{}, err
	}
	segments = normalize(absolutize(segments))

	simplified := o.Simplification != 0 && o.Simplification < 1
	distance := (1 + o.Roughness) / 2
	if simplified {
		distance = 4 - 4*o.Simplification
	}
	outlines := pointsOnPath(segments, 1, distance, &o)
	shape := OpSet{Path, svgPath(segments, &o)}

	var sets []OpSet
	if o.Fill != "" && o.Fill != "transparent" && o.Fill != None {
		switch {
		case o.FillStyle != FillSolid:
			sets = append(sets, patternFill(outlines, &o))
		case len(outlines) == 1:
			sets = append(sets, OpSet{FillPath, merged(svgPath(segments, o.fillShape()))})
		default:
			sets = append(sets, solidFill(outlines, &o))
		}
	}
	if o.Stroke != None {
		if simplified {
			for _, points := range outlines {
				sets = append(sets, OpSet{Path, linearPath(points, false, &o)})
			}
		} else {
			sets = append(sets, shape)
		}
	}
	return Drawable{"path", o, sets}, nil
}
