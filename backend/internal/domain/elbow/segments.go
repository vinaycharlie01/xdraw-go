package elbow

import (
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

// A segment is the part of an arrow that ends at the point of its index. Those
// that a person moved stay where they are when the ends move.

func segmentAt(segments []element.FixedSegment, index int) int {
	return slices.IndexFunc(segments, func(s element.FixedSegment) bool { return s.Index == index })
}

// shift renumbers the segments after an index.
func shift(segments []element.FixedSegment, after, by int) {
	for i := range segments {
		if segments[i].Index > after {
			segments[i].Index += by
		}
	}
}

// tidy joins parts that go the same way, and leaves out those that are too
// short. It ports handleSegmentRenormalization.
func tidy(m element.Map, arrow *element.Element) {
	if len(arrow.FixedSegments) == 0 {
		return
	}
	segments, all := slices.Clone(arrow.FixedSegments), onCanvas(arrow, arrow.Points)
	var joined []geom.Point
	for i, p := range all {
		if i >= 2 && headed(p, all[i-1]) == headed(all[i-1], all[i-2]) {
			before := segmentAt(segments, i-1)
			if this := segmentAt(segments, i); this >= 0 {
				segments[this].Start = geom.Point{all[i-2][0] - arrow.X, all[i-2][1] - arrow.Y}
			}
			if before >= 0 {
				segments = slices.Delete(segments, before, before+1)
			}
			joined = joined[:len(joined)-1]
			shift(segments, i-1, -1)
		}
		joined = append(joined, p)
	}
	var points []geom.Point
	for i, p := range joined {
		if i < 3 || geom.Distance(joined[i-2], joined[i-1]) >= shortest {
			points = append(points, p)
			continue
		}
		before, last := segmentAt(segments, i-2), segmentAt(segments, i-1)
		if last >= 0 {
			segments = slices.Delete(segments, last, last+1)
		}
		if before >= 0 {
			segments = slices.Delete(segments, before, before+1)
		}
		points = points[:max(len(points)-2, 0)]
		shift(segments, i-2, -2)
		if headed(p, joined[i-1]).horizontal() {
			p[1] = joined[i-2][1]
		} else {
			p[0] = joined[i-2][0]
		}
		points = append(points, p)
	}
	segments = slices.DeleteFunc(segments, func(s element.FixedSegment) bool { return s.Index == 1 || s.Index == len(points)-1 })
	if len(segments) > 0 {
		set(arrow, points, segments, arrow.StartIsSpecial, arrow.EndIsSpecial)
		return
	}
	for i, p := range points {
		points[i] = geom.Point{p[0] - arrow.X, p[1] - arrow.Y}
	}
	set(arrow, newPlan(m, arrow, points, Options{}).route(m), nil, nil, nil)
}

// release finds a new way for a segment that is no longer pinned, between those
// that still are. It ports handleSegmentRelease.
func release(m element.Map, arrow *element.Element, segments []element.FixedSegment) {
	was := arrow.FixedSegments
	gone := slices.IndexFunc(was, func(s element.FixedSegment) bool { return segmentAt(segments, s.Index) < 0 })
	if gone < 0 {
		return
	}
	part := *arrow
	part.StartArrowhead, part.EndArrowhead = nil, nil
	last := len(arrow.Points) - 1
	from, to := 0, last+1 // the points before and from which on they stay
	var offset geom.Point
	end := arrow.Points[last]
	if gone > 0 {
		from, offset, part.StartBinding = was[gone-1].Index, was[gone-1].End, nil
	}
	if gone < len(was)-1 {
		to, end, part.EndBinding = was[gone+1].Index, was[gone+1].Start, nil
	}
	part.X, part.Y = arrow.X+offset[0], arrow.Y+offset[1]
	p := newPlan(m, &part, []geom.Point{{}, {arrow.X + end[0] - part.X, arrow.Y + end[1] - part.Y}}, Options{})
	p.heads, p.started = [2]*element.Arrowhead{arrow.StartArrowhead, arrow.EndArrowhead}, arrow.StartBinding != nil
	restored := p.route(m)
	if len(restored) < 2 {
		return
	}

	all := onCanvas(arrow, arrow.Points)
	points := slices.Clone(all[:from])
	for _, q := range restored {
		points = append(points, geom.Point{part.X + q[0] - restored[0][0], part.Y + q[1] - restored[0][1]})
	}
	points = append(points, all[min(to, len(all)):]...)
	next := slices.Clone(segments)
	shift(next, was[gone].Index, len(restored)-1-(to-from-1))

	var simple []geom.Point
	for i, q := range points {
		if i > 0 && i < len(points)-1 {
			came, goes := headed(q, points[i-1]), headed(points[i+1], q)
			if came == goes {
				shift(next, i, -1)
				continue
			}
			if came == goes.flip() {
				shift(next, i, 1)
				simple = append(simple, q)
			}
		}
		simple = append(simple, q)
	}
	no := false
	set(arrow, simple, next, &no, &no)
}

// moveSegment moves a part of an arrow with the ends of its neighbours. It ports
// handleSegmentMove.
func moveSegment(arrow *element.Element, segments []element.FixedSegment, p plan) {
	was := arrow.FixedSegments
	moved := -1
	for i, s := range segments {
		if i >= len(was) || was[i].Index != s.Index {
			moved = i
			break
		}
		x := s.Start[0] != was[i].Start[0] && s.End[0] != was[i].End[0]
		y := s.Start[1] != was[i].Start[1] && s.End[1] != was[i].End[1]
		if x != y {
			moved = i
			break
		}
	}
	if moved < 0 {
		return
	}
	segments = slices.Clone(segments)
	last := len(arrow.Points) - 1
	active := &segments[moved]
	isFirst := active.Index == 1 && segmentAt(was, 1) < 0
	isLast := active.Index == last && segmentAt(was, last) < 0

	// the first and the last part stay, and a new one next to them moves
	away := float64(padding)
	if length := geom.Distance(active.Start, active.End); length < padding+5 {
		away = length / 2
	}
	if isFirst && p.shape[0] != nil {
		active.Start = active.Start.Translate(p.way[0].vector().Scale(away))
	}
	if isLast && p.shape[1] != nil {
		active.End = active.End.Translate(p.way[1].vector().Scale(away))
	}
	for i, s := range segments {
		segments[i].Start = geom.Point{arrow.X + s.Start[0], arrow.Y + s.Start[1]}
		segments[i].End = geom.Point{arrow.X + s.End[0], arrow.Y + s.End[1]}
	}
	points := onCanvas(arrow, arrow.Points)
	first, final := points[0], points[last]
	from, to := active.Index-1, active.Index
	start, end := active.Start, active.End
	// the coordinate that is the same along a line
	same := func(a, b geom.Point) int {
		if headed(a, b).horizontal() {
			return 1
		}
		return 0
	}
	before, after := -1, -1
	if from > 0 && !points[from].Equal(points[from-1], geom.Precision) {
		before = same(points[from-1], points[from])
	}
	if to < last && !points[to].Equal(points[to+1], geom.Precision) {
		after = same(points[to+1], points[to])
	}
	if before >= 0 {
		points[from-1][before] = start[before] //nolint:gosec // only set when there is a point before
	}
	points[from], points[to] = start, end
	if after >= 0 {
		points[to+1][after] = end[after] //nolint:gosec // only set when there is a point after
	}
	if i := segmentAt(segments, from); i >= 0 {
		axis := same(segments[i].End, segments[i].Start)
		segments[i].Start[axis] = start[axis]
		segments[i].End = start
	}
	if i := segmentAt(segments, to+1); i >= 0 {
		axis := same(segments[i].End, segments[i].Start)
		segments[i].End[axis] = end[axis]
		segments[i].Start = end
	}

	if isFirst {
		level := headed(points[1], points[0]).horizontal()
		if p.shape[0] != nil {
			level = p.way[0].horizontal()
		}
		turn := geom.Point{first[0], start[1]}
		if level {
			turn = geom.Point{start[0], first[1]}
		}
		points = slices.Insert(points, 0, turn)
		by := 1
		if p.shape[0] != nil {
			points = slices.Insert(points, 0, first)
			by = 2
		}
		shift(segments, 0, by)
	}
	if isLast {
		turn := geom.Point{final[0], end[1]}
		if p.way[1].horizontal() {
			turn = geom.Point{end[0], final[1]}
		}
		points = append(points, turn)
		if p.shape[1] != nil {
			points = append(points, final)
		}
	}
	for i, s := range segments {
		segments[i].Start = geom.Point{s.Start[0] - arrow.X, s.Start[1] - arrow.Y}
		segments[i].End = geom.Point{s.End[0] - arrow.X, s.End[1] - arrow.Y}
	}
	no := false
	set(arrow, points, segments, &no, &no)
}

// dragEnd moves the ends of an arrow with pinned segments. The parts next to
// the ends follow. An end with an additional part, as it would leave its shape
// the wrong way without, is special. It ports handleEndpointDrag.
func dragEnd(arrow *element.Element, updated []geom.Point, segments []element.FixedSegment, p plan) {
	special := [2]bool{arrow.StartIsSpecial != nil && *arrow.StartIsSpecial, arrow.EndIsSpecial != nil && *arrow.EndIsSpecial}
	all := onCanvas(arrow, arrow.Points)
	last := len(all) - 1
	all[0] = geom.Point{arrow.X + updated[0][0], arrow.Y + updated[0][1]}
	all[last] = geom.Point{arrow.X + updated[last][0], arrow.Y + updated[last][1]}
	segments = slices.Clone(segments)

	skip := func(end int) int {
		if special[end] {
			return 2
		}
		return 1
	}
	if skip(0)+1 > last || skip(1)+1 > last {
		return
	}
	// around returns the points next to an end, from the end on
	around := func(end int) []geom.Point {
		second, third := all[skip(end)], all[skip(end)+1]
		if end == 1 {
			second, third = all[last-skip(1)], all[last-skip(1)-1]
		}
		at, way := p.at[end], p.way[end]
		level := headed(second, third).horizontal()
		if end == 1 {
			level = headed(third, second).horizontal()
		}
		axis := 0 // that moves with the end
		if !level {
			axis = 1
		}
		if p.shape[end] == nil || way.horizontal() != level {
			special[end] = false
			second[axis] = at[axis]
			return []geom.Point{at, second}
		}
		special[end] = true
		away := at.Translate(way.vector().Scale(padding))
		third[axis] = away[axis]
		return []geom.Point{at, away, third}
	}
	inner := slices.Clone(all[skip(0)+1 : max(last-skip(1), skip(0)+1)])
	had := special[0]
	start := around(0)
	switch {
	case special[0] && !had:
		shift(segments, 1, 1)
	case !special[0] && had:
		shift(segments, 1, -1)
	}
	end := around(1)
	slices.Reverse(end)
	points := slices.Concat(start, inner, end)
	for i, s := range segments {
		if s.Index < 1 || s.Index >= len(points) {
			return
		}
		a, b := points[s.Index-1], points[s.Index]
		segments[i].Start = geom.Point{a[0] - p.at[0][0], a[1] - p.at[0][1]}
		segments[i].End = geom.Point{b[0] - p.at[0][0], b[1] - p.at[0][1]}
	}
	set(arrow, points, segments, &special[0], &special[1])
}
