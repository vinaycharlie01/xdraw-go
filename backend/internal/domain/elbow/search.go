package elbow

import (
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// node is a place where lines of the grid cross.
type node struct {
	total, walked   float64
	closed, visited bool
	parent          *node
	at              geom.Point
	col, row        int
}

// grid has lines along the edges of the boxes, so it isn't even.
type grid struct {
	cols, rows int
	nodes      []node
}

func newGrid(boxes []element.Bounds, start geom.Point, startWay heading, end geom.Point, endWay heading) *grid {
	var xs, ys []float64
	for _, e := range []struct {
		at  geom.Point
		way heading
	}{{start, startWay}, {end, endWay}} {
		if e.way.horizontal() {
			ys = append(ys, e.at[1])
		} else {
			xs = append(xs, e.at[0])
		}
	}
	for _, b := range boxes {
		xs, ys = append(xs, b[0], b[2]), append(ys, b[1], b[3])
	}
	slices.Sort(xs)
	slices.Sort(ys)
	xs, ys = slices.Compact(xs), slices.Compact(ys)
	g := &grid{cols: len(xs), rows: len(ys), nodes: make([]node, 0, len(xs)*len(ys))}
	for row, y := range ys {
		for col, x := range xs {
			g.nodes = append(g.nodes, node{at: geom.Point{x, y}, col: col, row: row})
		}
	}
	return g
}

func (g *grid) node(col, row int) *node {
	if col < 0 || col >= g.cols || row < 0 || row >= g.rows {
		return nil
	}
	return &g.nodes[row*g.cols+col]
}

// at returns the node at a place, or nil.
func (g *grid) at(p geom.Point) *node {
	for i := range g.nodes {
		if g.nodes[i].at == p {
			return &g.nodes[i]
		}
	}
	return nil
}

func steps(a, b geom.Point) float64 { return math.Abs(a[0]-b[0]) + math.Abs(a[1]-b[1]) }

// search is the A* algorithm. Turning costs far more than walking, and an arrow
// doesn't go back over itself or through the boxes.
func (g *grid) search(start, end *node, startWay, endWay heading, boxes []element.Bounds) []geom.Point {
	apart := steps(start.at, end.at)
	turning, guessed := jsnum.Pow(apart, 3), jsnum.Pow(apart, 2)
	open := heap{start}
	for len(open) > 0 {
		now := open.pop()
		if now.closed {
			continue
		}
		if now == end {
			return pathTo(now)
		}
		now.closed = true
		came := startWay
		if now.parent != nil {
			came = headed(now.at, now.parent.at)
		}
		for way, next := range [4]*node{g.node(now.col, now.row-1), g.node(now.col+1, now.row), g.node(now.col, now.row+1), g.node(now.col-1, now.row)} {
			way := heading(way)
			if next == nil || next.closed {
				continue
			}
			half := next.at.ScaleFrom(now.at, 0.5)
			if slices.ContainsFunc(boxes, func(b element.Bounds) bool { return within(half, b) }) {
				continue
			}
			if way == came.flip() || next == start && way == startWay || next == end && way == endWay {
				continue
			}
			walked := now.walked + steps(next.at, now.at)
			if way != came {
				walked += turning
			}
			if next.visited && walked >= next.walked {
				continue
			}
			seen := next.visited
			next.visited, next.parent, next.walked = true, now, walked
			next.total = walked + (steps(end.at, next.at) + float64(turnsLeft(next.at, end.at, way, endWay))*guessed)
			if seen {
				open.raise(slices.Index(open, next))
			} else {
				open.push(next)
			}
		}
	}
	return nil
}

func pathTo(n *node) []geom.Point {
	var path []geom.Point
	for ; n != nil; n = n.parent {
		path = append(path, n.at)
	}
	slices.Reverse(path)
	return path
}

// turnsLeft guesses how often an arrow still turns. It ports
// estimateSegmentCount.
func turnsLeft(from, to geom.Point, way, endWay heading) int {
	rest := geom.VectorFrom(to, from)
	ahead := rest.Dot(way.vector())
	straight := from[1] == to[1]
	if !way.horizontal() {
		straight = from[0] == to[0]
	}
	switch {
	case way == endWay:
		past := ahead <= 0
		if !way.horizontal() { // the React app has it the other way around here
			past = ahead >= 0
		}
		if past {
			return 4
		}
		if straight {
			return 0
		}
		return 2
	case way == endWay.flip():
		if straight {
			return 4
		}
		return 2
	case ahead > 0 && rest.Dot(endWay.vector()) > 0:
		return 1
	}
	return 3
}

// heap has the node with the lowest total first. Which one of equals comes
// first decides the route, so this does the same steps as binary-heap.ts.
type heap []*node

func (h *heap) push(n *node) {
	*h = append(*h, n)
	h.raise(len(*h) - 1)
}

// raise moves a node up to where it belongs.
func (h heap) raise(i int) {
	n := h[i]
	for i > 0 {
		parent := (i+1)>>1 - 1
		if n.total >= h[parent].total {
			break
		}
		h[i] = h[parent]
		i = parent
	}
	h[i] = n
}

func (h *heap) pop() *node {
	all := *h
	first, last := all[0], len(all)-1
	n := all[last]
	all = all[:last]
	*h = all
	if last == 0 {
		return first
	}
	i := 0
	for {
		least, total := i, n.total
		for _, child := range [2]int{(i+1)<<1 - 1, (i + 1) << 1} {
			if child < last && all[child].total < total {
				least, total = child, all[child].total
			}
		}
		if least == i {
			break
		}
		all[i] = all[least]
		i = least
	}
	all[i] = n
	return first
}
