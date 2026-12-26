// Package geom is Xdraw's plane geometry: points, vectors, segments,
// polygons, ellipses and cubic Bézier curves. It ports packages/math.
package geom

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// Precision is the default tolerance for comparing coordinates.
const Precision = 10e-5

type (
	// Point is a position, in whichever coordinate space the caller works in.
	Point [2]float64
	// Vector is a displacement.
	Vector [2]float64
	// Radians is an angle; 2π is a full turn.
	Radians = float64
	// Degrees is an angle; 360 is a full turn.
	Degrees = float64
	// Range is an inclusive number range.
	Range [2]float64
	// Line is the infinite line through two points.
	Line [2]Point
	// Segment is the straight line between two points, ends included.
	Segment [2]Point
	// Triangle is three corners.
	Triangle [3]Point
	// Rectangle is a top left and a bottom right corner.
	Rectangle [2]Point
	// Polygon is a closed outline: its last point repeats the first.
	Polygon []Point
	// Curve is a cubic Bézier: start, two control points, end.
	Curve [4]Point
	// Ellipse is an axis-aligned ellipse.
	Ellipse struct {
		Center                Point
		HalfWidth, HalfHeight float64
	}
)

// Clamp limits value to [lo, hi].
func Clamp(value, lo, hi float64) float64 { return min(max(value, lo), hi) }

// RoundTo rounds value to a number of decimals with round, which is one of
// jsnum.Round, math.Floor and math.Ceil.
func RoundTo(value float64, decimals int, round func(float64) float64) float64 {
	m := jsnum.Pow(10, float64(decimals))
	return round((value+jsnum.Epsilon)*m) / m
}

// RoundToStep rounds value to a multiple of step.
func RoundToStep(value, step float64, round func(float64) float64) float64 {
	factor := 1 / step
	return round(value*factor) / factor
}

// Average is the mean of two numbers.
func Average(a, b float64) float64 { return (a + b) / 2 }

// IsFinite reports whether value is neither infinite nor NaN.
func IsFinite(value float64) bool { return !math.IsInf(value, 0) && !math.IsNaN(value) }

// IsCloseTo reports whether a and b differ by less than precision.
func IsCloseTo(a, b, precision float64) bool { return math.Abs(a-b) < precision }

// NormalizeRadians maps an angle to [0, 2π).
func NormalizeRadians(angle Radians) Radians {
	if angle < 0 {
		return math.Mod(angle, 2*math.Pi) + 2*math.Pi
	}
	return math.Mod(angle, 2*math.Pi)
}

// CartesianToPolar returns the distance of p from the origin and its angle.
func CartesianToPolar(p Point) (radius float64, angle Radians) {
	return jsnum.Hypot(p[0], p[1]), NormalizeRadians(jsnum.Atan2(p[1], p[0]))
}

// DegreesToRadians converts an angle.
func DegreesToRadians(d Degrees) Radians { return d * math.Pi / 180 }

// RadiansToDegrees converts an angle.
func RadiansToDegrees(r Radians) Degrees { return r * 180 / math.Pi }

// IsRightAngle reports whether the angle is a multiple of 90°.
func IsRightAngle(r Radians) bool { return math.Abs(jsnum.Sin(2*r)) < Precision }

// RadiansBetween reports whether a lies on the arc from lo to hi.
func RadiansBetween(a, lo, hi Radians) bool {
	a, lo, hi = NormalizeRadians(a), NormalizeRadians(lo), NormalizeRadians(hi)
	if lo < hi {
		return a >= lo && a <= hi
	}
	return a >= lo || a <= hi // the arc wraps around 0
}

// RadiansDifference is the smaller angle between two directions.
func RadiansDifference(a, b Radians) Radians {
	diff := NormalizeRadians(a) - NormalizeRadians(b)
	if diff < -math.Pi {
		diff += 2 * math.Pi
	} else if diff > math.Pi {
		diff -= 2 * math.Pi
	}
	return math.Abs(diff)
}

// Overlaps reports whether two ranges share a value.
func (r Range) Overlaps(o Range) bool {
	if r[0] <= o[0] {
		return r[1] >= o[0]
	}
	if r[0] >= o[0] {
		return o[1] >= r[0]
	}
	return false
}

// Intersection returns the values two ranges share.
func (r Range) Intersection(o Range) (Range, bool) {
	start, end := max(r[0], o[0]), min(r[1], o[1])
	return Range{start, end}, start <= end
}

// Includes reports whether value lies in the range.
func (r Range) Includes(value float64) bool { return value >= r[0] && value <= r[1] }

// VectorFrom returns the vector from origin to p.
func VectorFrom(p, origin Point) Vector { return Vector{p[0] - origin[0], p[1] - origin[1]} }

// Cross is the z component of the cross product.
func (v Vector) Cross(w Vector) float64 { return float64(v[0]*w[1]) - float64(w[0]*v[1]) }

// Dot is the dot product.
func (v Vector) Dot(w Vector) float64 { return float64(v[0]*w[0]) + float64(v[1]*w[1]) }

// Add returns v+w.
func (v Vector) Add(w Vector) Vector { return Vector{v[0] + w[0], v[1] + w[1]} }

// Sub returns v-w.
func (v Vector) Sub(w Vector) Vector { return Vector{v[0] - w[0], v[1] - w[1]} }

// Scale returns v times s.
func (v Vector) Scale(s float64) Vector { return Vector{v[0] * s, v[1] * s} }

// LengthSq is the squared length.
func (v Vector) LengthSq() float64 { return v.Dot(v) }

// Length is the length.
func (v Vector) Length() float64 { return math.Sqrt(v.LengthSq()) }

// Normalize returns the unit vector along v, or zero for the zero vector.
func (v Vector) Normalize() Vector {
	m := v.Length()
	if m == 0 {
		return Vector{}
	}
	return Vector{v[0] / m, v[1] / m}
}

// Normal is the right-hand normal.
func (v Vector) Normal() Vector { return Vector{v[1], -v[0]} }

// Equal reports whether the points are within tolerance on both axes.
func (p Point) Equal(q Point, tolerance float64) bool {
	return math.Abs(p[0]-q[0]) < tolerance && math.Abs(p[1]-q[1]) < tolerance
}

// Rotate turns p around center.
func (p Point) Rotate(center Point, angle Radians) Point {
	if angle == 0 || math.IsNaN(angle) {
		return p
	}
	sin, cos := jsnum.Sin(angle), jsnum.Cos(angle)
	dx, dy := p[0]-center[0], p[1]-center[1]
	return Point{
		float64(dx*cos) - float64(dy*sin) + center[0],
		float64(dx*sin) + float64(dy*cos) + center[1],
	}
}

// Translate moves p by v.
func (p Point) Translate(v Vector) Point { return Point{p[0] + v[0], p[1] + v[1]} }

// Center is the midpoint of two points.
func Center(a, b Point) Point { return Point{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }

// Distance is the distance between two points.
func Distance(a, b Point) float64 { return jsnum.Hypot(b[0]-a[0], b[1]-a[1]) }

// DistanceSq is the squared distance between two points.
func DistanceSq(a, b Point) float64 { return VectorFrom(b, a).LengthSq() }

// ScaleFrom moves p away from mid by a factor.
func (p Point) ScaleFrom(mid Point, factor float64) Point {
	return mid.Translate(VectorFrom(p, mid).Scale(factor))
}

// IsWithinBounds reports whether q lies in the box spanned by p and r.
func IsWithinBounds(p, q, r Point) bool {
	return q[0] <= max(p[0], r[0]) && q[0] >= min(p[0], r[0]) &&
		q[1] <= max(p[1], r[1]) && q[1] >= min(p[1], r[1])
}

// Includes reports whether p lies inside the triangle or on its sides.
func (t Triangle) Includes(p Point) bool {
	sign := func(a, b, c Point) float64 {
		return float64((a[0]-c[0])*(b[1]-c[1])) - float64((b[0]-c[0])*(a[1]-c[1]))
	}
	d1, d2, d3 := sign(p, t[0], t[1]), sign(p, t[1], t[2]), sign(p, t[2], t[0])
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !neg || !pos
}

// Intersect returns where two lines cross; parallel lines do not.
func (l Line) Intersect(m Line) (Point, bool) {
	a1, b1 := l[1][1]-l[0][1], l[0][0]-l[1][0]
	a2, b2 := m[1][1]-m[0][1], m[0][0]-m[1][0]
	d := float64(a1*b2) - float64(a2*b1)
	if d == 0 {
		return Point{}, false
	}
	c1 := float64(a1*l[0][0]) + float64(b1*l[0][1])
	c2 := float64(a2*m[0][0]) + float64(b2*m[0][1])
	return Point{
		(float64(c1*b2) - float64(c2*b1)) / d,
		(float64(a1*c2) - float64(a2*c1)) / d,
	}, true
}

// Rotate turns the segment around origin.
func (s Segment) Rotate(angle Radians, origin Point) Segment {
	return Segment{s[0].Rotate(origin, angle), s[1].Rotate(origin, angle)}
}

// Crosses returns where two segments cross, their starts included and their
// ends excluded.
func (s Segment) Crosses(o Segment) (Point, bool) {
	r, q := VectorFrom(s[1], s[0]), VectorFrom(o[1], o[0])
	den := r.Cross(q)
	if den == 0 {
		return Point{}, false
	}
	i := VectorFrom(o[0], s[0])
	u, t := i.Cross(r)/den, i.Cross(q)/den
	if u == 0 || t < 0 || t >= 1 || u < 0 || u >= 1 {
		return Point{}, false
	}
	return s[0].Translate(r.Scale(t)), true
}

// PointAt returns the point a fraction t along the segment.
func (s Segment) PointAt(t float64) Point {
	return Point{
		s[0][0] + float64(t*(s[1][0]-s[0][0])),
		s[0][1] + float64(t*(s[1][1]-s[0][1])),
	}
}

// ClosestParameter returns how far along the segment p's closest point is.
func (s Segment) ClosestParameter(p Point) float64 {
	d := VectorFrom(s[1], s[0])
	t := 0.0
	if lenSq := d.LengthSq(); lenSq != 0 {
		t = VectorFrom(p, s[0]).Dot(d) / lenSq
	}
	return max(0, min(1, t))
}

// Distance is the distance from p to the segment.
func (s Segment) Distance(p Point) float64 {
	return Distance(p, s.PointAt(s.ClosestParameter(p)))
}

// Contains reports whether p lies on the segment, within threshold.
func (s Segment) Contains(p Point, threshold float64) bool {
	d := s.Distance(p)
	return d == 0 || d < threshold
}

// Intersect returns where two segments meet, within threshold of both.
func (s Segment) Intersect(o Segment, threshold float64) (Point, bool) {
	p, ok := Line(s).Intersect(Line(o))
	if !ok || !o.Contains(p, threshold) || !s.Contains(p, threshold) {
		return Point{}, false
	}
	return p, true
}

// SegmentDistance is the shortest distance between two segments.
func SegmentDistance(a, b Segment) float64 {
	if _, ok := a.Intersect(b, Precision); ok {
		return 0
	}
	return min(b.Distance(a[0]), b.Distance(a[1]), a.Distance(b[0]), a.Distance(b[1]))
}

// IntersectSegment returns where the segment meets the rectangle's sides,
// clockwise from the top.
func (r Rectangle) IntersectSegment(l Segment) []Point {
	topRight, bottomLeft := Point{r[1][0], r[0][1]}, Point{r[0][0], r[1][1]}
	var out []Point
	for _, side := range [4]Segment{{r[0], topRight}, {topRight, r[1]}, {r[1], bottomLeft}, {bottomLeft, r[0]}} {
		if p, ok := l.Intersect(side, Precision); ok {
			out = append(out, p)
		}
	}
	return out
}

// Overlaps reports whether two rectangles share area.
func (r Rectangle) Overlaps(o Rectangle) bool {
	return r[0][0] < o[1][0] && r[1][0] > o[0][0] && r[0][1] < o[1][1] && r[1][1] > o[0][1]
}
