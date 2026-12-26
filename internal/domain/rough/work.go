package rough

import (
	"errors"
	"math"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// ErrTooMuch is returned for what would take more lines than anyone wants to
// see, and more time and memory than there is. The sizes in a file are
// anybody's: a file of 200 bytes can ask for billions of lines.
var ErrTooMuch = errors.New("it takes too many lines to draw; make it smaller or fill it with a solid color")

// ShapeWork is what one shape may take. A hachure across 500,000 pixels does.
const ShapeWork = 3_000_000

// What takes longer than to look at a line of pixels, or more memory.
const (
	lineCost    = 4
	ellipseCost = 16 // of a point on an ellipse: outline and fill, each twice
	pointCost   = 10 // of a point on a curve
)

// Work limits how much is drawn. It counts steps: a line of pixels that is
// looked at, and more for what is drawn.
type Work struct {
	left  int
	whole *Work
}

// NewWork allows this many steps, which also count for the whole if there is
// one.
func NewWork(steps int, whole *Work) *Work { return &Work{left: steps, whole: whole} }

// TooMuch reports whether more was asked for than is allowed.
func (w *Work) TooMuch() bool { return w != nil && (w.left < 0 || w.whole.TooMuch()) }

// take reports whether so many more steps are allowed.
func (w *Work) take(steps float64) bool {
	for at := w; at != nil; at = at.whole {
		if !(steps <= float64(at.left)) { // also for what is no number
			at.left = -1
		} else {
			at.left -= int(math.Ceil(steps))
		}
	}
	return !w.TooMuch()
}

// room is how many steps are left.
func (w *Work) room() int {
	left := w.left
	for at := w.whole; at != nil; at = at.whole {
		left = min(left, at.left)
	}
	return max(left, 0)
}

// pointsOn is geom.PointsOnBezier within what is allowed.
func (o *Options) pointsOn(curves []Point, tolerance, distance float64) []Point {
	o.take(0) // makes the limit if there is none
	limit := o.Work.room()/pointCost + 1
	points, count := geom.PointsOnBezierUpTo(limit, curves, tolerance, distance)
	o.take(float64(count) * pointCost)
	return points
}

// within returns the points whose lines are allowed, from the first on.
func (o *Options) within(points []Point) []Point {
	o.take(0)
	most := o.Work.room() / lineCost
	if o.take(float64(len(points)) * lineCost) {
		return points
	}
	return points[:min(len(points), max(most, 2))]
}

// Take counts steps of what is drawn elsewhere, and reports whether they are
// allowed.
func (w *Work) Take(steps int) bool { return w.take(float64(steps)) }

// take is for the shape that has these options.
func (o *Options) take(steps float64) bool {
	if o.Work == nil {
		o.Work = NewWork(ShapeWork, nil)
	}
	return o.Work.take(steps)
}
