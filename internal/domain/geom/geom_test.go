package geom_test

import (
	"math"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw-go/internal/paritytest"
)

type ellipse struct {
	Center                geom.Point
	HalfWidth, HalfHeight float64
}

type axes struct {
	Centroid      geom.Point  `json:"centroid"`
	Major         geom.Vector `json:"major"`
	Minor         geom.Vector `json:"minor"`
	MajorVariance float64     `json:"majorVariance"`
	MinorVariance float64     `json:"minorVariance"`
}

func orNull(p geom.Point, ok bool) any {
	if !ok {
		return nil
	}
	return p
}

func list(p geom.Point, ok bool) []geom.Point {
	if !ok {
		return nil
	}
	return []geom.Point{p}
}

// cubed names the functions that cube a number. Chromium's x**3 is off by a
// unit in the last place for one input in a thousand, where the port returns
// the nearest float64; what is computed from it can then differ a little.
var cubed = map[string]int{
	"bezierEquation": 4, "curveIntersectLineSegment": 4, "curveClosestPoint": 4,
	"curvePointAtLength": 4, "ellipseDistanceFromPoint": 4, "kurtosis": 4,
	"curveOffsetPoints": 4, "orientPrincipalAxes": 4,
}

func TestParity(t *testing.T) {
	paritytest.Run(t, cubed, func(t testing.TB, c paritytest.Case) any {
		num := func(i int) float64 { return paritytest.Arg[float64](t, c, i) }
		pt := func(i int) geom.Point { return paritytest.Arg[geom.Point](t, c, i) }
		pts := func(i int) []geom.Point { return paritytest.Arg[[]geom.Point](t, c, i) }
		seg := func(i int) geom.Segment { return paritytest.Arg[geom.Segment](t, c, i) }
		curve := func(i int) geom.Curve { return paritytest.Arg[geom.Curve](t, c, i) }
		ell := func(i int) geom.Ellipse { return geom.Ellipse(paritytest.Arg[ellipse](t, c, i)) }

		switch c.Fn {
		case "normalizeRadians":
			return geom.NormalizeRadians(num(0))
		case "cartesian2Polar":
			r, a := geom.CartesianToPolar(pt(0))
			return []float64{r, a}
		case "isRightAngleRads":
			return geom.IsRightAngle(num(0))
		case "radiansBetweenAngles":
			return geom.RadiansBetween(num(0), num(1), num(2))
		case "radiansDifference":
			return geom.RadiansDifference(num(0), num(1))
		case "round":
			return geom.RoundTo(num(0), int(num(1)), jsnum.Round)
		case "roundToStep":
			return geom.RoundToStep(num(0), num(1), jsnum.Round)
		case "pointRotateRads":
			return pt(0).Rotate(pt(1), num(2))
		case "pointDistance":
			return geom.Distance(pt(0), pt(1))
		case "pointScaleFromOrigin":
			return pt(0).ScaleFrom(pt(1), num(2))
		case "isPointWithinBounds":
			return geom.IsWithinBounds(pt(0), pt(1), pt(2))
		case "triangleIncludesPoint":
			return paritytest.Arg[geom.Triangle](t, c, 0).Includes(pt(1))
		case "linesIntersectAt":
			return orNull(geom.Line(seg(0)).Intersect(geom.Line(seg(1))))
		case "segmentsIntersectAt":
			return orNull(seg(0).Crosses(seg(1)))
		case "lineSegmentIntersectionPoints", "segmentTouches":
			return orNull(seg(0).Intersect(seg(1), geom.Precision))
		case "lineSegmentsDistance":
			return geom.SegmentDistance(seg(0), seg(1))
		case "distanceToLineSegment":
			return seg(1).Distance(pt(0))
		case "rectangleIntersectLineSegment":
			return geom.Rectangle(seg(0)).IntersectSegment(seg(1))
		case "rectangleIntersectRectangle":
			return geom.Rectangle(seg(0)).Overlaps(geom.Rectangle(seg(1)))
		case "polygonIncludesPoint":
			return geom.Polygon(pts(1)).Includes(pt(0))
		case "polygonIncludesPointNonZero":
			return geom.Polygon(pts(1)).IncludesNonZero(pt(0))
		case "polygonSignedArea":
			return geom.Polygon(pts(0)).SignedArea(geom.Precision)
		case "convexHull":
			return geom.ConvexHull(pts(0))
		case "simplifyConvexPolygon":
			return geom.SimplifyConvex(pts(0), num(1))
		case "ellipseIncludesPoint":
			return ell(1).Includes(pt(0))
		case "ellipseDistanceFromPoint":
			return ell(1).Distance(pt(0))
		case "ellipseSegmentInterceptPoints":
			return ell(0).IntersectSegment(seg(1))
		case "ellipseLineIntersectionPoints":
			return ell(0).IntersectLine(geom.Line(seg(1)))
		case "bezierEquation":
			return curve(0).At(num(1))
		case "curveIntersectLineSegment":
			return list(curve(0).IntersectSegment(seg(1)))
		case "curveClosestPoint":
			return curve(0).ClosestPoint(pt(1), geom.ClosestTolerance)
		case "curveTangent":
			return curve(0).Tangent(num(1))
		case "curveCatmullRomQuadraticApproxPoints":
			return geom.CatmullRomQuadratic(pts(0), 0.5)
		case "curveCatmullRomCubicApproxPoints":
			return geom.CatmullRomCubic(pts(0), 0.5)
		case "curveLength":
			return curve(0).Length()
		case "curveLengthAtParameter":
			return curve(0).LengthTo(num(1))
		case "curvePointAtLength":
			return curve(0).AtLength(num(1), curve(0).Length())
		case "curveToBezier":
			p, err := geom.CurveToBezier(pts(0), 0)
			if err != nil {
				t.Fatal(err)
			}
			return p
		case "principalAxes":
			return axes(geom.NewPrincipalAxes(pts(0)))
		case "elongation":
			return geom.NewPrincipalAxes(pts(0)).Elongation()
		case "orientPrincipalAxes":
			return axes(geom.NewPrincipalAxes(pts(0)).Orient(pts(0)))
		case "kurtosis":
			return geom.Kurtosis(paritytest.Arg[[]float64](t, c, 0))
		case "curveOffsetPoints":
			return curve(0).Offset(num(1), int(num(2)))
		case "offsetPointsForQuadraticBezier":
			return geom.OffsetQuadratic(pt(0), pt(1), pt(2), num(3), int(num(4)))
		case "pointsOnBezierCurves":
			return geom.PointsOnBezier(pts(0), num(1), num(2))
		case "simplify":
			return geom.Simplify(pts(0), num(1))
		}
		t.Fatalf("unknown function %s", c.Fn)
		return nil
	})
}

func TestRanges(t *testing.T) {
	r := geom.Range{1, 3}
	if !r.Overlaps(geom.Range{3, 5}) || r.Overlaps(geom.Range{4, 5}) || !(geom.Range{2, 4}).Overlaps(r) {
		t.Error("Overlaps is wrong")
	}
	if got, ok := r.Intersection(geom.Range{2, 4}); !ok || got != (geom.Range{2, 3}) {
		t.Errorf("Intersection = %v, %v", got, ok)
	}
	if _, ok := r.Intersection(geom.Range{4, 5}); ok {
		t.Error("disjoint ranges intersect")
	}
	if !r.Includes(3) || r.Includes(3.1) {
		t.Error("Includes is wrong")
	}
}

func TestFlattenNonFinite(t *testing.T) {
	// The original overflows its stack here.
	points := []geom.Point{{0, 0}, {math.Inf(1), 0}, {1, math.NaN()}, {2, 2}}
	if got := geom.PointsOnBezier(points, 0.1, 0); len(got) != 2 {
		t.Errorf("got %v", got)
	}
}

// TestSimplifyEnds has a zigzag that fades out: each step finds the first point
// of what is left, and looks at all of them for that.
func TestSimplifyEnds(t *testing.T) {
	const n = 100_000
	points := make([]geom.Point, n)
	for i := range points {
		points[i] = geom.Point{float64(i), float64((n - i) * (1 - i%2*2))}
	}
	got := geom.Simplify(points, 0.5)
	if len(got) < n-10 || len(got) > n || got[0] != points[0] || got[len(got)-1] != points[n-1] {
		t.Errorf("%d points of %d", len(got), n)
	}
	for i := range got[1:] {
		if got[i] == got[i+1] {
			t.Fatalf("point %d is there twice", i)
		}
	}
}

func TestBezierLimit(t *testing.T) {
	const limit = 1000
	for _, size := range []float64{1e9, 1e100, 1e150} {
		_, count := geom.PointsOnBezierUpTo(limit, []geom.Point{{0, 0}, {size, 0}, {size, size}, {0, size}}, 1, 0)
		if count < 2 || count > 2*limit {
			t.Errorf("%g wide it has %d points", size, count)
		}
	}
}
