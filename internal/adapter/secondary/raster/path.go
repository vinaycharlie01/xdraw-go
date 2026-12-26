package raster

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/image/math/f64"
)

// numbers reads the numbers at the start of s, up to the next letter.
func numbers(s string) (out []float64, rest string, err error) {
	for {
		s = strings.TrimLeft(s, " ,\n\t")
		n := 0
		for n < len(s) && (s[n] >= '0' && s[n] <= '9' || s[n] == '.' || s[n] == 'e' || s[n] == 'E' ||
			(s[n] == '-' || s[n] == '+') && (n == 0 || s[n-1] == 'e' || s[n-1] == 'E')) {
			n++
		}
		if n == 0 {
			return out, s, nil
		}
		x, err := strconv.ParseFloat(s[:n], 64)
		if err != nil {
			return nil, "", fmt.Errorf("read a number: %w", err)
		}
		out, s = append(out, x), s[n:]
	}
}

// draw follows the d of an SVG path. It knows the commands that Xdraw writes:
// M, L, C, Q and Z.
func (o *outline) draw(d string) error {
	for d = strings.TrimSpace(d); d != ""; {
		command := d[0]
		args, rest, err := numbers(d[1:])
		if err != nil {
			return err
		}
		if len(rest) == len(d) {
			return fmt.Errorf("unexpected %q in a path", d[0])
		}
		d = rest
		size := map[byte]int{'M': 2, 'L': 2, 'C': 6, 'Q': 4}[command]
		switch {
		case command == 'Z' && len(args) == 0:
			o.close()
			continue
		case strings.HasPrefix(rest, "NaN") || strings.HasPrefix(rest, "Infinity") || strings.HasPrefix(rest, "-Infinity"):
			return nil // a browser also draws a path up to its mistake
		case size == 0 || len(args) == 0 || len(args)%size != 0:
			return fmt.Errorf("unexpected %q with %d numbers in a path", command, len(args))
		}
		for ; len(args) > 0; args = args[size:] {
			switch command {
			case 'M':
				o.MoveTo(args[0], args[1])
				command = 'L' // what more pairs are
			case 'L':
				o.LineTo(args[0], args[1])
			case 'Q':
				o.QuadTo(args[0], args[1], args[2], args[3])
			case 'C':
				o.CubeTo(args[0], args[1], args[2], args[3], args[4], args[5])
			}
		}
	}
	return nil
}

// rect adds a rectangle with round corners.
func (o *outline) rect(x, y, w, h, r float64) {
	const round = 0.5522847498 // of a quarter circle as a curve
	r = max(0, min(r, w/2, h/2))
	k := r * (1 - round)
	o.MoveTo(x+r, y)
	o.LineTo(x+w-r, y)
	o.CubeTo(x+w-k, y, x+w, y+k, x+w, y+r)
	o.LineTo(x+w, y+h-r)
	o.CubeTo(x+w, y+h-k, x+w-k, y+h, x+w-r, y+h)
	o.LineTo(x+r, y+h)
	o.CubeTo(x+k, y+h, x, y+h-k, x, y+h-r)
	o.LineTo(x, y+r)
	o.CubeTo(x, y+k, x+k, y, x+r, y)
	o.close()
}

// turning is a transform attribute as a matrix.
func turning(s string) (f64.Aff3, error) {
	m := f64.Aff3{1, 0, 0, 0, 1, 0}
	for s = strings.TrimSpace(s); s != ""; s = strings.TrimSpace(s) {
		name, rest, _ := strings.Cut(s, "(")
		inside, rest, ok := strings.Cut(rest, ")")
		args, left, err := numbers(inside)
		if err != nil || !ok || left != "" {
			return m, fmt.Errorf("unexpected transform %q", s)
		}
		s = rest
		var next f64.Aff3
		switch {
		case name == "translate" && len(args) == 2:
			next = f64.Aff3{1, 0, args[0], 0, 1, args[1]}
		case name == "scale" && len(args) == 2:
			next = f64.Aff3{args[0], 0, 0, 0, args[1], 0}
		case name == "rotate" && len(args) == 3:
			next = rotation(args[0], point{args[1], args[2]})
		default:
			return m, fmt.Errorf("unexpected transform %q", name)
		}
		m = then(next, m)
	}
	return m, nil
}
