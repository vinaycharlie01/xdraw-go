package raster

import (
	"image"
	"math"
	"slices"

	"golang.org/x/image/math/f64"
)

const (
	// sublines is how many lines are looked at per row of pixels. Across a row
	// what is covered is exact.
	sublines = 8
	// bandRows is how many rows are done at once, to keep little in memory.
	bandRows = 32
	// flatness is how far, in pixels, a flattened curve may be off.
	flatness = 0.1
	// maxPieces is how many lines a curve becomes at most.
	maxPieces = 64
)

type point struct{ x, y float64 }

func apply(m f64.Aff3, p point) point {
	return point{m[0]*p.x + m[1]*p.y + m[2], m[3]*p.x + m[4]*p.y + m[5]}
}

// then returns what does inner first and outer after it.
func then(inner, outer f64.Aff3) f64.Aff3 {
	return f64.Aff3{
		outer[0]*inner[0] + outer[1]*inner[3], outer[0]*inner[1] + outer[1]*inner[4], outer[0]*inner[2] + outer[1]*inner[5] + outer[2],
		outer[3]*inner[0] + outer[4]*inner[3], outer[3]*inner[1] + outer[4]*inner[4], outer[3]*inner[2] + outer[4]*inner[5] + outer[5],
	}
}

// scaleOf is how much a transformation enlarges.
func scaleOf(m f64.Aff3) float64 { return math.Sqrt(math.Abs(m[0]*m[4] - m[1]*m[3])) }

// contour is a line of points, which may end where it starts.
type contour struct {
	points []point
	closed bool
}

// outline collects contours in pixels. It implements text.Pen.
type outline struct {
	to       f64.Aff3
	contours []contour
	at       point // before the transformation
}

func (o *outline) add(p point) {
	if len(o.contours) == 0 || o.contours[len(o.contours)-1].closed {
		o.contours = append(o.contours, contour{points: []point{apply(o.to, o.at)}})
	}
	c := &o.contours[len(o.contours)-1]
	c.points = append(c.points, apply(o.to, p))
}

func (o *outline) MoveTo(x, y float64) {
	o.at = point{x, y}
	o.contours = append(o.contours, contour{points: []point{apply(o.to, o.at)}})
}

func (o *outline) LineTo(x, y float64) {
	o.add(point{x, y})
	o.at = point{x, y}
}

func (o *outline) QuadTo(cx, cy, x, y float64) {
	a := o.at
	o.CubeTo(a.x+(cx-a.x)*2/3, a.y+(cy-a.y)*2/3, x+(cx-x)*2/3, y+(cy-y)*2/3, x, y)
}

func (o *outline) CubeTo(ax, ay, bx, by, x, y float64) {
	p, scale := o.at, scaleOf(o.to)
	bend := max(math.Hypot(p.x-2*ax+bx, p.y-2*ay+by), math.Hypot(ax-2*bx+x, ay-2*by+y)) * scale
	pieces := math.Ceil(math.Sqrt(bend * 0.75 / flatness))
	if !(pieces <= maxPieces) {
		pieces = maxPieces
	}
	for i := 1.0; i < pieces; i++ {
		t := i / pieces
		s := 1 - t
		k0, k1, k2, k3 := s*s*s, 3*s*s*t, 3*s*t*t, t*t*t
		o.add(point{k0*p.x + k1*ax + k2*bx + k3*x, k0*p.y + k1*ay + k2*by + k3*y})
	}
	o.LineTo(x, y)
}

func (o *outline) close() {
	if n := len(o.contours); n > 0 && !o.contours[n-1].closed {
		o.contours[n-1].closed = true
		o.at = o.back(o.contours[n-1].points[0])
	}
}

// back undoes the transformation.
func (o *outline) back(p point) point {
	m := o.to
	d := m[0]*m[4] - m[1]*m[3]
	if d == 0 {
		return point{}
	}
	x, y := p.x-m[2], p.y-m[5]
	return point{(m[4]*x - m[1]*y) / d, (m[0]*y - m[3]*x) / d}
}

// stroked is the area of a pen with a round tip that goes along the contours.
func stroked(contours []contour, width float64) []contour {
	r := width / 2
	// a tip of so many corners that it is as round as curves are
	corners := int(math.Ceil(math.Pi / math.Acos(1-min(flatness/max(r, flatness), 1))))
	corners = min(max(corners, 8), 4*maxPieces)
	tip := make([]point, corners)
	for i := range tip {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(corners))
		tip[i] = point{r * cos, r * sin}
	}
	var out []contour
	dot := func(p point) {
		c := contour{points: make([]point, corners)}
		for i, t := range tip {
			c.points[i] = point{p.x + t.x, p.y + t.y}
		}
		out = append(out, c)
	}
	for _, c := range contours {
		points := c.points
		if c.closed {
			points = append(slices.Clone(points), points[0])
		}
		dot(points[0])
		for i, b := range points[1:] {
			a := points[i]
			length := math.Hypot(b.x-a.x, b.y-a.y)
			if !(length > 0) {
				continue
			}
			n := point{(b.y - a.y) / length * r, (a.x - b.x) / length * r}
			// it goes around the same way as the tip, for both to add up
			out = append(out, contour{points: []point{{a.x + n.x, a.y + n.y}, {b.x + n.x, b.y + n.y}, {b.x - n.x, b.y - n.y}, {a.x - n.x, a.y - n.y}}})
			dot(b)
		}
	}
	return out
}

// dashed cuts contours into dashes and gaps.
func dashed(contours []contour, lengths []float64, offset float64) []contour {
	total := 0.0
	for _, l := range lengths {
		total += l
	}
	if !(total > flatness) || slices.ContainsFunc(lengths, func(l float64) bool { return l < 0 }) {
		return contours
	}
	if len(lengths)%2 == 1 {
		lengths = append(slices.Clone(lengths), lengths...)
		total *= 2
	}
	start, skip := 0, math.Mod(math.Mod(offset, total)+total, total)
	for skip >= lengths[start] {
		skip -= lengths[start]
		start = (start + 1) % len(lengths)
	}
	var out []contour
	for _, c := range contours {
		points := c.points
		if c.closed {
			points = append(slices.Clone(points), points[0])
		}
		n, left := start, lengths[start]-skip
		dash := []point{points[0]}
		flush := func() {
			if n%2 == 0 && len(dash) > 0 {
				out = append(out, contour{points: dash})
			}
		}
		for i, b := range points[1:] {
			a := points[i]
			length := math.Hypot(b.x-a.x, b.y-a.y)
			if !(length <= math.MaxInt32) {
				continue
			}
			done := 0.0
			for length-done > left {
				done += left
				p := point{a.x + (b.x-a.x)*done/length, a.y + (b.y-a.y)*done/length}
				dash = append(dash, p)
				flush()
				n = (n + 1) % len(lengths)
				left, dash = lengths[n], []point{p}
			}
			left -= length - done
			dash = append(dash, b)
		}
		flush()
	}
	return out
}

// edge is a side of an area, downwards.
type edge struct {
	top, bottom, x, slope float64 // x is at the top
	way                   int     // 1 if it went down, -1 if up
}

// coverage calls row for the rows of pixels in bounds that an area touches,
// with how much of each pixel from left on is covered, from 0 to 1.
func coverage(contours []contour, evenOdd bool, bounds image.Rectangle, row func(y, left int, covered []float32)) {
	var edges []edge
	for _, c := range contours {
		for i, b := range c.points {
			a := c.points[(i+len(c.points)-1)%len(c.points)]
			e := edge{top: a.y, bottom: b.y, x: a.x, way: 1}
			if a.y > b.y {
				e = edge{top: b.y, bottom: a.y, x: b.x, way: -1}
			}
			if !(e.top < e.bottom && e.bottom > float64(bounds.Min.Y) && e.top < float64(bounds.Max.Y)) || math.IsNaN(a.x+b.x) || math.IsInf(a.x+b.x+a.y+b.y, 0) {
				continue
			}
			e.slope = (b.x - a.x) / (b.y - a.y)
			edges = append(edges, e)
		}
	}
	slices.SortFunc(edges, func(a, b edge) int {
		if a.top < b.top {
			return -1
		}
		if a.top > b.top {
			return 1
		}
		return 0
	})
	if len(edges) == 0 {
		return
	}
	type crossing struct {
		x   float64
		way int
	}
	var lines [bandRows * sublines][]crossing
	covered := make([]float32, bounds.Dx()+1)
	first := max(bounds.Min.Y, int(math.Floor(edges[0].top)))
	for y0 := first; y0 < bounds.Max.Y && len(edges) > 0; y0 += bandRows {
		y1 := min(y0+bandRows, bounds.Max.Y)
		for i := range lines {
			lines[i] = lines[i][:0]
		}
		kept := edges[:0]
		for i, e := range edges {
			if e.top >= float64(y1) {
				kept = append(kept, edges[i:]...)
				break
			}
			from := max(0, int(math.Ceil((e.top-float64(y0))*sublines-0.5)))
			to := min((y1-y0)*sublines, int(math.Ceil((min(e.bottom, float64(y1))-float64(y0))*sublines-0.5)))
			for n := from; n < to; n++ {
				at := float64(y0) + (float64(n)+0.5)/sublines
				lines[n] = append(lines[n], crossing{e.x + (at-e.top)*e.slope, e.way})
			}
			if e.bottom > float64(y1) {
				kept = append(kept, e)
			}
		}
		edges = kept
		for y := y0; y < y1; y++ {
			left, right := bounds.Dx(), 0
			for n := (y - y0) * sublines; n < (y-y0+1)*sublines; n++ {
				line := lines[n]
				slices.SortFunc(line, func(a, b crossing) int {
					if a.x < b.x {
						return -1
					}
					if a.x > b.x {
						return 1
					}
					return 0
				})
				winding := 0
				for i, c := range line {
					winding += c.way
					inside := winding != 0
					if evenOdd {
						inside = i%2 == 0
					}
					if !inside || i+1 == len(line) {
						continue
					}
					a := max(c.x-float64(bounds.Min.X), 0)
					b := min(line[i+1].x-float64(bounds.Min.X), float64(bounds.Dx()))
					if a >= b {
						continue
					}
					cover(covered, a, b)
					left, right = min(left, int(a)), max(right, int(math.Ceil(b)))
				}
			}
			if left < right {
				row(y, bounds.Min.X+left, covered[left:right])
				clear(covered[left:right])
			}
		}
	}
}

// cover adds what is from a to b on a subline.
func cover(covered []float32, a, b float64) {
	const share = 1.0 / sublines
	i, j := int(a), int(b)
	if i == j {
		covered[i] += float32((b - a) * share)
		return
	}
	covered[i] += float32((float64(i+1) - a) * share)
	for k := i + 1; k < j; k++ {
		covered[k] += share
	}
	if b > float64(j) {
		covered[j] += float32((b - float64(j)) * share)
	}
}
