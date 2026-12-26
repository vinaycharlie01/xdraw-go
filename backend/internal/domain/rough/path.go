package rough

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// ErrPath is returned for malformed SVG path data.
var ErrPath = errors.New("malformed path data")

// segment is a path command and its parameters.
type segment struct {
	key  byte
	data []float64
}

var (
	afterMinus = regexp.MustCompile(`-\s`)
	pathNumber = regexp.MustCompile(`^(?:[-+]?[0-9]+(?:\.[0-9]*)?|[-+]?\.[0-9]+)(?:[eE][-+]?[0-9]+)?`)
)

var paramCount = map[byte]int{'A': 7, 'C': 6, 'H': 1, 'L': 2, 'M': 2, 'Q': 4, 'S': 4, 'T': 2, 'V': 1, 'Z': 0}

func upper(c byte) byte { return c &^ 0x20 }

type token struct {
	command byte // 0 for a number
	number  float64
}

func tokenize(d string) ([]token, error) {
	var out []token
	for d != "" {
		if strings.IndexByte(" \t\r\n,", d[0]) >= 0 {
			d = d[1:]
			continue
		}
		if _, ok := paramCount[upper(d[0])]; ok && d[0] >= 'A' {
			out = append(out, token{command: d[0]})
			d = d[1:]
			continue
		}
		text := pathNumber.FindString(d)
		if text == "" {
			return nil, fmt.Errorf("%w: unexpected %q", ErrPath, d[0])
		}
		// Out of range is ±Inf or 0, as in JavaScript.
		v, err := strconv.ParseFloat(text, 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return nil, fmt.Errorf("%w: %w", ErrPath, err)
		}
		out = append(out, token{number: v})
		d = d[len(text):]
	}
	return out, nil
}

func parsePath(d string) ([]segment, error) {
	tokens, err := tokenize(d)
	if err != nil || len(tokens) == 0 {
		return nil, err
	}
	// A path that does not start with a move starts at the origin. Like the
	// original this prefixes the text, so a leading number joins the zero.
	if upper(tokens[0].command) != 'M' {
		return parsePath("M0,0" + d)
	}
	var out []segment
	var mode byte
	for i := 0; i < len(tokens); {
		if tokens[i].command != 0 {
			mode = tokens[i].command
			i++
		} else if upper(mode) == 'Z' {
			return nil, fmt.Errorf("%w: number after %c", ErrPath, mode)
		}
		n := paramCount[upper(mode)]
		if i+n > len(tokens) {
			return nil, fmt.Errorf("%w: ended short", ErrPath)
		}
		s := segment{key: mode, data: make([]float64, n)}
		for k := range n {
			if tokens[i+k].command != 0 {
				return nil, fmt.Errorf("%w: %c needs %d numbers", ErrPath, mode, n)
			}
			s.data[k] = tokens[i+k].number
		}
		out = append(out, s)
		i += n
		// Further pairs after a move are lines.
		switch mode {
		case 'M':
			mode = 'L'
		case 'm':
			mode = 'l'
		}
	}
	return out, nil
}

// absolutize turns relative commands into absolute ones.
func absolutize(segments []segment) []segment {
	out := make([]segment, 0, len(segments))
	var cx, cy, subX, subY float64
	for _, s := range segments {
		key := upper(s.key)
		d := append([]float64(nil), s.data...)
		if s.key != key {
			switch key {
			case 'H':
				d[0] += cx
			case 'V':
				d[0] += cy
			case 'A':
				d[5] += cx
				d[6] += cy
			default:
				for i := range d {
					if i%2 == 0 {
						d[i] += cx
					} else {
						d[i] += cy
					}
				}
			}
		}
		switch key {
		case 'H':
			cx = d[0]
		case 'V':
			cy = d[0]
		case 'Z':
			cx, cy = subX, subY
		default:
			cx, cy = d[len(d)-2], d[len(d)-1]
			if key == 'M' {
				subX, subY = cx, cy
			}
		}
		out = append(out, segment{key, d})
	}
	return out
}

// normalize reduces absolute commands to M, L, C and Z.
func normalize(segments []segment) []segment {
	out := make([]segment, 0, len(segments))
	var cx, cy, subX, subY float64
	var lcx, lcy float64 // the last control point
	var last byte
	emit := func(key byte, data ...float64) { out = append(out, segment{key, data}) }
	quadratic := func(x1, y1, x, y float64) {
		emit('C', cx+2*(x1-cx)/3, cy+2*(y1-cy)/3, x+2*(x1-x)/3, y+2*(y1-y)/3, x, y)
		lcx, lcy, cx, cy = x1, y1, x, y
	}
	// reflected mirrors the last control point if the last command had one.
	reflected := func(a, b byte) (float64, float64) {
		if last == a || last == b {
			return cx + (cx - lcx), cy + (cy - lcy)
		}
		return cx, cy
	}
	for _, s := range segments {
		d := s.data
		switch s.key {
		case 'M':
			emit('M', d...)
			cx, cy = d[0], d[1]
			subX, subY = cx, cy
		case 'C':
			emit('C', d...)
			lcx, lcy, cx, cy = d[2], d[3], d[4], d[5]
		case 'L':
			emit('L', d...)
			cx, cy = d[0], d[1]
		case 'H':
			cx = d[0]
			emit('L', cx, cy)
		case 'V':
			cy = d[0]
			emit('L', cx, cy)
		case 'S':
			x1, y1 := reflected('C', 'S')
			emit('C', x1, y1, d[0], d[1], d[2], d[3])
			lcx, lcy, cx, cy = d[0], d[1], d[2], d[3]
		case 'T':
			x1, y1 := reflected('Q', 'T')
			quadratic(x1, y1, d[0], d[1])
		case 'Q':
			quadratic(d[0], d[1], d[2], d[3])
		case 'A':
			r1, r2, x, y := math.Abs(d[0]), math.Abs(d[1]), d[5], d[6]
			if r1 == 0 || r2 == 0 {
				emit('C', cx, cy, x, y, x, y)
			} else if cx != x || cy != y {
				for _, c := range arcToCubics(cx, cy, x, y, r1, r2, d[2], d[3], d[4]) {
					emit('C', c[:]...)
				}
			}
			cx, cy = x, y
		case 'Z':
			emit('Z')
			cx, cy = subX, subY
		}
		last = s.key
	}
	return out
}

// turn rotates a point around the origin.
func turn(x, y, sin, cos float64) (float64, float64) {
	return float64(x*cos) - float64(y*sin), float64(x*sin) + float64(y*cos)
}

func arcToCubics(x1, y1, x2, y2, r1, r2, angle, largeArc, sweep float64) [][6]float64 {
	rad := math.Pi * angle / 180
	sin, cos := jsnum.Sin(-rad), jsnum.Cos(-rad)
	x1, y1 = turn(x1, y1, sin, cos)
	x2, y2 = turn(x2, y2, sin, cos)

	x, y := (x1-x2)/2, (y1-y2)/2
	h := float64(x*x)/float64(r1*r1) + float64(y*y)/float64(r2*r2)
	if h > 1 {
		h = math.Sqrt(h)
		r1, r2 = h*r1, h*r2
	}
	r1sq, r2sq := float64(r1*r1), float64(r2*r2)
	left := float64(r1sq*r2sq) - float64(r1sq*y*y) - float64(r2sq*x*x)
	right := float64(r1sq*y*y) + float64(r2sq*x*x)
	k := math.Sqrt(math.Abs(left / right))
	if largeArc == sweep {
		k = -k
	}
	cx := k*r1*y/r2 + (x1+x2)/2
	cy := k*-r2*x/r1 + (y1+y2)/2

	angleAt := func(px, py float64) float64 {
		f := jsnum.Asin(jsnum.Fixed((py-cy)/r2, 9))
		if px < cx {
			f = math.Pi - f
		}
		if f < 0 {
			f = math.Pi*2 + f
		}
		return f
	}
	f1, f2 := angleAt(x1, y1), angleAt(x2, y2)
	if sweep != 0 && f1 > f2 {
		f1 -= math.Pi * 2
	}
	if sweep == 0 && f2 > f1 {
		f2 -= math.Pi * 2
	}

	points := arcPoints(nil, x1, y1, x2, y2, f1, f2, cx, cy, r1, r2, sweep != 0)
	sin, cos = jsnum.Sin(rad), jsnum.Cos(rad)
	out := make([][6]float64, len(points)/3)
	for i, p := range points {
		px, py := turn(p[0], p[1], sin, cos)
		out[i/3][i%3*2], out[i/3][i%3*2+1] = px, py
	}
	return out
}

// arcPoints appends the control points and ends of cubics that each cover up
// to 120° of the arc.
func arcPoints(out []Point, x1, y1, x2, y2, f1, f2, cx, cy, r1, r2 float64, sweep bool) []Point {
	limit := pi * 120 / 180
	endX, endY, end := x2, y2, f2
	split := math.Abs(f2-f1) > limit
	if split {
		if sweep && f2 > f1 {
			f2 = f1 + limit
		} else {
			f2 = f1 - limit
		}
		x2 = cx + float64(r1*jsnum.Cos(f2))
		y2 = cy + float64(r2*jsnum.Sin(f2))
	}
	t := jsnum.Tan((f2 - f1) / 4)
	hx, hy := 4.0/3*r1*t, 4.0/3*r2*t
	m2 := Point{x1 + float64(hx*jsnum.Sin(f1)), y1 - float64(hy*jsnum.Cos(f1))}
	m3 := Point{x2 + float64(hx*jsnum.Sin(f2)), y2 - float64(hy*jsnum.Cos(f2))}
	out = append(out, Point{2*x1 - m2[0], 2*y1 - m2[1]}, m3, Point{x2, y2})
	if split {
		out = arcPoints(out, x2, y2, endX, endY, f2, end, cx, cy, r1, r2, sweep)
	}
	return out
}
