package geom

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// At returns the point at parameter t.
func (c Curve) At(t float64) Point {
	u := 1 - t
	u3, u2, t2, t3 := jsnum.Pow(u, 3), u*u, t*t, jsnum.Pow(t, 3)
	axis := func(i int) float64 {
		return float64(u3*c[0][i]) + float64(3*u2*t*c[1][i]) + float64(3*u*t2*c[2][i]) + float64(t3*c[3][i])
	}
	return Point{axis(0), axis(1)}
}

// solve finds the parameters at which the curve and the segment meet, by
// Newton's method from a starting guess.
func (c Curve) solve(l Segment, t0, s0, tolerance float64, iterLimit int) (t, s float64, ok bool) {
	for range iterLimit {
		bt := 1 - t0
		bt2 := bt * bt
		bt3 := bt2 * bt
		tt := t0 * t0
		ttt := tt * t0

		var f, df, ds [2]float64
		for i := range 2 {
			bezier := float64(bt3*c[0][i]) + float64(3*bt2*t0*c[1][i]) + float64(3*bt*tt*c[2][i]) + float64(ttt*c[3][i])
			f[i] = bezier - (l[0][i] + float64(s0*(l[1][i]-l[0][i])))
			df[i] = float64(-3*bt2*c[0][i]) + float64(3*bt2*c[1][i]) - float64(6*bt*t0*c[1][i]) -
				float64(3*tt*c[2][i]) + float64(6*bt*t0*c[2][i]) + float64(3*tt*c[3][i])
			ds[i] = -(l[1][i] - l[0][i])
		}
		// NaN counts as converged, as in the original's loop condition.
		if e := math.Abs(f[0]) + math.Abs(f[1]); !(e >= tolerance) {
			return t0, s0, true
		}
		det := float64(df[0]*ds[1]) - float64(ds[0]*df[1])
		if math.Abs(det) < 1e-12 {
			return 0, 0, false
		}
		inv := 1 / det
		t0 += float64(inv * (float64(ds[1]*-f[0]) - float64(ds[0]*-f[1])))
		s0 += float64(inv * (float64(-df[1]*-f[0]) + float64(df[0]*-f[1])))
	}
	return 0, 0, false
}

// IntersectSegment returns a point where the curve meets the segment. Like the
// original it reports the first one its three guesses lead to, not all.
func (c Curve) IntersectSegment(l Segment) (Point, bool) {
	return c.IntersectSegmentWithin(l, 1e-2, 4)
}

// IntersectSegmentWithin is IntersectSegment with a chosen accuracy.
func (c Curve) IntersectSegmentWithin(l Segment, tolerance float64, iterLimit int) (Point, bool) {
	for _, guess := range [3]float64{0.5, 0.2, 0.8} {
		t, s, ok := c.solve(l, guess, 0, tolerance, iterLimit)
		if ok && !(t < 0 || t > 1 || s < 0 || s > 1) {
			return c.At(t), true
		}
	}
	return Point{}, false
}

// ClosestTolerance is the default accuracy for finding a closest point.
const ClosestTolerance = 1e-3

// ClosestParameter returns the parameter of the point nearest to p.
func (c Curve) ClosestParameter(p Point, tolerance float64) float64 {
	const maxSteps = 30
	dist := func(t float64) float64 { return Distance(p, c.At(t)) }

	closest, best := 0, math.Inf(1)
	for step := 0; step <= maxSteps; step++ {
		if d := dist(float64(step) / maxSteps); d < best {
			best, closest = d, step
		}
	}
	lo := max(float64(closest-1)/maxSteps, 0)
	hi := min(float64(closest+1)/maxSteps, 1)
	k := float64(closest) / maxSteps
	for hi-lo > tolerance {
		k = (hi + lo) / 2
		if dist(k-tolerance) < dist(k+tolerance) {
			hi = k
		} else {
			lo = k
		}
	}
	return k
}

// ClosestPoint returns the point of the curve nearest to p.
func (c Curve) ClosestPoint(p Point, tolerance float64) Point {
	return c.At(c.ClosestParameter(p, tolerance))
}

// Distance is the distance from p to the curve.
func (c Curve) Distance(p Point, tolerance float64) float64 {
	return Distance(p, c.ClosestPoint(p, tolerance))
}

// Tangent is the derivative at parameter t.
func (c Curve) Tangent(t float64) Vector {
	u := 1 - t
	axis := func(i int) float64 {
		return float64(-3*u*u*c[0][i]) + float64(3*u*u*c[1][i]) - float64(6*t*u*c[1][i]) -
			float64(3*t*t*c[2][i]) + float64(6*t*u*c[2][i]) + float64(3*t*t*c[3][i])
	}
	return Vector{axis(0), axis(1)}
}

func at(points []Point, i int) Point { return points[min(max(i, 0), len(points)-1)] }

// CatmullRomQuadratic approximates a curve through the points by quadratic
// Béziers, each given as its control point and its end.
func CatmullRomQuadratic(points []Point, tension float64) [][2]Point {
	var out [][2]Point
	for i := 0; i < len(points)-1; i++ {
		p0, p1, p2 := at(points, i-1), points[i], points[i+1]
		out = append(out, [2]Point{{
			p1[0] + float64((p2[0]-p0[0])*tension)/2,
			p1[1] + float64((p2[1]-p0[1])*tension)/2,
		}, p2})
	}
	return out
}

// CatmullRomCubic approximates a curve through the points by cubic Béziers.
func CatmullRomCubic(points []Point, tension float64) []Curve {
	var out []Curve
	for i := 0; i < len(points)-1; i++ {
		p0, p1, p2, p3 := at(points, i-1), points[i], points[i+1], at(points, i+2)
		out = append(out, Curve{
			p1,
			{p1[0] + float64((p2[0]-p0[0])*tension)/3, p1[1] + float64((p2[1]-p0[1])*tension)/3},
			{p2[0] - float64((p3[0]-p1[0])*tension)/3, p2[1] - float64((p3[1]-p1[1])*tension)/3},
			p2,
		})
	}
	return out
}

// Offset samples a line parallel to the curve in steps+1 points.
func (c Curve) Offset(offset float64, steps int) []Point {
	out := make([]Point, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		normal := c.Tangent(t).Normalize().Normal()
		out = append(out, c.At(t).Translate(normal.Scale(offset)))
	}
	return out
}

// OffsetQuadratic samples a line parallel to a quadratic Bézier in steps+1
// points.
func OffsetQuadratic(p0, p1, p2 Point, offset float64, steps int) []Point {
	out := make([]Point, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1 - t
		var p Point
		var tangent Vector
		for k := range 2 {
			p[k] = float64(u*u*p0[k]) + float64(2*u*t*p1[k]) + float64(t*t*p2[k])
			tangent[k] = float64(2*u*(p1[k]-p0[k])) + float64(2*t*(p2[k]-p1[k]))
		}
		out = append(out, p.Translate(tangent.Normalize().Normal().Scale(offset)))
	}
	return out
}

// Length is the arc length.
func (c Curve) Length() float64 { return c.lengthOver(0.5, 0.5) }

// LengthTo is the arc length from the start to parameter t.
func (c Curve) LengthTo(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return c.Length()
	}
	return c.lengthOver(t/2, t/2)
}

// lengthOver integrates the speed over center±half by Legendre-Gauss
// quadrature.
func (c Curve) lengthOver(half, center float64) float64 {
	sum := 0.0
	for i, x := range gaussT {
		sum += float64(gaussC[i] * c.Tangent(float64(half*x)+center).Length())
	}
	return half * sum
}

// AtLength returns the point a fraction of the arc length along the curve.
// totalLength is c.Length().
func (c Curve) AtLength(fraction, totalLength float64) Point {
	if fraction <= 0 {
		return c.At(0)
	}
	if fraction >= 1 {
		return c.At(1)
	}
	target := totalLength * fraction
	lo, hi, t := 0.0, 1.0, fraction
	for range 20 {
		length := c.LengthTo(t)
		if math.Abs(length-target) < totalLength*0.0001 {
			break
		}
		if length < target {
			lo = t
		} else {
			hi = t
		}
		t = (lo + hi) / 2
	}
	return c.At(t)
}

// Legendre-Gauss abscissae and weights for n=24.
// Reference: https://pomax.github.io/bezierinfo/legendre-gauss.html
var gaussT = [24]float64{
	-0.0640568928626056260850430826247450385909,
	0.0640568928626056260850430826247450385909,
	-0.1911188674736163091586398207570696318404,
	0.1911188674736163091586398207570696318404,
	-0.3150426796961633743867932913198102407864,
	0.3150426796961633743867932913198102407864,
	-0.4337935076260451384870842319133497124524,
	0.4337935076260451384870842319133497124524,
	-0.5454214713888395356583756172183723700107,
	0.5454214713888395356583756172183723700107,
	-0.6480936519369755692524957869107476266696,
	0.6480936519369755692524957869107476266696,
	-0.7401241915785543642438281030999784255232,
	0.7401241915785543642438281030999784255232,
	-0.8200019859739029219539498726697452080761,
	0.8200019859739029219539498726697452080761,
	-0.8864155270044010342131543419821967550873,
	0.8864155270044010342131543419821967550873,
	-0.9382745520027327585236490017087214496548,
	0.9382745520027327585236490017087214496548,
	-0.9747285559713094981983919930081690617411,
	0.9747285559713094981983919930081690617411,
	-0.9951872199970213601799974097007368118745,
	0.9951872199970213601799974097007368118745,
}

var gaussC = [24]float64{
	0.1279381953467521569740561652246953718517,
	0.1279381953467521569740561652246953718517,
	0.1258374563468282961213753825111836887264,
	0.1258374563468282961213753825111836887264,
	0.121670472927803391204463153476262425607,
	0.121670472927803391204463153476262425607,
	0.1155056680537256013533444839067835598622,
	0.1155056680537256013533444839067835598622,
	0.1074442701159656347825773424466062227946,
	0.1074442701159656347825773424466062227946,
	0.0976186521041138882698806644642471544279,
	0.0976186521041138882698806644642471544279,
	0.086190161531953275917185202983742667185,
	0.086190161531953275917185202983742667185,
	0.0733464814110803057340336152531165181193,
	0.0733464814110803057340336152531165181193,
	0.0592985849154367807463677585001085845412,
	0.0592985849154367807463677585001085845412,
	0.0442774388174198061686027482113382288593,
	0.0442774388174198061686027482113382288593,
	0.0285313886289336631813078159518782864491,
	0.0285313886289336631813078159518782864491,
	0.0123412297999871995468056670700372915759,
	0.0123412297999871995468056670700372915759,
}
