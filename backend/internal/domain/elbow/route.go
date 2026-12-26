package elbow

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

const (
	// padding is how far from a shape an arrow turns.
	padding = 40
	// baseGap is between a shape and an arrow, without the stroke of the shape.
	baseGap = 5
	// shortest is the length below which a part of an arrow is left out.
	shortest = 1
	// corner is the radius of the corners of an arrow.
	corner = 16
	// slack keeps rounding from making two boxes overlap.
	slack = 0.00000000001
)

// sides are lengths at the top, right, bottom and left.
type sides [4]float64

// toward is one length on the side of a heading, and another on the rest.
func toward(h heading, head, side float64) sides {
	out := sides{side, side, side, side}
	out[h] = head
	return out
}

// aabb is the box around a shape as it is turned, larger by the sides.
func aabb(m element.Map, el *element.Element, by sides) element.Bounds {
	var b element.Bounds
	if el.IsWedge() {
		b = m.VisibleBounds(el)
	} else {
		center := m.Center(el)
		b = element.Bounds{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		for _, p := range [4]geom.Point{{el.X, el.Y}, {el.X + el.Width, el.Y}, {el.X + el.Width, el.Y + el.Height}, {el.X, el.Y + el.Height}} {
			p = p.Rotate(center, el.Angle)
			b = around(b, element.Bounds{p[0], p[1], p[0], p[1]})
		}
	}
	return element.Bounds{b[0] - by[left], b[1] - by[up], b[2] + by[right], b[3] + by[down]}
}

func around(a, b element.Bounds) element.Bounds {
	return element.Bounds{math.Min(a[0], b[0]), math.Min(a[1], b[1]), math.Max(a[2], b[2]), math.Max(a[3], b[3])}
}

func within(p geom.Point, b element.Bounds) bool {
	return p[0] > b[0] && p[0] < b[2] && p[1] > b[1] && p[1] < b[3]
}

// crosses reports whether a level or upright line passes through a box.
func crosses(a, b geom.Point, box element.Bounds) bool {
	return math.Min(a[0], b[0]) < box[2] && math.Max(a[0], b[0]) > box[0] &&
		math.Min(a[1], b[1]) < box[3] && math.Max(a[1], b[1]) > box[1]
}

// plan is what a route depends on. Pairs are of the start and the end.
type plan struct {
	at      [2]geom.Point
	way     [2]heading          // away from the shape
	shape   [2]*element.Element // that an end is at, or nil
	boxes   [2]element.Bounds   // that the route goes around
	common  element.Bounds
	heads   [2]*element.Arrowhead
	started bool // the start is bound
}

func bindings(el *element.Element) [2]*element.Binding {
	return [2]*element.Binding{el.StartBinding, el.EndBinding}
}

// newPlan ports getElbowArrowData, for an arrow with its first and last point at
// other places.
func newPlan(m element.Map, arrow *element.Element, points []geom.Point, o Options) plan {
	p := plan{heads: [2]*element.Arrowhead{arrow.StartArrowhead, arrow.EndArrowhead}, started: arrow.StartBinding != nil}
	bound := bindings(arrow)
	placed := *arrow
	placed.Points = points
	// the start of a new arrow orbits its shape once the end leaves that
	orbits := o.Inside[0] != nil && !*o.Inside[0] && o.Inside[1] != nil
	for i, b := range bound {
		local := points[0]
		if i == 1 {
			local = points[len(points)-1]
		}
		at := geom.Point{arrow.X + local[0], arrow.Y + local[1]}
		var to *element.Element
		if b != nil {
			to = attachable(m, b.ElementID)
		}
		inside := b != nil && b.Mode == element.Inside
		if o.Inside[i] != nil {
			inside = *o.Inside[i]
		}
		p.shape[i] = to
		if o.Dragging && !o.Free {
			switch {
			case inside:
				p.shape[i] = nil
			case i == 0 && orbits && b != nil:
			default:
				p.shape[i] = o.At(at)
			}
		}
		switch {
		case inside && o.Dragging && o.Inside[i] == nil && to != nil:
			at = m.Focus(to, b)
		case o.Dragging && p.shape[i] != nil && (!o.Free || i == 0 && orbits):
			at = snap(m, &placed, p.shape[i], i == 1, reachAtOne, !o.NoMiddles)
		case !o.Dragging && p.shape[i] != nil:
			at = m.Focus(p.shape[i], b)
		}
		p.at[i] = at
		if inside {
			p.shape[i] = nil
		}
	}

	var small, large, near, own [2]element.Bounds
	alone := p.shape == [2]*element.Element{}
	for i, shape := range p.shape {
		at := p.at[i]
		small[i] = element.Bounds{at[0] - 2, at[1] - 2, at[0] + 2, at[1] + 2}
		if shape == nil {
			p.way[i] = headed(p.at[1-i], at)
			large[i], near[i], own[i] = small[i], small[i], small[i]
			continue
		}
		p.way[i] = leaving(m, shape, at)
		gaps := 2.0
		if p.heads[i] != nil {
			gaps = 6
		}
		large[i] = aabb(m, shape, toward(p.way[i], shape.BindingGap()*gaps, 1))
		near[i] = aabb(m, shape, sides{padding, padding, padding, padding})
		own[i] = aabb(m, shape, sides{})
	}
	overlap := within(p.at[0], near[1]) || within(p.at[1], near[0])
	boxes := large
	if overlap {
		boxes = small
	}
	for i := range own {
		if p.shape[i] == nil {
			own[i] = boxes[i]
		}
	}
	p.common = around(boxes[0], boxes[1])
	var by [2]sides
	for i := range by {
		head, side := 0.0, 0.0
		if !overlap {
			side = padding
		}
		if !alone {
			head = padding
			if !overlap {
				head -= baseGap * 2
				if p.heads[i] != nil {
					head -= baseGap * 4
				}
			}
		}
		by[i] = toward(p.way[i], head, side)
	}
	p.boxes = grown(boxes, own, p.common, by, overlap)
	return p
}

func attachable(m element.Map, id string) *element.Element {
	if el := m[id]; el != nil && el.Attachable() {
		return el
	}
	return nil
}

// leaving is the way an arrow leaves a shape that it is bound to at a place.
func leaving(m element.Map, shape *element.Element, p geom.Point) heading {
	d := m.OutlineDistance(shape, p)
	box := aabb(m, shape, sides{d, d, d, d})
	if d == 0 || d > reachAtOne {
		return headed(p, box.Center())
	}
	return headedFrom(shape, box, p)
}

// grown makes the boxes of both ends larger until they touch, so that routes
// run in the middle between shapes. It ports generateDynamicAABBs.
func grown(boxes, own [2]element.Bounds, common element.Bounds, by [2]sides, overlap bool) [2]element.Bounds {
	var out [2]element.Bounds
	for i := range out {
		a, b, mine, theirs := boxes[i], boxes[1-i], own[i], own[1-i]
		diff := [4]float64{by[i][left], by[i][up], by[i][right], by[i][down]}
		for side := range out[i] {
			sign, least := 1.0, math.Max
			other, across := side-2, 1-side%2
			if side < 2 { // left or top
				sign, least, other = -1, math.Min, side+2
			}
			middle := (mine[side] + theirs[other]) / 2
			moved := a[side] + sign*diff[side]
			switch {
			case sign*a[side] < sign*b[other]: // the other box is beyond this side
				out[i][side] = middle
				if a[across] > b[across+2] || a[across+2] < b[across] {
					out[i][side] = least(middle, moved)
				}
			case sign*a[side] < sign*b[side]:
				out[i][side] = moved
			default:
				out[i][side] = common[side] + sign*diff[side]
			}
		}
	}
	first, second := out[0], out[1]
	c := around(first, second)
	if overlap || first[2]-first[0]+second[2]-second[0] <= c[2]-c[0]+slack || first[3]-first[1]+second[3]-second[1] <= c[3]-c[1]+slack {
		return out
	}
	// they overlap though the shapes don't: split what is between them
	a, b := boxes[0], boxes[1]
	center := second.Center()
	turns := func(x1, y1, x2, y2 float64) bool {
		return geom.Vector{x1 - center[0], y1 - center[1]}.Cross(geom.Vector{x2 - center[0], y2 - center[1]}) > 0
	}
	between := func(low, high float64) float64 { return low + (high-low)/2 }
	falling, rising := turns(a[0], a[1], a[2], a[3]), turns(a[2], a[1], a[0], a[3])
	switch {
	case b[0] > a[2] && a[1] > b[3]: // the start is at the bottom left
		if rising {
			first[2] = between(first[2], second[0])
			second[0] = first[2]
		} else {
			first[1] = between(second[3], first[1])
			second[3] = first[1]
		}
	case a[2] < b[0] && a[3] < b[1]: // top left
		if falling {
			first[3] = between(first[3], second[1])
			second[1] = first[3]
		} else {
			first[2] = between(first[2], second[0])
			second[0] = first[2]
		}
	case a[0] > b[2] && a[3] < b[1]: // top right
		if rising {
			first[0] = between(second[2], first[0])
			second[2] = first[0]
		} else {
			first[3] = between(first[3], second[1])
			second[1] = first[3]
		}
	case a[0] > b[2] && a[1] > b[3]: // bottom right
		if falling {
			first[0] = between(second[2], first[0])
			second[2] = first[0]
		} else {
			first[1] = between(second[3], first[1])
			second[3] = first[1]
		}
	}
	return [2]element.Bounds{first, second}
}

// route returns the corners of an arrow, or nil if there is no way.
func (p plan) route(m element.Map) []geom.Point {
	points := p.simple(m)
	if points == nil {
		points = p.searched()
	}
	return corners(withoutShort(points))
}

// simple is a route with one corner, or with two, if there is enough space for
// it. It ports getSimpleRoute.
func (p plan) simple(m element.Map) []geom.Point {
	one := p.way[0].horizontal() != p.way[1].horizontal()
	if p.shape[0] == nil || p.shape[1] == nil || p.shape[0].ID == p.shape[1].ID || !one && p.way[0] != p.way[1].flip() {
		return nil
	}
	ahead := geom.VectorFrom(p.at[1], p.at[0]).Dot(p.way[0].vector())
	var legs [2]float64
	if one {
		legs = [2]float64{ahead, geom.VectorFrom(p.at[0], p.at[1]).Dot(p.way[1].vector())}
	} else {
		legs[0] = ahead / 2
		if (p.heads[0] == nil) != (p.heads[1] == nil) { // the one with a head gets more
			legs[0] = math.Max(ahead/2, math.Min(padding, ahead-corner*2))
			if p.heads[0] == nil {
				legs[0] = ahead - legs[0]
			}
		}
		legs[1] = ahead - legs[0]
	}
	var turns [2]geom.Point
	var boxes [2]element.Bounds
	for i, leg := range legs {
		least := corner / 2.0
		if p.heads[i] != nil {
			least = math.Max(least, p.heads[i].Size())
		}
		if leg <= least {
			return nil
		}
		turns[i] = p.at[i].Translate(p.way[i].vector().Scale(leg))
		gap := p.shape[i].BindingGap()
		boxes[i] = aabb(m, p.shape[i], sides{gap, gap, gap, gap})
	}
	if crosses(p.at[0], turns[0], boxes[1]) || crosses(turns[0], turns[1], boxes[0]) ||
		crosses(turns[0], turns[1], boxes[1]) || crosses(turns[1], p.at[1], boxes[0]) {
		return nil
	}
	return []geom.Point{p.at[0], turns[0], turns[1], p.at[1]}
}

// searched is the best way on a grid that keeps a distance from the shapes.
func (p plan) searched() []geom.Point {
	var stops [2]geom.Point // where the ends meet the edges of their boxes
	for i, box := range p.boxes {
		stops[i] = [4]geom.Point{{p.at[i][0], box[1]}, {box[2], p.at[i][1]}, {p.at[i][0], box[3]}, {box[0], p.at[i][1]}}[p.way[i]]
	}
	g := newGrid([]element.Bounds{p.boxes[0], p.boxes[1], p.common}, stops[0], p.way[0], stops[1], p.way[1])
	start, end := g.at(stops[0]), g.at(stops[1])
	if start == nil || end == nil {
		return nil
	}
	if n := g.at(p.at[1]); n != nil && p.shape[1] != nil {
		n.closed = true
	}
	if n := g.at(p.at[0]); n != nil && p.started {
		n.closed = true
	}
	boxes := p.boxes[:]
	if within(start.at, p.boxes[1]) || within(end.at, p.boxes[0]) {
		boxes = nil
	}
	path := g.search(start, end, p.way[0], p.way[1], boxes)
	if path == nil {
		return nil
	}
	return append(append([]geom.Point{p.at[0]}, path...), p.at[1])
}

func withoutShort(points []geom.Point) []geom.Point {
	if len(points) < 4 {
		return points
	}
	out := points[:1:1]
	for i, p := range points[1:] {
		if i == len(points)-2 || geom.Distance(points[i], p) > shortest {
			out = append(out, p)
		}
	}
	return out
}

// corners leaves out the points that an arrow goes straight through.
func corners(points []geom.Point) []geom.Point {
	if len(points) < 2 {
		return points
	}
	level := func(a, b geom.Point) bool { return math.Abs(a[1]-b[1]) < math.Abs(a[0]-b[0]) }
	was := level(points[0], points[1])
	out := points[:1:1]
	for i := 1; i < len(points)-1; i++ {
		next := level(points[i], points[i+1])
		if next != was {
			out = append(out, points[i])
		}
		was = next
	}
	return append(out, points[len(points)-1])
}
