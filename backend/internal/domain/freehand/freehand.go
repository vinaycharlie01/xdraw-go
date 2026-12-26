// Package freehand outlines pressure-sensitive strokes. It ports
// perfect-freehand 1.2.0 (MIT License, Copyright (c) 2021 Stephen Ruiz Ltd)
// without the parts Xdraw doesn't use: tapered and flat ends.
package freehand

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// Input is a point of the drawn trail. Create one without a known pressure
// with At.
type Input struct {
	geom.Point
	Pressure float64 // NaN when unknown
}

// At is a point whose pressure is unknown.
func At(p geom.Point) Input { return Input{p, math.NaN()} }

// Options shape a stroke.
type Options struct {
	Size       float64
	Thinning   float64
	Smoothing  float64
	Streamline float64
	// SimulatePressure derives the pressure from the speed.
	SimulatePressure bool
	// Easing maps pressure; nil keeps it.
	Easing func(float64) float64 `json:"-"`
	// Last says the stroke is finished, so it ends exactly at its last point.
	Last bool
}

// StrokePoint is a point of the smoothed trail.
type StrokePoint struct {
	Point         geom.Point
	Pressure      float64
	Vector        geom.Vector // towards the previous point
	Distance      float64     // from the previous point
	RunningLength float64
}

func lerp(a, b geom.Point, t float64) geom.Point {
	return geom.Point{a[0] + float64((b[0]-a[0])*t), a[1] + float64((b[1]-a[1])*t)}
}

func rotate(p, c geom.Point, angle float64) geom.Point {
	sin, cos := jsnum.Sin(angle), jsnum.Cos(angle)
	x, y := p[0]-c[0], p[1]-c[1]
	return geom.Point{float64(x*cos) - float64(y*sin) + c[0], float64(x*sin) + float64(y*cos) + c[1]}
}

func unit(v geom.Vector) geom.Vector {
	length := jsnum.Hypot(v[0], v[1])
	return geom.Vector{v[0] / length, v[1] / length}
}

func known(pressure, fallback float64) float64 {
	if pressure >= 0 {
		return pressure
	}
	return fallback
}

// Points smooths the trail.
func Points(input []Input, o Options) []StrokePoint {
	if len(input) == 0 {
		return nil
	}
	t := 0.15 + float64((1-o.Streamline)*0.85)
	switch first := input[0]; len(input) {
	case 1:
		input = []Input{first, {geom.Point{first.Point[0] + 1, first.Point[1] + 1}, first.Pressure}}
	case 2:
		end := input[1].Point
		input = []Input{first}
		for i := 1.0; i < 5; i++ {
			input = append(input, At(lerp(first.Point, end, i/4)))
		}
	}
	prev := StrokePoint{Point: input[0].Point, Pressure: known(input[0].Pressure, 0.25), Vector: geom.Vector{1, 1}}
	out := append(make([]StrokePoint, 0, len(input)), prev)
	started := false
	running := 0.0
	last := len(input) - 1
	for i, in := range input[1:] {
		i++
		p := in.Point
		if !o.Last || i != last {
			p = lerp(prev.Point, in.Point, t)
		}
		if p == prev.Point {
			continue
		}
		distance := jsnum.Hypot(p[1]-prev.Point[1], p[0]-prev.Point[0])
		running += distance
		// drop the noise at the very start of the stroke
		if i < last && !started {
			if running < o.Size {
				continue
			}
			started = true
		}
		prev = StrokePoint{
			Point:         p,
			Pressure:      known(in.Pressure, 0.5),
			Vector:        unit(geom.Vector{prev.Point[0] - p[0], prev.Point[1] - p[1]}),
			Distance:      distance,
			RunningLength: running,
		}
		out = append(out, prev)
	}
	out[0].Vector = geom.Vector{}
	if len(out) > 1 {
		out[0].Vector = out[1].Vector
	}
	return out
}

const rateOfPressureChange = 0.275

// halfTurn is a bit more than π, so that caps close.
var halfTurn = func() float64 { pi := math.Pi; return pi + 1e-4 }()

func (o Options) radius(pressure float64) float64 {
	v := 0.5 - float64(o.Thinning*(0.5-pressure))
	if o.Easing != nil {
		v = o.Easing(v)
	}
	return o.Size * v
}

func (o Options) simulated(pressure, distance float64) float64 {
	speed := min(1, distance/o.Size)
	rate := min(1, 1-speed)
	return min(1, pressure+float64((rate-pressure)*(speed*rateOfPressureChange)))
}

// Outline is the closed outline of the stroke.
func Outline(input []Input, o Options) []geom.Point {
	points := Points(input, o)
	if len(points) == 0 || o.Size <= 0 {
		return nil
	}
	total := points[len(points)-1].RunningLength
	minDistance := jsnum.Pow(o.Size*o.Smoothing, 2)

	pressure := points[0].Pressure
	for _, p := range points[:min(10, len(points))] {
		next := p.Pressure
		if o.SimulatePressure {
			next = o.simulated(pressure, p.Distance)
		}
		pressure = (pressure + next) / 2
	}

	radius := o.radius(points[len(points)-1].Pressure)
	firstRadius := math.NaN()
	prevVector := points[0].Vector
	var left, right []geom.Point
	prevLeft, prevRight := points[0].Point, points[0].Point
	wasSharp := false
	for i, p := range points {
		isLast := i == len(points)-1
		// drop the noise at the very end of the stroke
		if !isLast && total-p.RunningLength < 3 {
			continue
		}
		at := p.Pressure
		if o.Thinning != 0 {
			if o.SimulatePressure {
				at = o.simulated(pressure, p.Distance)
			}
			radius = o.radius(at)
		} else {
			radius = o.Size / 2
		}
		if math.IsNaN(firstRadius) {
			firstRadius = radius
		}
		radius = max(0.01, radius)

		nextVector, nextDot := p.Vector, 1.0
		if !isLast {
			nextVector = points[i+1].Vector
			nextDot = p.Vector.Dot(nextVector)
		}
		nextIsSharp := nextDot < 0
		if p.Vector.Dot(prevVector) < 0 && !wasSharp || nextIsSharp {
			offset := prevVector.Normal().Scale(radius)
			from, to := p.Point.Translate(offset.Scale(-1)), p.Point.Translate(offset)
			for t := 0.0; t <= 1; t += 1.0 / 13 {
				prevLeft = rotate(from, p.Point, halfTurn*t)
				prevRight = rotate(to, p.Point, halfTurn*-t)
				left = append(left, prevLeft)
				right = append(right, prevRight)
			}
			if nextIsSharp {
				wasSharp = true
			}
			continue
		}
		wasSharp = false

		direction := p.Vector
		if !isLast {
			direction = geom.Vector(lerp(geom.Point(nextVector), geom.Point(p.Vector), nextDot))
		}
		offset := direction.Normal().Scale(radius)
		l, r := p.Point.Translate(offset.Scale(-1)), p.Point.Translate(offset)
		if isLast {
			left = append(left, l)
			right = append(right, r)
			continue
		}
		if i <= 1 || geom.DistanceSq(prevLeft, l) > minDistance {
			left = append(left, l)
			prevLeft = l
		}
		if i <= 1 || geom.DistanceSq(prevRight, r) > minDistance {
			right = append(right, r)
			prevRight = r
		}
		pressure = at
		prevVector = p.Vector
	}

	start := points[0].Point
	if len(points) == 1 {
		return dot(start, firstRadius, radius)
	}
	end := points[len(points)-1]
	endCap := end.Point.Translate(end.Vector.Scale(-1).Normal().Scale(radius))
	outline := left
	for t := 1.0 / 29; t < 1; t += 1.0 / 29 {
		outline = append(outline, rotate(endCap, end.Point, halfTurn*3*t))
	}
	startCap := right[0]
	slices.Reverse(right)
	outline = append(outline, right...)
	for t := 1.0 / 13; t <= 1; t += 1.0 / 13 {
		outline = append(outline, rotate(startCap, start, halfTurn*t))
	}
	return outline
}

// dot is the outline of a stroke that went nowhere.
func dot(center geom.Point, firstRadius, radius float64) []geom.Point {
	if firstRadius != 0 {
		radius = firstRadius
	}
	// away from the point one unit to the right and down
	away := geom.Vector{center[0] - (center[0] + 1), center[1] - (center[1] + 1)}
	from := center.Translate(unit(away.Normal()).Scale(-radius))
	var out []geom.Point
	for t := 1.0 / 13; t <= 1; t += 1.0 / 13 {
		out = append(out, rotate(from, center, halfTurn*2*t))
	}
	return out
}
