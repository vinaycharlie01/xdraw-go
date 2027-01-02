package editor

import (
	"maps"
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// simplifyLasso is how far, in pixels, a point may stray from the path before
// it is kept. It is divided by the zoom, as in the React app.
const simplifyLasso = 5

// Lasso is the path being drawn to select, in scene coordinates, or nil.
func (e *Editor) Lasso() []geom.Point { return e.lasso }

// Prefer activates a tool and, for selection or lasso, remembers it as the one
// that V and 1 give.
func (e *Editor) Prefer(t tool.Type) {
	e.finishLine(false)
	next := e.tools.Activate(t)
	if t == tool.Selection || t == tool.Lasso {
		next.Preferred = t
	}
	e.use(next)
}

// lassoing selects by drawing around elements.
func (e *Editor) lassoing(from geom.Point, m Modifiers) gesture {
	kept := map[string]bool{}
	if m.Shift {
		kept = e.now.selected
	} else {
		e.selectOnly(nil)
	}
	e.lasso = []geom.Point{from}
	e.revision++
	apply := func(path []geom.Point, m Modifiers) {
		ids := e.lassoed(path)
		if m.Shift {
			maps.Copy(ids, kept)
			ids = e.finishSelection(ids)
		}
		e.selectOnly(e.grouped(ids))
	}
	return gesture{
		move: func(at geom.Point, m Modifiers) {
			p := e.view.Scene(at)
			if last := e.lasso[len(e.lasso)-1]; last == p {
				return
			}
			e.lasso = append(e.lasso, p)
			e.revision++
			apply(e.lasso, m)
		},
		up: func(at geom.Point, m Modifiers) {
			p := e.view.Scene(at)
			if last := e.lasso[len(e.lasso)-1]; last != p {
				e.lasso = append(e.lasso, p)
				apply(e.lasso, m)
			}
			e.lasso = nil
			e.revision++
			e.capture()
		},
	}
}

// lassoed returns what a path selects. It ports getLassoSelectedElementIds.
func (e *Editor) lassoed(path []geom.Point) map[string]bool {
	ids := map[string]bool{}
	if len(path) < 2 {
		return ids
	}
	simplified := geom.Simplify(path, simplifyLasso/e.view.Zoom)
	if len(simplified) < 2 {
		return ids
	}
	poly := geom.NewPolygon(simplified...)
	around := lassoBounds(path)
	contain := element.Bounds{around[0] - geom.Precision, around[1] - geom.Precision, around[2] + geom.Precision, around[3] + geom.Precision}
	m := e.byID()
	for _, el := range e.now.elements {
		if el.Locked || el.ContainerID != nil {
			continue
		}
		bounds := m.VisibleBounds(el)
		clip := frameClip(m, el, bounds)
		seen := clipTo(bounds, clip)
		if !around.Overlaps(seen) {
			continue
		}
		if !e.touching && !holds(contain, seen) {
			continue
		}
		segs := selectionSegments(m, el, clip)
		inside := enclosed(poly, segs, seen, e.touching)
		switch {
		case !e.touching && inside && !crossesLasso(path, m, el, clip):
			ids[el.ID] = true
		case e.touching && inside:
			ids[el.ID] = true
		case e.touching && crossesLasso(path, m, el, clip):
			ids[el.ID] = true
		}
	}
	return e.finishSelection(ids)
}

func lassoBounds(path []geom.Point) element.Bounds {
	b := element.Bounds{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range path {
		b = element.Bounds{min(b[0], p[0]), min(b[1], p[1]), max(b[2], p[0]), max(b[3], p[1])}
	}
	return b
}

func holds(outer, inner element.Bounds) bool {
	return outer[0] <= inner[0] && outer[1] <= inner[1] && inner[2] <= outer[2] && inner[3] <= outer[3]
}

func clipTo(b element.Bounds, clip *element.Bounds) element.Bounds {
	if clip == nil {
		return b
	}
	return b.Intersect(*clip)
}

func frameClip(m element.Map, el *element.Element, bounds element.Bounds) *element.Bounds {
	frame := m.ContainingFrame(el)
	if frame == nil || !m.IsFrameClippable(el) {
		return nil
	}
	fb := m.Bounds(frame)
	if holds(fb, bounds) {
		return nil
	}
	if m.Bounds(el).Overlaps(fb) {
		return &fb
	}
	return nil
}

func selectionSegments(m element.Map, el *element.Element, clip *element.Bounds) []geom.Segment {
	segs := worldSegments(m, el)
	if text := m.BoundText(el); text != nil {
		segs = append(segs, worldSegments(m, text)...)
	}
	if clip != nil {
		return clipSegments(segs, *clip)
	}
	return segs
}

func worldSegments(m element.Map, el *element.Element) []geom.Segment {
	s := outline(m, el)
	pts := s.polygon()
	if s.angle != 0 {
		for i := range pts {
			pts[i] = pts[i].Rotate(s.center, s.angle)
		}
	}
	if len(pts) < 2 {
		return nil
	}
	segs := make([]geom.Segment, 0, len(pts)-1)
	for i := 1; i < len(pts); i++ {
		segs = append(segs, geom.Segment{pts[i-1], pts[i]})
	}
	return segs
}

func enclosed(poly geom.Polygon, segs []geom.Segment, bounds element.Bounds, touching bool) bool {
	inside := func(p geom.Point) bool {
		return poly.IncludesNonZero(p) || !touching && onPolygon(p, poly)
	}
	if len(segs) == 0 {
		corners := []geom.Point{{bounds[0], bounds[1]}, {bounds[2], bounds[1]}, {bounds[2], bounds[3]}, {bounds[0], bounds[3]}}
		return pointsIn(corners, inside, touching)
	}
	var pts []geom.Point
	for _, s := range segs {
		pts = append(pts, s[0], s[1])
	}
	return pointsIn(pts, inside, touching)
}

func pointsIn(pts []geom.Point, inside func(geom.Point) bool, touching bool) bool {
	if touching {
		for _, p := range pts {
			if inside(p) {
				return true
			}
		}
		return false
	}
	for _, p := range pts {
		if !inside(p) {
			return false
		}
	}
	return len(pts) > 0
}

func onPolygon(p geom.Point, poly geom.Polygon) bool {
	for i := 1; i < len(poly); i++ {
		if (geom.Segment{poly[i-1], poly[i]}).Contains(p, geom.Precision) {
			return true
		}
	}
	return false
}

func crossesLasso(path []geom.Point, m element.Map, el *element.Element, clip *element.Bounds) bool {
	if len(path) < 2 {
		return false
	}
	edges := make([]geom.Segment, 0, len(path))
	for i := 1; i < len(path); i++ {
		edges = append(edges, geom.Segment{path[i-1], path[i]})
	}
	edges = append(edges, geom.Segment{path[len(path)-1], path[0]})
	hits := func(target *element.Element, edge geom.Segment) bool {
		found := m.Crossings(target, edge, 0)
		if clip == nil {
			return len(found) > 0
		}
		for _, p := range found {
			if insideBounds(p, *clip) {
				return true
			}
		}
		return false
	}
	text := m.BoundText(el)
	for _, edge := range edges {
		if hits(el, edge) || text != nil && hits(text, edge) {
			return true
		}
	}
	return false
}

func insideBounds(p geom.Point, b element.Bounds) bool {
	return p[0] >= b[0] && p[0] <= b[2] && p[1] >= b[1] && p[1] <= b[3]
}

// clipSegments keeps the part of each segment that lies in b (Liang–Barsky).
func clipSegments(segs []geom.Segment, b element.Bounds) []geom.Segment {
	var out []geom.Segment
	for _, s := range segs {
		if c, ok := clipSegment(s, b); ok {
			out = append(out, c)
		}
	}
	return out
}

func clipSegment(s geom.Segment, b element.Bounds) (geom.Segment, bool) {
	dx, dy := s[1][0]-s[0][0], s[1][1]-s[0][1]
	t0, t1 := 0.0, 1.0
	for _, pq := range [][2]float64{
		{-dx, s[0][0] - b[0]},
		{dx, b[2] - s[0][0]},
		{-dy, s[0][1] - b[1]},
		{dy, b[3] - s[0][1]},
	} {
		p, q := pq[0], pq[1]
		if p == 0 {
			if q < 0 {
				return geom.Segment{}, false
			}
			continue
		}
		t := q / p
		if p < 0 {
			if t > t1 {
				return geom.Segment{}, false
			}
			t0 = max(t0, t)
		} else {
			if t < t0 {
				return geom.Segment{}, false
			}
			t1 = min(t1, t)
		}
	}
	return geom.Segment{
		{s[0][0] + t0*dx, s[0][1] + t0*dy},
		{s[0][0] + t1*dx, s[0][1] + t1*dy},
	}, true
}

// finishSelection drops what a selected frame holds, and takes a group as a
// whole: all of it, or one member if a box may touch.
func (e *Editor) finishSelection(ids map[string]bool) map[string]bool {
	for _, el := range e.now.elements {
		if el.FrameID != nil && ids[*el.FrameID] {
			delete(ids, el.ID)
		}
	}
	counts := func(el *element.Element) bool { return !el.Locked && el.ContainerID == nil }
	whole := map[string]bool{}
	for _, el := range e.now.elements {
		n := len(el.GroupIDs)
		if n == 0 || !counts(el) {
			continue
		}
		name := el.GroupIDs[n-1]
		if was, ok := whole[name]; !ok {
			whole[name] = ids[el.ID]
		} else if e.touching {
			whole[name] = was || ids[el.ID]
		} else {
			whole[name] = was && ids[el.ID]
		}
	}
	for _, el := range e.now.elements {
		if n := len(el.GroupIDs); n > 0 && counts(el) {
			if whole[el.GroupIDs[n-1]] {
				ids[el.ID] = true
			} else {
				delete(ids, el.ID)
			}
		}
	}
	return ids
}
