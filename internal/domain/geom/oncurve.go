package geom

import (
	"errors"
	"math"
)

// The functions in this file port points-on-curve 0.2.0,
// MIT License, Copyright (c) 2020 Preet Shihn.

func lerp(a, b Point, t float64) Point {
	return Point{a[0] + float64((b[0]-a[0])*t), a[1] + float64((b[1]-a[1])*t)}
}

// Bézier flatness, after
// https://seant23.wordpress.com/2010/11/12/offset-bezier-curves/
func (c Curve) flatness() float64 {
	sum := 0.0
	for i := range 2 {
		u := float64(3*c[1][i]) - float64(2*c[0][i]) - c[3][i]
		v := float64(3*c[2][i]) - float64(2*c[3][i]) - c[0][i]
		sum += max(float64(u*u), float64(v*v))
	}
	return sum
}

// maxHalvings is more than any curve needs whose points fit into memory. The
// halves of a huge one stop getting smaller before they are flat.
const maxHalvings = 64

func (c Curve) flatten(tolerance float64, out []Point, limit, halvings int) []Point {
	// A NaN or infinite coordinate never gets flat; the original overflows
	// its stack on one.
	if f := c.flatness(); f < tolerance || !IsFinite(f) || len(out) >= limit || halvings == 0 {
		if len(out) == 0 || math.Sqrt(DistanceSq(out[len(out)-1], c[0])) > 1 {
			out = append(out, c[0])
		}
		return append(out, c[3])
	}
	q1, q2, q3 := lerp(c[0], c[1], .5), lerp(c[1], c[2], .5), lerp(c[2], c[3], .5)
	r1, r2 := lerp(q1, q2, .5), lerp(q2, q3, .5)
	mid := lerp(r1, r2, .5)
	out = Curve{c[0], q1, r1, mid}.flatten(tolerance, out, limit, halvings-1)
	return Curve{mid, r2, q3, c[3]}.flatten(tolerance, out, limit, halvings-1)
}

// PointsOnBezier flattens consecutive cubic Béziers that share their ends. A
// distance above 0 simplifies the result by that much.
func PointsOnBezier(points []Point, tolerance, distance float64) []Point {
	const limit = 1 << 20
	out, _ := PointsOnBezierUpTo(limit, points, tolerance, distance)
	return out
}

// PointsOnBezierUpTo stops dividing curves at about this many points, and also
// returns how many there were before the result was simplified.
func PointsOnBezierUpTo(limit int, points []Point, tolerance, distance float64) (out []Point, count int) {
	for i := 0; i+3 < len(points); i += 3 {
		out = Curve(points[i:i+4]).flatten(tolerance, out, limit, maxHalvings)
	}
	if distance > 0 && len(out) > 0 {
		return Simplify(out, distance), len(out)
	}
	return out, len(out)
}

// Simplify drops points closer than epsilon to the line through their
// neighbours (Ramer-Douglas-Peucker). It needs at least one point.
func Simplify(points []Point, epsilon float64) []Point {
	steps := simplifySteps * len(points)
	return simplify(points, epsilon, nil, &steps)
}

// simplifySteps is how often a point is looked at, on average. About the
// logarithm of their number is usual. A zigzag that fades out would need all
// of them for each point; it keeps more points instead.
const simplifySteps = 100

func simplify(points []Point, epsilon float64, out []Point, steps *int) []Point {
	if *steps -= len(points); *steps < 0 {
		if len(out) > 0 {
			points = points[1:] // that is the end of what came before
		}
		return append(out, points...)
	}
	s, e := points[0], points[len(points)-1]
	maxDistSq, split := 0.0, 1
	for i := 1; i < len(points)-1; i++ {
		p := points[i]
		var dSq float64
		if l2 := DistanceSq(s, e); l2 == 0 {
			dSq = DistanceSq(p, s)
		} else {
			t := (float64((p[0]-s[0])*(e[0]-s[0])) + float64((p[1]-s[1])*(e[1]-s[1]))) / l2
			dSq = DistanceSq(p, lerp(s, e, max(0, min(1, t))))
		}
		if dSq > maxDistSq {
			maxDistSq, split = dSq, i
		}
	}
	if math.Sqrt(maxDistSq) > epsilon {
		out = simplify(points[:split+1], epsilon, out, steps)
		return simplify(points[split:], epsilon, out, steps)
	}
	if len(out) == 0 {
		out = append(out, s)
	}
	return append(out, e)
}

// ErrTooFewPoints is returned for a curve with under three points.
var ErrTooFewPoints = errors.New("a curve must have at least three points")

// CurveToBezier turns a curve through the points into cubic Béziers that
// share their ends.
func CurveToBezier(points []Point, tightness float64) ([]Point, error) {
	n := len(points)
	if n < 3 {
		return nil, ErrTooFewPoints
	}
	if n == 3 {
		return []Point{points[0], points[1], points[2], points[2]}, nil
	}
	s := 1 - tightness
	out := []Point{points[0]}
	for i := range n - 1 {
		p0, p1, p2, p3 := at(points, i-1), points[i], points[i+1], at(points, i+2)
		out = append(out,
			Point{p1[0] + (float64(s*p2[0])-float64(s*p0[0]))/6, p1[1] + (float64(s*p2[1])-float64(s*p0[1]))/6},
			Point{p2[0] + (float64(s*p1[0])-float64(s*p3[0]))/6, p2[1] + (float64(s*p1[1])-float64(s*p3[1]))/6},
			p2,
		)
	}
	return out, nil
}
