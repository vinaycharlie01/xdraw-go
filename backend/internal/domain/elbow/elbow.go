// Package elbow finds the way of elbow arrows, which go level and upright only,
// around the shapes they connect. It ports element/elbowArrow.ts.
package elbow

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

// reachAtOne is how far from a shape arrows are bound when nothing is zoomed.
const reachAtOne = 15

// farthest is where a point can be.
const farthest = 1e6

// Change is what is new about an arrow. Its bindings are changed before.
type Change struct {
	// Points are the first and the last point, or as many as the arrow has.
	Points []geom.Point
	// Segments are the parts that were moved by hand, if Pinned.
	Segments []element.FixedSegment
	Pinned   bool
}

// Options are how an arrow is dragged, if it is.
type Options struct {
	Dragging  bool // an end, which is only bound once it is dropped
	Free      bool // it isn't going to be bound
	NoMiddles bool // it doesn't snap to the middles of sides
	// Inside says that an end is going to be bound to a place in a shape, or
	// not. Nil leaves that to its binding.
	Inside [2]*bool
	// At returns the shape that an end at a place would be bound to.
	At func(p geom.Point) *element.Element
}

// Straight reports whether points are connected by level and upright lines.
func Straight(points []geom.Point) bool {
	for i := 1; i < len(points); i++ {
		if math.Abs(points[i][0]-points[i-1][0]) >= shortest && math.Abs(points[i][1]-points[i-1][1]) >= shortest {
			return false
		}
	}
	return true
}

// Update changes an arrow, and finds a new way for it. Without a change it only
// joins parts that became too short or straight. It ports updateElbowArrowPoints.
func Update(m element.Map, arrow *element.Element, c Change, o Options) {
	arrow.Angle = 0
	if len(arrow.Points) < 2 {
		if c.Points != nil {
			place(arrow, c.Points)
		}
		return
	}
	segments := arrow.FixedSegments
	if c.Pinned {
		segments = c.Segments
	}
	points := slices.Clone(arrow.Points)
	if len(c.Points) == 2 {
		points[0], points[len(points)-1] = c.Points[0], c.Points[1]
	} else if c.Points != nil {
		points = slices.Clone(c.Points)
	}
	for _, b := range bindings(arrow) {
		if b != nil && attachable(m, b.ElementID) == nil && (Straight(points) || c.Points == nil && !c.Pinned) {
			set(arrow, onCanvas(arrow, points), arrow.FixedSegments, arrow.StartIsSpecial, arrow.EndIsSpecial)
			return
		}
	}
	switch {
	case c.Points == nil && !c.Pinned:
		tidy(m, arrow)
	case len(segments) == 0:
		set(arrow, newPlan(m, arrow, points, o).route(m), nil, nil, nil)
	case len(arrow.FixedSegments) > len(segments):
		release(m, arrow, segments)
	case c.Points == nil:
		moveSegment(arrow, segments, newPlan(m, arrow, points, o))
	case c.Pinned:
		place(arrow, points)
		arrow.FixedSegments = segments
	default:
		dragEnd(arrow, points, segments, newPlan(m, arrow, points, o))
	}
}

func onCanvas(arrow *element.Element, points []geom.Point) []geom.Point {
	out := slices.Clone(points)
	for i, p := range out {
		out[i] = geom.Point{arrow.X + p[0], arrow.Y + p[1]}
	}
	return out
}

func place(arrow *element.Element, points []geom.Point) {
	arrow.Points = points
	box := element.Bounds{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range points {
		box = around(box, element.Bounds{p[0], p[1], p[0], p[1]})
	}
	arrow.Width, arrow.Height = box[2]-box[0], box[3]-box[1]
}

// set gives an arrow points on the canvas. It stays as it is without any.
func set(arrow *element.Element, points []geom.Point, segments []element.FixedSegment, start, end *bool) {
	if len(points) == 0 {
		return
	}
	first := points[0]
	local := make([]geom.Point, len(points))
	for i, p := range points {
		for axis := range p {
			local[i][axis] = geom.Clamp(p[axis]-first[axis], -farthest, farthest)
		}
	}
	arrow.X, arrow.Y = geom.Clamp(first[0], -farthest, farthest), geom.Clamp(first[1], -farthest, farthest)
	place(arrow, local)
	arrow.FixedSegments, arrow.StartIsSpecial, arrow.EndIsSpecial = nil, start, end
	if len(segments) > 0 {
		arrow.FixedSegments = segments
	}
}
