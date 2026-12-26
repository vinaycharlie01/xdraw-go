package laser

import (
	"math"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

const (
	trailSize       = 5
	trailStreamline = 0.2
	// trailFades is how long a place of the trail shows, and trailLength how many
	// of the last places do.
	trailFades  = 200 * time.Millisecond
	trailLength = 10
)

// Trail is what a pointer leaves behind for a moment. It ports EraserTrail in
// eraser/index.ts. The nil Trail is empty.
type Trail struct {
	pointer *Pointer
	begun   time.Time
	last    time.Time // when it grew
}

// NewTrail returns the trail of a pointer that is pressed at a place.
func NewTrail(at geom.Point, now time.Time) *Trail {
	o := DefaultOptions()
	o.Size, o.Streamline, o.KeepHead = trailSize, trailStreamline, true
	t := &Trail{pointer: New(o), begun: now}
	t.Add(at, now)
	return t
}

// Add makes the trail longer.
func (t *Trail) Add(at geom.Point, now time.Time) {
	t.pointer.Add(Point{at[0], at[1], t.since(now)})
	t.last = now
}

// since is the time of a place, in milliseconds. It is kept where a stroke
// keeps the pressure of the pen, as in the original.
func (t *Trail) since(now time.Time) float64 {
	return float64(now.Sub(t.begun)) / float64(time.Millisecond)
}

// Fading tells whether the trail looks different a moment later.
func (t *Trail) Fading(now time.Time) bool { return t != nil && now.Sub(t.last) < trailFades }

// Outline is the outline of what still shows. A trail looks as wide at any
// zoom, but for its head.
func (t *Trail) Outline(now time.Time, zoom float64) []geom.Point {
	if t == nil {
		return nil
	}
	ms := t.since(now)
	t.pointer.Options.SizeMapping = func(d SizeDetails) float64 {
		young := max(0, 1-(ms-d.Pressure)/(float64(trailFades)/float64(time.Millisecond)))
		near := float64(trailLength-min(trailLength, d.TotalLength-d.Index)) / trailLength
		return min(easeOut(near), easeOut(young)) / zoom
	}
	outline := t.pointer.Outline()
	out := make([]geom.Point, len(outline))
	for i, p := range outline {
		out[i] = geom.Point{p[0], p[1]}
	}
	return out
}

func easeOut(k float64) float64 { return 1 - math.Pow(1-k, 4) }
