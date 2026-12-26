package rough

import (
	"cmp"
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/jsnum"
)

// pi keeps the compiler from evaluating expressions of math.Pi with more
// precision than float64, as it does for constants.
var pi float64 = math.Pi

// degree is one degree in radians.
var degree = pi / 180

type hachureLine [2]Point

func (l hachureLine) length() float64 { return math.Sqrt(geom.DistanceSq(l[0], l[1])) }

// leftToRight returns the ends in order, and the line's slope angle.
func (l hachureLine) leftToRight() (Point, float64) {
	p, q := l[0], l[1]
	if p[0] > q[0] {
		p, q = q, p
	}
	return p, jsnum.Atan((q[1] - p[1]) / (q[0] - p[0]))
}

// patternFill fills the polygons with strokes. It rotates their points in
// place and back, which leaves float drift in them: the second pass of a cross
// hatch starts from the drifted points.
func patternFill(polygons [][]Point, o *Options) OpSet {
	c := *o
	var ops []Op
	switch o.FillStyle {
	case FillZigzag:
		ops = zigzagFill(polygons, &c, o)
	case FillCrossHatch:
		ops = hachureFill(polygons, o)
		c.rand = o.rand
		c.HachureAngle += 90
		ops = append(ops, hachureFill(polygons, &c)...)
	case FillDots:
		c.HachureAngle = 0
		ops = dotFill(polygons, &c)
	case FillDashed:
		ops = dashedFill(polygons, o)
	case FillZigzagLine:
		ops = zigzagLineFill(polygons, &c)
	default:
		ops = hachureFill(polygons, o)
	}
	return OpSet{FillSketch, ops}
}

func (o *Options) gap() float64 {
	if o.HachureGap < 0 {
		return o.StrokeWidth * 4
	}
	return o.HachureGap
}

func hachureFill(polygons [][]Point, o *Options) []Op {
	return strokeLines(hachureLines(polygons, o), o)
}

func strokeLines(lines []hachureLine, o *Options) []Op {
	ops := make([]Op, 0, len(lines)*4)
	for _, l := range lines {
		if !o.take(lineCost) {
			return ops
		}
		ops = append(ops, doubleLine(l[0][0], l[0][1], l[1][0], l[1][1], o, true)...)
	}
	return ops
}

func zigzagFill(polygons [][]Point, c, o *Options) []Op {
	gap := max(o.gap(), 0.1)
	c.HachureGap = gap
	angle := degree * o.HachureAngle
	dx, dy := gap*0.5*jsnum.Cos(angle), gap*0.5*jsnum.Sin(angle)
	var lines []hachureLine
	for _, l := range hachureLines(polygons, c) {
		if l.length() != 0 {
			lines = append(lines,
				hachureLine{{l[0][0] - dx, l[0][1] + dy}, l[1]},
				hachureLine{{l[0][0] + dx, l[0][1] - dy}, l[1]})
		}
	}
	return strokeLines(lines, o)
}

func dotFill(polygons [][]Point, o *Options) []Op {
	gap := max(o.gap(), 0.1)
	weight := o.FillStrokeWidth()
	r := gap / 4
	var ops []Op
	for _, l := range hachureLines(polygons, o) {
		length := l.length()
		count := math.Ceil(length/gap) - 1
		offset := length - float64(count*gap)
		x := (l[0][0]+l[1][0])/2 - gap/4
		y0 := min(l[0][1], l[1][1])
		for i := 0.0; i < count; i++ {
			if !o.take(1) {
				return ops
			}
			y := y0 + offset + float64(i*gap)
			cx := x - r + float64(o.unseeded()*2*r)
			cy := y - r + float64(o.unseeded()*2*r)
			dot, _ := ellipseWithParams(cx, cy, newEllipseParams(weight, weight, o), o)
			ops = append(ops, dot...)
		}
	}
	return ops
}

func dashedFill(polygons [][]Point, o *Options) []Op {
	dash, gap := o.DashOffset, o.DashGap
	if dash < 0 {
		dash = o.gap()
	}
	if gap < 0 {
		gap = o.gap()
	}
	var ops []Op
	for _, l := range hachureLines(polygons, o) {
		length := l.length()
		count := math.Floor(length / (dash + gap))
		lead := (length + gap - float64(count*(dash+gap))) / 2
		p, alpha := l.leftToRight()
		sin, cos := jsnum.Sin(alpha), jsnum.Cos(alpha)
		at := func(along float64) Point {
			return Point{p[0] + float64(along*cos) + float64(lead*cos), p[1] + float64(along*sin) + float64(lead*sin)}
		}
		for i := 0.0; i < count; i++ {
			if !o.take(lineCost) {
				return ops
			}
			from := float64(i * (dash + gap))
			a, b := at(from), at(from+dash)
			ops = append(ops, doubleLine(a[0], a[1], b[0], b[1], o, true)...)
		}
	}
	return ops
}

func zigzagLineFill(polygons [][]Point, o *Options) []Op {
	gap := o.gap()
	zo := o.ZigzagOffset
	if zo < 0 {
		zo = gap
	}
	o.HachureGap = gap + zo
	dz := math.Sqrt(2 * float64(zo*zo))
	var ops []Op
	for _, l := range hachureLines(polygons, o) {
		count := jsnum.Round(l.length() / (2 * zo))
		p, alpha := l.leftToRight()
		sin, cos := jsnum.Sin(alpha), jsnum.Cos(alpha)
		at := func(along float64) Point {
			return Point{p[0] + float64(along*cos), p[1] + float64(along*sin)}
		}
		for i := 0.0; i < count; i++ {
			if !o.take(2 * lineCost) {
				return ops
			}
			a, b := at(i*2*zo), at((i+1)*2*zo)
			m := Point{
				a[0] + float64(dz*jsnum.Cos(alpha+math.Pi/4)),
				a[1] + float64(dz*jsnum.Sin(alpha+math.Pi/4)),
			}
			ops = append(ops, doubleLine(a[0], a[1], m[0], m[1], o, true)...)
			ops = append(ops, doubleLine(m[0], m[1], b[0], b[1], o, true)...)
		}
	}
	return ops
}

// hachureLines returns parallel lines across the polygons.
func hachureLines(polygons [][]Point, o *Options) []hachureLine {
	gap := max(o.gap(), 0.1)
	step := 1.0
	if o.Roughness >= 1 {
		r := 0.0
		if o.rand != nil {
			r = o.rand.Next()
		}
		if r == 0 {
			r = o.unseeded()
		}
		if r > 0.7 {
			step = gap
		}
	}
	angle := o.HachureAngle + 90
	if angle == 0 {
		return scanLines(polygons, gap, step, o)
	}
	for _, p := range polygons {
		rotate(p, angle)
	}
	lines := scanLines(polygons, gap, step, o)
	for _, p := range polygons {
		rotate(p, -angle)
	}
	for i := range lines {
		rotate(lines[i][:], -angle)
	}
	return lines
}

func rotate(points []Point, degrees float64) {
	angle := degree * degrees
	sin, cos := jsnum.Sin(angle), jsnum.Cos(angle)
	for i, p := range points {
		points[i] = Point{
			float64(p[0]*cos) - float64(p[1]*sin) + 0,
			float64(p[0]*sin) + float64(p[1]*cos) + 0,
		}
	}
}

type edge struct{ ymin, ymax, x, islope float64 }

// scanLines fills the polygons with horizontal lines, by the even-odd rule.
func scanLines(polygons [][]Point, gap, step float64, o *Options) []hachureLine {
	var edges []edge
	for _, p := range polygons {
		n := len(p)
		if n == 0 {
			continue
		}
		closed := p[0] == p[n-1]
		if closed && n <= 2 {
			continue
		}
		for i := range n {
			a, b := p[i], p[(i+1)%n]
			if i == n-1 && closed || a[1] == b[1] {
				continue
			}
			e := edge{ymin: min(a[1], b[1]), ymax: max(a[1], b[1]), x: b[0], islope: (b[0] - a[0]) / (b[1] - a[1])}
			if e.ymin == a[1] {
				e.x = a[0]
			}
			edges = append(edges, e)
		}
	}
	if len(edges) == 0 {
		return nil
	}
	slices.SortStableFunc(edges, func(a, b edge) int {
		return cmp.Or(cmp.Compare(a.ymin, b.ymin), cmp.Compare(a.x, b.x), cmp.Compare(a.ymax, b.ymax))
	})

	var lines []hachureLine
	var active []edge
	y := edges[0].ymin
	for iteration := 0; len(active) > 0 || len(edges) > 0; iteration++ {
		if !o.take(float64(1 + len(active))) {
			return nil
		}
		n := 0
		for n < len(edges) && !(edges[n].ymin > y) {
			n++
		}
		active = append(active, edges[:n]...)
		edges = edges[n:]
		active = slices.DeleteFunc(active, func(e edge) bool { return e.ymax <= y })
		slices.SortStableFunc(active, func(a, b edge) int { return cmp.Compare(a.x, b.x) })

		if step != 1 || math.Mod(float64(iteration), gap) == 0 {
			for i := 0; i+1 < len(active); i += 2 {
				lines = append(lines, hachureLine{{jsnum.Round(active[i].x), y}, {jsnum.Round(active[i+1].x), y}})
			}
		}
		if y+step == y {
			return lines // beyond float64 precision: the scan cannot advance
		}
		y += step
		for i := range active {
			active[i].x += float64(step * active[i].islope)
		}
	}
	return lines
}
