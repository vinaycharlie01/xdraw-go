package rough

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/jsnum"
)

// between draws a number from [lo, hi), scaled by the roughness.
func (o *Options) between(lo, hi, gain float64) float64 {
	return o.Roughness * gain * (float64(o.random()*(hi-lo)) + lo)
}

// wobble draws a number from [-x, x), scaled by the roughness.
func (o *Options) wobble(x, gain float64) float64 { return o.between(-x, x, gain) }

func linearPath(points []Point, closed bool, o *Options) []Op {
	points = o.within(points)
	n := len(points)
	if n < 2 {
		return nil
	}
	var ops []Op
	for i := range n - 1 {
		ops = append(ops, doubleLine(points[i][0], points[i][1], points[i+1][0], points[i+1][1], o, false)...)
	}
	if closed && n > 2 {
		ops = append(ops, doubleLine(points[n-1][0], points[n-1][1], points[0][0], points[0][1], o, false)...)
	}
	return ops
}

func doubleLine(x1, y1, x2, y2 float64, o *Options, filling bool) []Op {
	single := o.DisableMultiStroke
	if filling {
		single = o.DisableMultiStrokeFill
	}
	ops := make([]Op, 0, 4)
	ops = appendLine(ops, x1, y1, x2, y2, o, false)
	if !single {
		ops = appendLine(ops, x1, y1, x2, y2, o, true)
	}
	return ops
}

func appendLine(ops []Op, x1, y1, x2, y2 float64, o *Options, overlay bool) []Op {
	dx, dy := x1-x2, y1-y2
	lengthSq := float64(dx*dx) + float64(dy*dy)
	length := math.Sqrt(lengthSq)
	gain := 1.0
	if length > 500 {
		gain = 0.4
	} else if length >= 200 {
		gain = float64(-0.0016668*length) + 1.233334
	}

	offset := o.MaxRandomnessOffset
	if float64(offset*offset*100) > lengthSq {
		offset = length / 10
	}
	diverge := 0.2 + float64(o.random()*0.2)
	dispX := o.wobble(o.Bowing*o.MaxRandomnessOffset*(y2-y1)/200, gain)
	dispY := o.wobble(o.Bowing*o.MaxRandomnessOffset*(x1-x2)/200, gain)
	if overlay {
		offset /= 2
	}
	jitter := func() float64 { return o.wobble(offset, gain) }
	end := func() float64 {
		if o.PreserveVertices {
			return 0
		}
		return jitter()
	}
	mx := x1 + end()
	my := y1 + end()
	ops = append(ops, moveTo(mx, my))
	c := Op{Kind: CurveTo}
	c.Data[0] = dispX + x1 + float64((x2-x1)*diverge) + jitter()
	c.Data[1] = dispY + y1 + float64((y2-y1)*diverge) + jitter()
	c.Data[2] = dispX + x1 + float64(2*(x2-x1)*diverge) + jitter()
	c.Data[3] = dispY + y1 + float64(2*(y2-y1)*diverge) + jitter()
	c.Data[4] = x2 + end()
	c.Data[5] = y2 + end()
	return append(ops, c)
}

func curveThrough(points []Point, o *Options) []Op {
	points = o.within(points)
	ops := curveWithOffset(points, 1*(1+float64(o.Roughness*0.2)), o)
	if !o.DisableMultiStroke {
		second := *o
		second.rand = nil
		if o.Seed != 0 {
			second.Seed++
		}
		ops = append(ops, curveWithOffset(points, 1.5*(1+float64(o.Roughness*0.22)), &second)...)
	}
	return ops
}

func curveWithOffset(points []Point, offset float64, o *Options) []Op {
	ps := make([]Point, 0, len(points)+2)
	add := func(p Point) {
		x := p[0] + o.wobble(offset, 1)
		y := p[1] + o.wobble(offset, 1)
		ps = append(ps, Point{x, y})
	}
	add(points[0])
	add(points[0])
	for _, p := range points[1:] {
		add(p)
	}
	if len(points) > 1 {
		add(points[len(points)-1])
	}
	return curveOps(ps, o)
}

// curveOps draws a curve through all points but the first and the last, which
// only steer its ends.
func curveOps(p []Point, o *Options) []Op {
	switch n := len(p); {
	case n > 3:
		s := 1 - o.CurveTightness
		ops := make([]Op, 0, n-2)
		ops = append(ops, moveTo(p[1][0], p[1][1]))
		for i := 1; i+2 < n; i++ {
			ops = append(ops, Op{CurveTo, [6]float64{
				p[i][0] + (float64(s*p[i+1][0])-float64(s*p[i-1][0]))/6,
				p[i][1] + (float64(s*p[i+1][1])-float64(s*p[i-1][1]))/6,
				p[i+1][0] + (float64(s*p[i][0])-float64(s*p[i+2][0]))/6,
				p[i+1][1] + (float64(s*p[i][1])-float64(s*p[i+2][1]))/6,
				p[i+1][0], p[i+1][1],
			}})
		}
		return ops
	case n == 3:
		return []Op{
			moveTo(p[1][0], p[1][1]),
			{CurveTo, [6]float64{p[1][0], p[1][1], p[2][0], p[2][1], p[2][0], p[2][1]}},
		}
	case n == 2:
		return doubleLine(p[0][0], p[0][1], p[1][0], p[1][1], o, false)
	}
	return nil
}

type ellipseParams struct{ rx, ry, increment float64 }

func newEllipseParams(width, height float64, o *Options) ellipseParams {
	hw, hh := width/2, height/2
	psq := math.Sqrt(math.Pi * 2 * math.Sqrt((float64(hw*hw)+float64(hh*hh))/2))
	steps := math.Ceil(max(o.CurveStepCount, float64(o.CurveStepCount/math.Sqrt(200)*psq)))
	if !o.take(steps * ellipseCost) {
		steps = o.CurveStepCount
	}
	p := ellipseParams{rx: math.Abs(hw), ry: math.Abs(hh), increment: math.Pi * 2 / steps}
	fit := 1 - o.CurveFitting
	p.rx += o.wobble(p.rx*fit, 1)
	p.ry += o.wobble(p.ry*fit, 1)
	return p
}

// ellipseWithParams returns the strokes and the points estimated to lie on
// the first one.
func ellipseWithParams(x, y float64, p ellipseParams, o *Options) ([]Op, []Point) {
	overlap := p.increment * o.between(0.1, o.between(0.4, 1, 1), 1)
	all, core := ellipsePoints(x, y, p, 1, overlap, o)
	ops := curveOps(all, o)
	if !o.DisableMultiStroke && o.Roughness != 0 {
		all, _ = ellipsePoints(x, y, p, 1.5, 0, o)
		ops = append(ops, curveOps(all, o)...)
	}
	return ops, core
}

func ellipsePoints(cx, cy float64, p ellipseParams, offset, overlap float64, o *Options) (all, core []Point) {
	if o.Roughness == 0 {
		inc := p.increment / 4
		at := func(angle float64) Point {
			return Point{cx + float64(p.rx*jsnum.Cos(angle)), cy + float64(p.ry*jsnum.Sin(angle))}
		}
		all = append(all, at(-inc))
		for angle := 0.0; angle <= math.Pi*2; angle += inc {
			core = append(core, at(angle))
		}
		return append(append(all, core...), at(0), at(inc)), core
	}
	at := func(scale, angle float64) Point {
		x := o.wobble(offset, 1) + cx + float64(scale*p.rx*jsnum.Cos(angle))
		y := o.wobble(offset, 1) + cy + float64(scale*p.ry*jsnum.Sin(angle))
		return Point{x, y}
	}
	start := o.wobble(0.5, 1) - math.Pi/2
	all = append(all, at(0.9, start-p.increment))
	end := math.Pi*2 + start - 0.01
	for angle := start; angle < end; angle += p.increment {
		core = append(core, at(1, angle))
	}
	all = append(all, core...)
	all = append(all, at(1, start+math.Pi*2+float64(overlap*0.5)))
	all = append(all, at(0.98, start+overlap))
	return append(all, at(0.9, start+float64(overlap*0.5))), core
}

func svgPath(segments []segment, o *Options) []Op {
	var ops []Op
	var first, current Point
	for _, s := range segments {
		d := s.data
		switch s.key {
		case 'M':
			current = Point{d[0], d[1]}
			first = current
		case 'L':
			ops = append(ops, doubleLine(current[0], current[1], d[0], d[1], o, false)...)
			current = Point{d[0], d[1]}
		case 'C':
			ops = appendBezier(ops, d, current, o)
			current = Point{d[4], d[5]}
		case 'Z':
			ops = append(ops, doubleLine(current[0], current[1], first[0], first[1], o, false)...)
			current = first
		}
	}
	return ops
}

func appendBezier(ops []Op, d []float64, current Point, o *Options) []Op {
	base := o.MaxRandomnessOffset
	if base == 0 {
		base = 1
	}
	jitter := func(x float64) float64 {
		if o.PreserveVertices {
			return 0
		}
		return o.wobble(x, 1)
	}
	for i, r := range [2]float64{base, base + 0.3} {
		if i == 0 {
			ops = append(ops, moveTo(current[0], current[1]))
		} else {
			if o.DisableMultiStroke {
				break
			}
			x := current[0] + jitter(base)
			ops = append(ops, moveTo(x, current[1]+jitter(base)))
		}
		c := Op{Kind: CurveTo}
		// The end is drawn before the control points.
		c.Data[4] = d[4] + jitter(r)
		c.Data[5] = d[5] + jitter(r)
		for k := range 4 {
			c.Data[k] = d[k] + o.wobble(r, 1)
		}
		ops = append(ops, c)
	}
	return ops
}

func solidFill(polygons [][]Point, o *Options) OpSet {
	var ops []Op
	for _, points := range polygons {
		if len(points) <= 2 {
			continue
		}
		for i, p := range points {
			x := p[0] + o.wobble(o.MaxRandomnessOffset, 1)
			y := p[1] + o.wobble(o.MaxRandomnessOffset, 1)
			if i == 0 {
				ops = append(ops, moveTo(x, y))
			} else {
				ops = append(ops, lineTo(x, y))
			}
		}
	}
	return OpSet{FillPath, ops}
}

// Each part of an ellipse arc draws from its own random stream, so that
// changing the sweep extends the shape rather than re-rolling it.
const (
	arcStroke = iota
	arcOverlay
	arcEdges
	arcFill
)

type ellipseArc struct {
	ops          []Op
	points       []Point // along the arc, from its start to its end
	params       ellipseParams
	center       Point
	start, sweep float64
}

func newEllipseArc(x, y, width, height, start, sweep float64, o *Options) ellipseArc {
	// Turn a backwards sweep around, and cut one past a full turn.
	if sweep < 0 {
		start, sweep = start+sweep, -sweep
	}
	a := ellipseArc{center: Point{x, y}, start: start, sweep: min(sweep, math.Pi*2)}

	stroke := o.stream(arcStroke)
	a.params = newEllipseParams(width, height, stroke)
	a.ops, a.points = a.curve(1, stroke)
	if !o.DisableMultiStroke && o.Roughness != 0 {
		ops, _ := a.curve(1.5, o.stream(arcOverlay))
		a.ops = append(a.ops, ops...)
	}

	edges := o.stream(arcEdges)
	// Identical strokes on top of each other only make the line heavier.
	edges.DisableMultiStroke = o.DisableMultiStroke || o.Roughness == 0
	from, to := a.at(a.start), a.at(a.start+a.sweep)
	a.ops = append(a.ops, doubleLine(x, y, from[0], from[1], edges, false)...)
	a.ops = append(a.ops, doubleLine(to[0], to[1], x, y, edges, false)...)
	return a
}

func (a *ellipseArc) at(angle float64) Point {
	return Point{
		a.center[0] + float64(a.params.rx*jsnum.Cos(angle)),
		a.center[1] + float64(a.params.ry*jsnum.Sin(angle)),
	}
}

func (a *ellipseArc) fill(o *Options) OpSet {
	f := o.stream(arcFill)
	if o.FillStyle == FillSolid {
		ops, _ := a.curve(1, f)
		return OpSet{FillPath, append(ops, lineTo(a.center[0], a.center[1]))}
	}
	return patternFill([][]Point{append(slices.Clone(a.points), a.center)}, f)
}

// stream returns the options with a random stream of their own, derived from
// the seed. Neighboring seeds start almost in step, hence the mixing.
func (o *Options) stream(n uint32) *Options {
	s := *o
	if o.Seed != 0 {
		mixed := (uint32(o.Seed) ^ (n+1)*0x9e3779b1) * 0x85ebca6b //nolint:gosec // mixing bits
		// Odd, as the generator loses its low bits to an even seed.
		s.Seed = int32((mixed^mixed>>15)>>1 | 1) //nolint:gosec // 31 bits
	}
	s.rand = jsnum.NewRandom(s.Seed, s.unseeded)
	return &s
}

// curve returns the arc as a curve, and the points on it the curve runs
// through. The points are a step apart, counted from the start, and go on
// beyond the end, where the curve is cut: a longer sweep draws more of the
// same curve.
func (a *ellipseArc) curve(offset float64, o *Options) ([]Op, []Point) {
	step := a.params.increment
	if o.Roughness == 0 {
		step /= 4
	}
	whole := math.Floor(a.sweep / step)
	rest := a.sweep/step - whole
	steps := int(whole)
	if rest < 1e-9 && steps > 0 {
		steps--
		rest = 1
	}

	point := func(i int, d Point) Point {
		angle := a.start + float64(float64(i)*step)
		return Point{
			d[0] + a.center[0] + float64(a.params.rx*jsnum.Cos(angle)),
			d[1] + a.center[1] + float64(a.params.ry*jsnum.Sin(angle)),
		}
	}
	roughen := func() Point {
		x := o.wobble(offset, 1)
		return Point{x, o.wobble(offset, 1)}
	}

	points := []Point{point(-1, roughen())}
	if o.PreserveVertices {
		points = append(points, point(0, Point{}))
	} else {
		points = append(points, point(0, roughen()))
	}
	for i := 1; i <= steps; i++ {
		d := roughen()
		// The arc ends on the ellipse: the wobble fades over the last step.
		settled := min(1, a.sweep/step-float64(i))
		points = append(points, point(i, Point{d[0] * settled, d[1] * settled}))
	}
	points = append(points, point(steps+1, Point{}), point(steps+2, Point{}))
	ops := curveOps(points, o)

	// Cut the curve between the last two points where the sweep ends, and
	// move the cut onto the ellipse for the arc to meet its edge.
	from := points[steps+1]
	end := a.at(a.start + a.sweep)
	last := &ops[len(ops)-1]
	mix := func(p, q float64) float64 { return p + float64((q-p)*rest) }
	for axis := range 2 {
		p, q, r := mix(from[axis], last.Data[axis]), mix(last.Data[axis], last.Data[axis+2]), mix(last.Data[axis+2], last.Data[axis+4])
		pq := mix(p, q)
		cut := mix(pq, mix(q, r))
		last.Data[axis] = p
		last.Data[axis+2] = pq + end[axis] - cut
		last.Data[axis+4] = end[axis]
	}
	return ops, append(slices.Clone(points[1:steps+2]), end)
}

func pointsOnPath(segments []segment, tolerance, distance float64, o *Options) [][]Point {
	var sets [][]Point
	var current, pending []Point
	var start Point
	flushCurve := func() {
		if len(pending) >= 4 {
			current = append(current, o.pointsOn(pending, tolerance, 0)...)
		}
		pending = nil
	}
	flush := func() {
		flushCurve()
		if len(current) > 0 {
			sets = append(sets, current)
			current = nil
		}
	}
	for _, s := range segments {
		d := s.data
		switch s.key {
		case 'M':
			flush()
			start = Point{d[0], d[1]}
			current = append(current, start)
		case 'L':
			flushCurve()
			current = append(current, Point{d[0], d[1]})
		case 'C':
			if len(pending) == 0 {
				from := start
				if len(current) > 0 {
					from = current[len(current)-1]
				}
				pending = append(pending, from)
			}
			pending = append(pending, Point{d[0], d[1]}, Point{d[2], d[3]}, Point{d[4], d[5]})
		case 'Z':
			flushCurve()
			current = append(current, start)
		}
	}
	flush()
	if distance == 0 {
		return sets
	}
	for i := range sets {
		sets[i] = geom.Simplify(sets[i], distance)
	}
	return sets
}
