package element

import (
	"math"
	"strconv"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// StickyShadowOffset is how far a sticky note's shadow is moved right and
// down.
const StickyShadowOffset = 3

// QuadTo is a step of a sticky note's outline: a straight line to Point, or a
// quadratic curve when Curved.
type QuadTo struct {
	Control, Point geom.Point
	Curved         bool
}

// smallRandom is a tiny seeded generator for things that need a few random
// numbers. Unlike jsnum.Random it works with the seed 0.
func smallRandom(seed uint32) func() float64 {
	return func() float64 {
		seed += 0x6d2b79f5
		n := seed
		n = (n ^ n>>15) * (n | 1)
		n ^= n + (n^n>>7)*(n|61)
		return float64(n^n>>14) / (1 << 32)
	}
}

// StickyCornerRadius is the corner radius of a sticky note.
func (e *Element) StickyCornerRadius() float64 {
	if e.Roundness == nil {
		return 0
	}
	return min(min(e.Width, e.Height)*0.04, 16)
}

// stickyCorners are the note's corners, a bit off when it is sketchy.
func (e *Element) stickyCorners(offset float64, seed uint32) [4]geom.Point {
	level := int(geom.Clamp(jsnum.Round(e.Roughness), 0, 2))
	amount := min([3]float64{0, 1.5, 8}[level], min(e.Width, e.Height)*0.012)
	corners := Bounds{offset, offset, offset + e.Width, offset + e.Height}.corners()
	if amount == 0 || math.IsNaN(amount) {
		return corners
	}
	random := smallRandom(seed)
	for i := range corners {
		for axis := range 2 {
			corners[i][axis] += (random()*2 - 1) * amount
		}
	}
	return corners
}

// towards goes a distance from one point to another, at most all the way.
func towards(from, to geom.Point, distance float64) geom.Point {
	d := geom.VectorFrom(to, from)
	length := jsnum.Hypot(d[0], d[1])
	if length == 0 {
		return from
	}
	return from.Translate(d.Scale(min(distance/length, 1)))
}

// StickyOutline is the closed outline of a sticky note, or of its shadow: the
// start and the steps from there.
func (e *Element) StickyOutline(shadow bool) (start geom.Point, steps []QuadTo) {
	seed := uint32(jsnum.ToInt32(e.Seed)) //nolint:gosec // wraps as in JavaScript
	corners := e.stickyCorners(0, seed)
	if shadow {
		corners = e.stickyCorners(StickyShadowOffset, uint32(jsnum.ToInt32(e.Seed+1))) //nolint:gosec // as above
	}
	radius := e.StickyCornerRadius()
	lifted := -1
	if e.Roughness == Cartoonist {
		lifted = int(smallRandom(seed)() * 4)
	}
	if radius == 0 && lifted < 0 {
		for _, c := range corners[1:] {
			steps = append(steps, QuadTo{Point: c})
		}
		return corners[0], steps
	}
	corner := func(i int) []QuadTo {
		p, prev, next := corners[i], corners[(i+3)%4], corners[(i+1)%4]
		r := min(radius, geom.Distance(prev, p)/2, geom.Distance(next, p)/2)
		if i != lifted {
			return []QuadTo{
				{Point: towards(p, prev, r)},
				{Control: p, Point: towards(p, next, r), Curved: true},
			}
		}
		size := min(e.Width, e.Height)
		reach, lift := min(size*0.18, 40), min(size*0.02, 5)
		if shadow {
			lift *= 0.5
		}
		tip := geom.Point{p[0] + lift, p[1] + lift}
		if i == 1 || i == 2 {
			tip[0] = p[0] - lift
		}
		if i >= 2 {
			tip[1] = p[1] - lift
		}
		from, to := towards(p, prev, reach), towards(p, next, reach)
		return []QuadTo{
			{Point: from},
			{Control: towards(p, prev, reach/2), Point: towards(tip, from, r), Curved: true},
			{Control: tip, Point: towards(tip, to, r), Curved: true},
			{Control: towards(p, next, reach/2), Point: to, Curved: true},
		}
	}
	first := corner(0)
	for i := 1; i <= 4; i++ {
		steps = append(steps, corner(i%4)...)
	}
	return first[len(first)-1].Point, steps
}

const (
	stickyMinSize       = 75
	stickyPadding       = 16
	stickyDateBaseline  = 14
	stickyWidthWithYear = 80
)

// StickyFooter is the date at the bottom right of a sticky note.
type StickyFooter struct {
	Text string
	At   geom.Point // the end of the baseline, from the note's corner
}

// StickyFooter returns the note's date in now's time zone, with the year if it
// is another one than now's. ok is false when the note is too small or its age
// is unknown.
func (e *Element) StickyFooter(now time.Time) (f StickyFooter, ok bool) {
	if e.Width < stickyMinSize || e.Height < stickyMinSize || e.Created == nil || math.Abs(*e.Created) > 8.64e15 {
		return f, false
	}
	created := time.UnixMilli(int64(*e.Created)).In(now.Location())
	f.Text = strconv.Itoa(created.Day()) + " " + created.Month().String()[:3]
	if e.Width-2*stickyPadding >= stickyWidthWithYear && created.Year() != now.Year() {
		f.Text += " " + strconv.Itoa(created.Year())
	}
	f.At = geom.Point{e.Width - stickyPadding, e.Height - stickyDateBaseline}
	return f, true
}
