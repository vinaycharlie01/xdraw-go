package geom

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// NewPolygon closes the outline if it is open.
func NewPolygon(points ...Point) Polygon {
	if IsClosed(points, Precision) {
		return points
	}
	return append(slices.Clone(points), points[0])
}

// IsClosed reports whether the first and last points coincide.
func IsClosed(points []Point, tolerance float64) bool {
	return points[0].Equal(points[len(points)-1], tolerance)
}

// Includes reports whether p is inside, by the even-odd rule.
func (g Polygon) Includes(p Point) bool {
	inside := false
	for i, j := 0, len(g)-1; i < len(g); j, i = i, i+1 {
		a, b := g[i], g[j]
		if (a[1] > p[1]) != (b[1] > p[1]) &&
			p[0] < float64((b[0]-a[0])*(p[1]-a[1]))/(b[1]-a[1])+a[0] {
			inside = !inside
		}
	}
	return inside
}

// IncludesNonZero reports whether p is inside, by the non-zero winding rule.
func (g Polygon) IncludesNonZero(p Point) bool {
	winding := 0
	for i, a := range g {
		b := g[(i+1)%len(g)]
		side := float64((b[0]-a[0])*(p[1]-a[1])) - float64((p[0]-a[0])*(b[1]-a[1]))
		if a[1] <= p[1] {
			if b[1] > p[1] && side > 0 {
				winding++
			}
		} else if b[1] <= p[1] && side < 0 {
			winding--
		}
	}
	return winding != 0
}

// SignedArea is the shoelace area; positive runs clockwise on screen.
func (g Polygon) SignedArea(tolerance float64) float64 {
	pts := []Point(g)
	if IsClosed(pts, tolerance) {
		pts = pts[:len(pts)-1]
	}
	sum := 0.0
	for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
		sum += float64(pts[j][0]*pts[i][1]) - float64(pts[i][0]*pts[j][1])
	}
	return sum / 2
}

// Area is the enclosed area.
func (g Polygon) Area(tolerance float64) float64 { return math.Abs(g.SignedArea(tolerance)) }

// ConvexHull returns the hull of the points, or a copy of them when they span
// no area.
func ConvexHull(points []Point) []Point {
	if len(points) < 3 {
		return slices.Clone(points)
	}
	sorted := slices.Clone(points)
	slices.SortStableFunc(sorted, func(a, b Point) int {
		d := a[0] - b[0]
		if d == 0 {
			d = a[1] - b[1]
		}
		return sign(d)
	})
	half := func(pts []Point) []Point {
		var chain []Point
		for _, p := range pts {
			for n := len(chain); n >= 2; n = len(chain) {
				o, a := chain[n-2], chain[n-1]
				if float64((a[0]-o[0])*(p[1]-o[1]))-float64((a[1]-o[1])*(p[0]-o[0])) > 0 {
					break
				}
				chain = chain[:n-1]
			}
			chain = append(chain, p)
		}
		return chain[:len(chain)-1] // shared with the other half's first vertex
	}
	hull := half(sorted)
	slices.Reverse(sorted)
	hull = append(hull, half(sorted)...)
	if len(hull) < 3 {
		return slices.Clone(points)
	}
	return hull
}

func sign(d float64) int {
	switch {
	case d < 0:
		return -1
	case d > 0:
		return 1
	}
	return 0
}

// SimplifyConvex drops vertices of an open convex outline until each one left
// turns by at least threshold.
func SimplifyConvex(polygon []Point, threshold Radians) []Point {
	n := len(polygon)
	if n < 3 {
		return slices.Clone(polygon)
	}
	turnAt := func(i int) float64 {
		prev, curr, next := polygon[(i-1+n)%n], polygon[i], polygon[(i+1)%n]
		in := jsnum.Atan2(curr[1]-prev[1], curr[0]-prev[0])
		out := jsnum.Atan2(next[1]-curr[1], next[0]-curr[0])
		a := out - in
		for a > math.Pi {
			a -= 2 * math.Pi
		}
		for a < -math.Pi {
			a += 2 * math.Pi
		}
		return math.Abs(a)
	}
	// Starting at the sharpest vertex makes a real corner end a run rather
	// than be split across the seam.
	start := 0
	for i := 1; i < n; i++ {
		if turnAt(i) > turnAt(start) {
			start = i
		}
	}
	var out []Point
	turned := 0.0
	for k := range n {
		i := (start + k) % n
		if turned += turnAt(i); turned >= threshold {
			out = append(out, polygon[i])
			turned = 0
		}
	}
	if len(out) < 3 {
		return slices.Clone(polygon)
	}
	return out
}
