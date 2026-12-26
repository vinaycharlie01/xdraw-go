package element

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/color"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/rough"
)

// Where the parts of cardinality markers go, in multiples of the part's size.
// Negative offsets move a part towards the tip.
const (
	oneOrManyBarOffset = -0.25
	innerBarOffset     = -0.5
	zeroCircleOffset   = 1.5
	zeroCircleScale    = 0.8
)

// Size in pixels.
func (a Arrowhead) Size() float64 {
	switch a {
	case HeadArrow:
		return 25
	case HeadDiamond, HeadDiamondOutline:
		return 12
	case CardinalityOne, CardinalityExactlyOne, CardinalityZeroOrOne:
		return 20
	default: // the others need nothing here
	}
	return 15
}

const (
	arrowAngle       = 20.0
	widestArrowAngle = 30.0
	widestArrowSize  = 10.0
)

// angle between a side and the arrow. Small "arrow" heads open up, so that
// they don't collapse into the line.
func (a Arrowhead) angle(size float64) geom.Degrees {
	switch a {
	case HeadBar:
		return 90
	case HeadArrow:
		full := a.Size()
		shrinkage := geom.Clamp((full-size)/(full-widestArrowSize), 0, 1)
		return arrowAngle + float64((widestArrowAngle-arrowAngle)*shrinkage)
	default: // the others need nothing here
	}
	return 25
}

// corner is the arrow's last segment, the one before it, and how much the
// arrow turns between them.
type corner struct {
	length, prevLength float64
	turn               geom.Radians
}

func (e *Element) lastCorner(atStart bool) (corner, bool) {
	n := len(e.Points)
	if n < 3 {
		return corner{}, false
	}
	tip, mid, prev := e.Points[n-1], e.Points[n-2], e.Points[n-3]
	if atStart {
		tip, mid, prev = e.Points[0], e.Points[1], e.Points[2]
	}
	c := corner{length: geom.Distance(tip, mid), prevLength: geom.Distance(mid, prev)}
	if c.length == 0 || c.prevLength == 0 {
		return corner{}, false
	}
	if e.IsElbowArrow() {
		// the arrow effectively turns halfway into the rounding
		rounding := min(elbowRadius, c.length/2, c.prevLength/2) / 2
		c.length -= rounding
		c.prevLength -= rounding
	}
	cos := geom.VectorFrom(tip, mid).Dot(geom.VectorFrom(mid, prev)) / (c.length * c.prevLength)
	c.turn = jsnum.Acos(geom.Clamp(cos, -1, 1))
	return c, true
}

// clearSize is the size up to which a head reaching past the last segment
// keeps its sides clearance away from the previous one.
func (c corner) clearSize(side geom.Degrees, clearance float64) float64 {
	angle := geom.DegreesToRadians(side)
	if c.turn <= angle {
		return math.Inf(1) // the previous segment stays between the sides
	}
	return (float64(c.length*jsnum.Sin(c.turn)) - clearance) / jsnum.Sin(c.turn-angle)
}

// markerScale is how much all parts of a cardinality marker have to shrink to
// fit on the last segment.
func (c corner) markerScale(marker Arrowhead, strokeWidth float64) float64 {
	bar := func(offset float64) float64 {
		size := CardinalityOne.Size()
		angle := geom.DegreesToRadians(CardinalityOne.angle(size))
		return c.length / (size * (offset + jsnum.Cos(angle) + float64(jsnum.Sin(angle)*jsnum.Tan(c.turn/2))))
	}
	foot := c.length / CardinalityMany.Size()
	circle := (c.length - (strokeWidth-2)*zeroCircleScale/2 - strokeWidth) /
		(HeadCircleOutline.Size() * (zeroCircleOffset + zeroCircleScale/2))
	switch marker {
	case CardinalityOne:
		return min(1, bar(0))
	case CardinalityMany:
		return min(1, foot)
	case CardinalityOneOrMany:
		return min(1, foot, bar(oneOrManyBarOffset))
	case CardinalityExactlyOne:
		return min(1, bar(innerBarOffset), bar(0))
	case CardinalityZeroOrOne:
		return min(1, circle, bar(innerBarOffset))
	case CardinalityZeroOrMany:
		return min(1, foot, circle)
	default: // the others need nothing here
	}
	return math.NaN()
}

// sizeBeyondSegment is the size a head may grow to when the last segment is
// too short to fit it, or 0.
func (e *Element) sizeBeyondSegment(atStart bool, head Arrowhead) float64 {
	c, ok := e.lastCorner(atStart)
	if !ok {
		return 0
	}
	// not more than half of the last two segments
	limit := (c.length + c.prevLength) / 2
	// a curved arrow bends away from a longer head
	curved := e.Roundness != nil && !e.IsElbowArrow()
	marker := e.EndArrowhead
	if atStart {
		marker = e.StartArrowhead
	}
	if marker != nil && marker.isCardinality() {
		if curved {
			return 0
		}
		return head.Size() * c.markerScale(*marker, e.StrokeWidth)
	}
	if head == HeadCircle || head == HeadCircleOutline {
		return limit
	}
	if curved {
		return 0
	}
	switch head {
	case HeadBar:
		// keep the bar's ends closer to the tip than to the previous segment
		return min(limit, c.length/jsnum.Tan(c.turn/2))
	case HeadDiamond, HeadDiamondOutline:
		return c.length / 2
	case HeadTriangle, HeadTriangleOutline:
		return min(limit, c.clearSize(head.angle(head.Size()), 0))
	case HeadArrow:
		legible := head.Size() / 2
		return min(legible, limit,
			c.clearSize(head.angle(legible), e.StrokeWidth),
			c.clearSize(head.angle(0), e.StrokeWidth))
	default: // the others need nothing here
	}
	return 0
}

// pathOps returns the outline's instructions.
func pathOps(d rough.Drawable) []rough.Op {
	for _, s := range d.Sets {
		if s.Kind == rough.Path {
			return s.Ops
		}
	}
	if len(d.Sets) == 0 {
		return nil
	}
	return d.Sets[0].Ops
}

// headPoints is the geometry of an arrowhead.
type headPoints struct {
	tip      geom.Point
	sides    [2]geom.Point
	back     geom.Point // diamonds
	diameter float64    // circles
}

// headPoints places a head, moved back by offset times its size. ok is false
// when the arrow is too short to have a direction.
func (e *Element) headPoints(line rough.Drawable, atStart bool, head Arrowhead, offset float64) (h headPoints, ok bool) {
	ops := pathOps(line)
	i := len(ops) - 1
	if atStart {
		i = 1
	}
	if len(ops) < 2 || ops[i].Kind != rough.CurveTo {
		return h, false
	}
	point := func(d []float64) geom.Point { return geom.Point{d[0], d[1]} }
	d := ops[i].Data[:]
	p1, p2, p3 := point(d), point(d[2:]), point(d[4:])
	var p0 geom.Point
	switch prev := ops[i-1]; prev.Kind {
	case rough.Move:
		p0 = point(prev.Data[:])
	case rough.CurveTo:
		p0 = point(prev.Data[4:])
	default: // the others need nothing here
	}
	end := p3
	if atStart {
		end = p0
	}
	// the direction near the end, from a point a bit along the curve
	t := 0.3
	rest := 1 - t
	near := func(k int) float64 {
		return float64(jsnum.Pow(rest, 3)*p3[k]) + float64(3*t*jsnum.Pow(rest, 2)*p2[k]) +
			float64(3*jsnum.Pow(t, 2)*rest*p1[k]) + float64(p0[k]*jsnum.Pow(t, 3))
	}
	from := geom.Point{near(0), near(1)}
	distance := jsnum.Hypot(end[0]-from[0], end[1]-from[1])
	nx, ny := (end[0]-from[0])/distance, (end[1]-from[1])/distance

	n := len(e.Points)
	lastIndex, beforeIndex := n-1, n-2
	if atStart {
		lastIndex, beforeIndex = 0, 1
	}
	last, before := e.Points[lastIndex], geom.Point{}
	if n > 1 {
		before = e.Points[beforeIndex]
	}
	length := jsnum.Hypot(last[0]-before[0], last[1]-before[1])

	isDiamond := head == HeadDiamond || head == HeadDiamondOutline
	share := 0.5
	if isDiamond {
		share = 0.25
	}
	full := head.Size()
	size := min(full, length*share)
	if size < full {
		size = min(full, max(size, e.sizeBeyondSegment(atStart, head)))
	}
	h.tip = geom.Point{end[0] - float64(nx*size*offset), end[1] - float64(ny*size*offset)}
	base := geom.Point{h.tip[0] - float64(nx*size), h.tip[1] - float64(ny*size)}

	angle := head.angle(size)
	left, right := geom.DegreesToRadians(-angle), geom.DegreesToRadians(angle)
	switch head {
	case HeadCircle, HeadCircleOutline:
		h.diameter = jsnum.Hypot(base[1]-h.tip[1], base[0]-h.tip[0]) + e.StrokeWidth - 2
	case CardinalityMany, CardinalityOneOrMany:
		// the foot spreads out from the base
		h.sides = [2]geom.Point{h.tip.Rotate(base, left), h.tip.Rotate(base, right)}
		h.tip = base
	default:
		h.sides = [2]geom.Point{base.Rotate(h.tip, left), base.Rotate(h.tip, right)}
		if !isDiamond {
			break
		}
		if atStart {
			h.back = geom.Point{h.tip[0] + float64(size*2), h.tip[1]}.
				Rotate(h.tip, jsnum.Atan2(before[1]-h.tip[1], before[0]-h.tip[0]))
		} else {
			h.back = geom.Point{h.tip[0] - float64(size*2), h.tip[1]}.
				Rotate(h.tip, jsnum.Atan2(h.tip[1]-before[1], h.tip[0]-before[0]))
		}
	}
	return h, true
}

// headStyle draws the arrowheads of one arrow.
type headStyle struct {
	e       *Element
	line    rough.Drawable
	options rough.Options
	look    Look
}

func (s headStyle) draw(atStart bool, head Arrowhead) []rough.Drawable {
	at := func(part Arrowhead, offset float64) (headPoints, bool) {
		return s.e.headPoints(s.line, atStart, part, offset)
	}
	stroke := color.Themed(s.e.StrokeColor, s.look.Dark)
	background := color.Themed(s.look.Background, s.look.Dark)
	filled := func(outline Arrowhead) string {
		if head == outline {
			return background
		}
		return stroke
	}
	bar := func(offset float64) []rough.Drawable {
		p, ok := at(CardinalityOne, offset)
		if !ok {
			return nil
		}
		return []rough.Drawable{rough.Line(p.sides[0][0], p.sides[0][1], p.sides[1][0], p.sides[1][1], s.lineOptions())}
	}
	circle := func(part Arrowhead, offset, scale float64, fill string) []rough.Drawable {
		p, ok := at(part, offset)
		if !ok {
			return nil
		}
		o := s.solidOptions(0.5)
		o.Stroke = stroke
		return []rough.Drawable{filledOutline(rough.Circle(p.tip[0], p.tip[1], p.diameter*scale, o), fill)}
	}
	switch head {
	case HeadCircle, HeadCircleOutline:
		return circle(head, 0, 1, filled(HeadCircleOutline))
	case HeadTriangle, HeadTriangleOutline, HeadDiamond, HeadDiamondOutline:
		p, ok := at(head, 0)
		if !ok {
			return nil
		}
		points := []geom.Point{p.tip, p.sides[0], p.sides[1]}
		fill := filled(HeadTriangleOutline)
		if head == HeadDiamond || head == HeadDiamondOutline {
			points = []geom.Point{p.tip, p.sides[0], p.back, p.sides[1]}
			fill = filled(HeadDiamondOutline)
		}
		o := s.solidOptions(1)
		o.PreserveVertices = true // only bow the edges
		return []rough.Drawable{filledOutline(rough.Polygon(points, o), fill)}
	case CardinalityOne:
		return bar(0)
	case CardinalityOneOrMany:
		return append(s.toTip(at(CardinalityMany, 0)), bar(oneOrManyBarOffset)...)
	case CardinalityExactlyOne:
		return append(bar(innerBarOffset), bar(0)...)
	case CardinalityZeroOrOne:
		return append(circle(HeadCircleOutline, zeroCircleOffset, zeroCircleScale, background), bar(innerBarOffset)...)
	case CardinalityZeroOrMany:
		return append(s.toTip(at(CardinalityMany, 0)),
			circle(HeadCircleOutline, zeroCircleOffset, zeroCircleScale, background)...)
	default: // the others need nothing here
	}
	return s.toTip(at(head, 0))
}

// toTip draws both sides, each towards the tip.
func (s headStyle) toTip(p headPoints, ok bool) []rough.Drawable {
	if !ok {
		return nil
	}
	o := s.lineOptions()
	return []rough.Drawable{
		rough.Line(p.sides[0][0], p.sides[0][1], p.tip[0], p.tip[1], o),
		rough.Line(p.sides[1][0], p.sides[1][1], p.tip[0], p.tip[1], o),
	}
}

func (s headStyle) lineOptions() rough.Options {
	o := s.options
	o.StrokeLineDash = nil
	if s.e.StrokeStyle == StrokeDotted {
		// a smaller gap, to keep short lines legible
		dash := dotted(s.e.StrokeWidth - 1)
		o.StrokeLineDash = []float64{dash[0], dash[1] - 1}
	}
	o.Roughness = min(1, o.Roughness)
	return o
}

// solidOptions are for closed heads. A second stroke would stray from the
// fill.
func (s headStyle) solidOptions(roughness float64) rough.Options {
	o := s.options
	o.Roughness = min(roughness, o.Roughness)
	o.DisableMultiStroke = true
	o.StrokeLineDash = nil
	return o
}

// filledOutline fills a sketched outline exactly up to its stroke.
func filledOutline(d rough.Drawable, fill string) rough.Drawable {
	var ops []rough.Op
	for _, set := range d.Sets {
		ops = append(ops, set.Ops...)
	}
	// polygons are drawn edge by edge, each starting with a move
	for i := range ops {
		if i > 0 && ops[i].Kind == rough.Move {
			ops[i].Kind = rough.LineTo
		}
	}
	d.Options.Fill = fill
	d.Sets = slices.Insert(d.Sets, 0, rough.OpSet{Kind: rough.FillPath, Ops: ops})
	return d
}
