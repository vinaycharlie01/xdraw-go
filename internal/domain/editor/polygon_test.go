package editor_test

import (
	"slices"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// TestPolygon covers what the recorded cases don't.
func TestPolygon(t *testing.T) {
	line := func(points ...string) []string {
		steps := []string{"key l"}
		for _, p := range points {
			steps = append(steps, "move "+p, "tap "+p)
		}
		return append(steps, "key Escape")
	}
	const fill, open = "choose color-top-pick-#ffc9c9", "choose break-polygon"
	for _, tt := range []struct {
		name    string
		steps   []string
		points  []geom.Point // of the first element
		height  float64
		polygon bool
		breaks  bool // whether what is selected can be broken
	}{
		{"near ends join, with the new size", append(line("300,300", "400,200", "500,300", "315,305"), fill), []geom.Point{{0, 0}, {100, -100}, {200, 0}, {0, 0}}, 100, true, true},
		{"three points with near ends get a fourth", append(line("300,300", "400,200", "300,330"), fill), []geom.Point{{0, 0}, {100, -100}, {0, 30}, {0, 0}}, 130, true, true},
		{"another style doesn't close", append(line("300,300", "400,200", "500,300"), "choose strokeWidth-bold"), []geom.Point{{0, 0}, {100, -100}, {200, 0}}, 100, false, false},
		{"breaking an open line does nothing", append(line("300,300", "400,200", "500,300"), open), []geom.Point{{0, 0}, {100, -100}, {200, 0}}, 100, false, false},
		{"breaking not with an open line", append(append(line("300,300", "400,200", "500,300"), fill), "key l", "drag 700,300 750,350 800,400", "ctrl a", open), []geom.Point{{0, 0}, {100, -100}, {200, 0}, {0, 0}}, 100, true, false},
		{"breaking with nothing selected", append(line("300,300", "400,200", "500,300"), fill, "key Escape", open), []geom.Point{{0, 0}, {100, -100}, {200, 0}, {0, 0}}, 100, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, at := newEditor(nil), geom.Point{}
			for _, step := range tt.steps {
				play(t, e, step, &at)
			}
			el := e.Elements()[0]
			if !slices.Equal(el.Points, tt.points) || el.Height != tt.height || el.Polygon != tt.polygon {
				t.Errorf("points %v, height %v, polygon %t; want %v, %v, %t", el.Points, el.Height, el.Polygon, tt.points, tt.height, tt.polygon)
			}
			if got := e.CanBreakPolygon(); got != tt.breaks {
				t.Errorf("can break is %t, want %t", got, tt.breaks)
			}
		})
	}
}
