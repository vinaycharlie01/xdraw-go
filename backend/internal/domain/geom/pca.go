package geom

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// PrincipalAxes describes the directions a point set spreads in.
type PrincipalAxes struct {
	Centroid                     Point
	Major, Minor                 Vector
	MajorVariance, MinorVariance float64
}

// Centroid is the mean of the points.
func Centroid(points []Point) Point {
	var c Point
	for _, p := range points {
		c[0] += p[0]
		c[1] += p[1]
	}
	n := float64(len(points))
	return Point{c[0] / n, c[1] / n}
}

// NewPrincipalAxes analyses at least two points.
func NewPrincipalAxes(points []Point) PrincipalAxes {
	c := Centroid(points)
	var m20, m02, m11 float64
	for _, p := range points {
		dx, dy := p[0]-c[0], p[1]-c[1]
		m20 += float64(dx * dx)
		m02 += float64(dy * dy)
		m11 += float64(dx * dy)
	}
	n := float64(len(points))
	m20, m02, m11 = m20/n, m02/n, m11/n

	// Eigenvalues of [[m20, m11], [m11, m02]].
	trace, diff := m20+m02, jsnum.Hypot(m20-m02, 2*m11)
	a := PrincipalAxes{Centroid: c, MajorVariance: (trace + diff) / 2, MinorVariance: (trace - diff) / 2}
	switch {
	case math.Abs(m11) > jsnum.Epsilon:
		a.Major = Vector{a.MajorVariance - m02, m11}.Normalize()
	case m20 >= m02:
		a.Major = Vector{1, 0}
	default:
		a.Major = Vector{0, 1}
	}
	a.Minor = a.Major.Normal()
	return a
}

// Coords expresses the points along the axes.
func (a PrincipalAxes) Coords(points []Point, scale float64) []Point {
	out := make([]Point, len(points))
	for i, p := range points {
		d := VectorFrom(p, a.Centroid)
		out[i] = Point{d.Dot(a.Major) * scale, d.Dot(a.Minor) * scale}
	}
	return out
}

// Orient flips the major axis so that the point set leans towards its
// positive end.
func (a PrincipalAxes) Orient(points []Point) PrincipalAxes {
	coords := a.Coords(points, 1)
	u := make([]float64, len(coords))
	for i, c := range coords {
		u[i] = c[0]
	}
	if Skewness(u) <= 0 {
		return a
	}
	a.Major = a.Major.Scale(-1)
	a.Minor = a.Major.Normal()
	return a
}

// Elongation is the ratio of the variances: 1 for round, 0 for a line.
func (a PrincipalAxes) Elongation() float64 {
	if a.MajorVariance > 0 {
		return a.MinorVariance / a.MajorVariance
	}
	return 1
}

// StandardizedMoment is the moment of the given order in standard deviations.
func StandardizedMoment(values []float64, order int) float64 {
	n, mean := float64(len(values)), 0.0
	for _, v := range values {
		mean += v
	}
	mean /= n
	var variance, moment float64
	for _, v := range values {
		d := v - mean
		variance += float64(d * d)
		moment += jsnum.Pow(d, float64(order))
	}
	variance /= n
	moment /= n
	sigma := math.Sqrt(variance)
	if sigma > jsnum.Epsilon {
		return moment / jsnum.Pow(sigma, float64(order))
	}
	return 0
}

// Skewness is the third standardized moment.
func Skewness(values []float64) float64 { return StandardizedMoment(values, 3) }

// Kurtosis is the fourth standardized moment.
func Kurtosis(values []float64) float64 { return StandardizedMoment(values, 4) }
