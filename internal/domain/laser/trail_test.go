package laser

import (
	"math"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// TestTrail moves a clock on and looks at what is left of a trail of 30 places,
// 10 apart and 5 ms after each other.
func TestTrail(t *testing.T) {
	const step = 5 * time.Millisecond
	start := time.Unix(1_700_000_000, 0)
	made := func() (*Trail, time.Time) {
		now := start
		trail := NewTrail(geom.Point{}, now)
		for i := 1; i < 30; i++ {
			now = now.Add(step)
			trail.Add(geom.Point{float64(10 * i), 0}, now)
		}
		return trail, now
	}
	for _, tt := range []struct {
		name       string
		after      time.Duration
		zoom       float64
		left, wide float64 // how far it reaches back, and its width there and beyond
		fading     bool
	}{
		{"at once", 0, 1, 198, 10, true},
		{"later", 170 * time.Millisecond, 1, 240, 10, true}, // 6 places are younger than 200 ms
		{"gone but for its head", 300 * time.Millisecond, 1, 282.5, 10, false},
		{"zoomed out", 0, 0.5, 198, 20, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			trail, end := made()
			now := end.Add(tt.after)
			box := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
			for _, p := range trail.Outline(now, tt.zoom) {
				box = [4]float64{min(box[0], p[0]), min(box[1], p[1]), max(box[2], p[0]), max(box[3], p[1])}
			}
			if math.Abs(box[0]-tt.left) > 10 {
				t.Errorf("reaches back to %.1f, want about %v", box[0], tt.left)
			}
			if got := box[3] - box[1]; math.Abs(got-tt.wide) > 0.5 {
				t.Errorf("%.2f wide, want %v", got, tt.wide)
			}
			if got := trail.Fading(now); got != tt.fading {
				t.Errorf("fading %v, want %v", got, tt.fading)
			}
		})
	}
	if none := (*Trail)(nil); none.Fading(start) || none.Outline(start, 1) != nil {
		t.Error("no trail shows something")
	}
}
