// Package laser turns a pointer trail into the outline of a tapering stroke.
// It ports packages/laser-pointer.
package laser

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// Point is a position and a radius, which carries the pointer's pressure.
type Point [3]float64

func (a Point) add(b Point) Point { return Point{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a Point) sub(b Point) Point { return Point{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a Point) mul(s float64) Point {
	return Point{float64(a[0] * s), float64(a[1] * s), float64(a[2] * s)}
}
func (a Point) mag() float64 { return math.Sqrt(float64(a[0]*a[0]) + float64(a[1]*a[1])) }
func (a Point) norm() Point  { m := a.mag(); return Point{a[0] / m, a[1] / m, a[2]} }

func (a Point) rot(rad float64) Point {
	sin, cos := jsnum.Sin(rad), jsnum.Cos(rad)
	return Point{float64(cos*a[0]) - float64(sin*a[1]), float64(sin*a[0]) + float64(cos*a[1]), a[2]}
}

func dist(a, b Point) float64 { return b.sub(a).mag() }

// angle is the turn from a to b as seen from p.
func angle(p, a, b Point) float64 {
	return jsnum.Atan2(b[1]-p[1], b[0]-p[0]) - jsnum.Atan2(a[1]-p[1], a[0]-p[0])
}

func normAngle(a float64) float64 { return jsnum.Atan2(jsnum.Sin(a), jsnum.Cos(a)) }

// runLength counts the last stretch twice, as the original does; the stroke
// width depends on when the tail settles, so the quirk is kept.
func runLength(ps []Point) float64 {
	if len(ps) < 2 {
		return 0
	}
	sum := 0.0
	for i := 1; i < len(ps); i++ {
		sum += dist(ps[i-1], ps[i])
	}
	return sum + dist(ps[len(ps)-2], ps[len(ps)-1])
}

func segmentDistance(p, a, b Point) float64 {
	m := dist(a, b)
	if m == 0 {
		return dist(p, a)
	}
	u := (float64((p[0]-a[0])*(b[0]-a[0])) + float64((p[1]-a[1])*(b[1]-a[1]))) / float64(m*m)
	u = max(0, min(1, u))
	return dist(Point{a[0] + float64(u*(b[0]-a[0])), a[1] + float64(u*(b[1]-a[1])), p[2]}, p)
}

func simplify(points []Point, epsilon float64) []Point {
	if epsilon == 0 || len(points) <= 2 {
		return points
	}
	first, last := points[0], points[len(points)-1]
	farthest, split := 0.0, -1
	for i, p := range points {
		if d := segmentDistance(p, first, last); d > farthest {
			farthest, split = d, i
		}
	}
	if farthest < epsilon || split < 0 {
		return []Point{first, last}
	}
	// The original hands the second half its first point twice.
	second := slices.Concat([]Point{points[split]}, points[split:])
	before := simplify(points[:split+1], epsilon)
	return slices.Concat(before[:len(before)-1], points[split:split+1], simplify(second, epsilon)[1:])
}

// Phase says when a stroke is simplified.
type Phase int

const (
	// SimplifyOutput simplifies the finished outline.
	SimplifyOutput Phase = iota
	// SimplifyInput simplifies the trail before it is outlined.
	SimplifyInput
)

// SizeDetails is what a stroke's width at a point can depend on.
type SizeDetails struct {
	Pressure      float64
	RunningLength float64
	Index         int
	TotalLength   int
}

// Options shape a stroke.
type Options struct {
	Size       float64
	Streamline float64
	Simplify   float64
	Phase      Phase
	KeepHead   bool
	// SizeMapping scales Size at each point.
	SizeMapping func(SizeDetails) float64
}

// DefaultOptions are the original's defaults.
func DefaultOptions() Options {
	return Options{Size: 2, Streamline: 0.45, Simplify: 0.1, SizeMapping: func(SizeDetails) float64 { return 1 }}
}

const maxTailLength = 50

// cornerAngle is 75° in radians, rounded at each step as float64 rather than
// as a constant.
var cornerAngle = func() float64 {
	ratio, pi := 75.0/180, math.Pi
	return ratio * pi
}()

// Pointer collects a trail. Create one with New.
type Pointer struct {
	Options  Options
	original []Point
	stable   []Point
	tail     []Point
}

// New returns an empty trail.
func New(o Options) *Pointer { return &Pointer{Options: o} }

// Original returns the points as they were added.
func (l *Pointer) Original() []Point { return l.original }

// Add appends a point, smoothing it towards the trail so far.
func (l *Pointer) Add(p Point) {
	if n := len(l.original); n > 0 && l.original[n-1][0] == p[0] && l.original[n-1][1] == p[1] {
		return
	}
	l.original = append(l.original, p)
	if len(l.original) == 1 {
		l.stable = append(l.stable, p)
		return
	}
	if l.Options.Streamline > 0 {
		from := l.stable[len(l.stable)-1]
		if n := len(l.tail); n > 0 {
			from = l.tail[n-1]
		}
		p = from.add(p.sub(from).mul(1 - l.Options.Streamline))
	}
	l.tail = append(l.tail, p)
	if runLength(l.tail) > maxTailLength {
		l.Close()
	}
}

// Close settles the points still being smoothed.
func (l *Pointer) Close() {
	l.stable = append(l.stable, l.tail...)
	l.tail = nil
}

// Centerline is the smoothed trail.
func (l *Pointer) Centerline() []Point {
	points := slices.Concat(l.stable, l.tail)
	if l.Options.Phase == SimplifyInput {
		return simplify(points, max(0, l.Options.Simplify))
	}
	return points
}

func (l *Pointer) size(pressure float64, index, total int, running float64) float64 {
	return l.Options.Size * l.Options.SizeMapping(SizeDetails{pressure, running, index, total})
}

var unit = Point{1, 0, 0}

const arcStep = math.Pi / 16

func dot(c Point, size float64) []Point {
	var ps []Point
	for t := 0.0; t <= math.Pi*2; t += arcStep {
		ps = append(ps, c.add(unit.rot(t).mul(size)))
	}
	return append(ps, c.add(unit.mul(size)))
}

// Outline is the closed outline of the stroke, or nothing if it is too thin
// to see.
func (l *Pointer) Outline() []Point {
	points := l.Centerline()
	switch n := len(points); n {
	case 0:
		return nil
	case 1:
		size := l.size(points[0][2], 0, n, 0)
		if size < 0.5 {
			return nil
		}
		return dot(points[0], size)
	case 2:
		return l.capsule(points[0], points[1])
	default:
		return l.outline(points)
	}
}

func (l *Pointer) capsule(c, n Point) []Point {
	cSize, nSize := l.size(c[2], 0, 2, 0), l.size(n[2], 0, 2, 0)
	if cSize < 0.5 || nSize < 0.5 {
		return nil
	}
	var ps []Point
	start := angle(c, Point{c[0], c[1] - 100, c[2]}, n)
	for t := start; t <= math.Pi+start; t += arcStep {
		ps = append(ps, c.add(unit.rot(t).mul(cSize)))
	}
	for t := math.Pi + start; t <= math.Pi*2+start; t += arcStep {
		ps = append(ps, n.add(unit.rot(t).mul(nSize)))
	}
	return append(ps, ps[0])
}

func (l *Pointer) outline(points []Point) []Point {
	n := len(points)
	var forward, backward []Point
	speed, prevSpeed, running := 0.0, 0.0, 0.0
	visible := 0

	for i := 1; i < n-1; i++ {
		p, c, next := points[i-1], points[i], points[i+1]
		d := dist(p, c)
		running += d
		speed = prevSpeed + float64((d-prevSpeed)*0.2)
		size := l.size(c[2], i, n, running)
		if size == 0 {
			visible = i + 1
			continue
		}

		dirP, dirN := p.sub(c).norm(), next.sub(c).norm()
		leftP, rightP := dirP.rot(math.Pi/2), dirP.rot(-math.Pi/2)
		leftN, rightN := dirN.rot(math.Pi/2), dirN.rot(-math.Pi/2)
		side := func(sum, fallback Point) Point {
			if sum.mag() != 0 {
				fallback = sum.norm()
			}
			return c.add(fallback.mul(size))
		}
		ahead := side(leftP.add(rightN), dirP)
		behind := side(rightP.add(leftN), dirN)

		turn := normAngle(angle(c, p, next))
		variance := 1.0
		if speed > 35 {
			variance = 0.5
		}
		if math.Abs(turn) >= cornerAngle*variance {
			forward = append(forward, ahead)
			backward = append(backward, behind)
			prevSpeed = speed
			continue
		}

		// A sharp corner: round its outer side.
		sweep := math.Abs(normAngle(math.Pi - turn))
		if sweep == 0 {
			continue
		}
		if turn < 0 {
			arm := leftP.mul(size)
			backward = append(backward, c.add(rightP.mul(size)), behind)
			for t := 0.0; t <= sweep; t += sweep / 4 {
				forward = append(forward, c.add(arm.rot(t)))
			}
			for t := sweep; t >= 0; t -= sweep / 4 {
				backward = append(backward, c.add(arm.rot(t)))
			}
			backward = append(backward, behind, c.add(leftN.mul(size)))
		} else {
			arm := leftP.mul(-size)
			forward = append(forward, c.add(leftP.mul(size)), ahead)
			for t := 0.0; t <= sweep; t += sweep / 4 {
				backward = append(backward, c.add(arm.rot(-t)))
			}
			for t := sweep; t >= 0; t -= sweep / 4 {
				forward = append(forward, c.add(arm.rot(-t)))
			}
			forward = append(forward, ahead, c.add(rightN.mul(size)))
		}
		prevSpeed = speed
	}

	if visible >= n-2 {
		if l.Options.KeepHead {
			return dot(points[n-1], l.Options.Size)
		}
		return nil
	}

	first, second := points[visible], points[visible+1]
	before, last := points[n-2], points[n-1]
	startDir := second.sub(first).norm().rot(-math.Pi / 2)
	endDir := before.sub(last).norm().rot(math.Pi / 2)

	startSize := l.size(first[2], 0, n, 0)
	endSize := l.Options.Size
	if !l.Options.KeepHead {
		endSize = l.size(before[2], n-2, n, running)
	}

	var startCap, endCap []Point
	if startSize > 0.1 {
		for t := 0.0; t <= math.Pi; t += arcStep {
			startCap = append(startCap, first.add(startDir.mul(startSize).rot(-t)))
		}
		startCap = append(startCap, first.add(startDir.mul(-startSize)))
		slices.Reverse(startCap)
	} else {
		startCap = []Point{first}
	}
	for t := 0.0; t <= math.Pi*3; t += arcStep {
		endCap = append(endCap, last.add(endDir.mul(-endSize).rot(-t)))
	}
	slices.Reverse(endCap)
	slices.Reverse(backward)

	out := slices.Concat(startCap, forward, endCap, backward, startCap[:1])
	if l.Options.Phase == SimplifyOutput {
		return simplify(out, max(0, l.Options.Simplify))
	}
	return out
}
