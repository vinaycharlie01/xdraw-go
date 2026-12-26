package element_test

import (
	"math"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

func TestLabelTip(t *testing.T) {
	end := geom.Point{100, 100}
	const slanted = 45 // of 100
	for _, tt := range []struct {
		name            string
		from            geom.Point
		gap             float64
		anchor, side    geom.Point
		align, vertical string
	}{
		{"right", geom.Point{0, 100}, 6, geom.Point{106, 100}, geom.Point{0, 0.5}, "left", "middle"},
		{"left", geom.Point{200, 100}, 6, geom.Point{94, 100}, geom.Point{1, 0.5}, "right", "middle"},
		{"down", geom.Point{100, 0}, 6, geom.Point{100, 106}, geom.Point{0.5, 0}, "center", "top"},
		{"up", geom.Point{100, 200}, 6, geom.Point{100, 94}, geom.Point{0.5, 1}, "center", "bottom"},
		{"a tie goes sideways", geom.Point{0, 0}, 6, geom.Point{106, 106}, geom.Point{0, 0.5}, "left", "middle"},
		{"a tie back up", geom.Point{200, 200}, 6, geom.Point{94, 94}, geom.Point{1, 0.5}, "right", "middle"},
		{"along the arrow", geom.Point{0, 100 - slanted}, 10, geom.Point{110, 104.5}, geom.Point{0, 0.5}, "left", "middle"},
		{"along a steep arrow", geom.Point{100 - slanted, 0}, 10, geom.Point{104.5, 110}, geom.Point{0.5, 0}, "center", "top"},
		{"without a gap", geom.Point{0, 55}, 0, end, geom.Point{0, 0.5}, "left", "middle"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := element.LabelTip(end, tt.from, tt.gap)
			if !ok || got.Side != tt.side || got.Align != tt.align || got.VerticalAlign != tt.vertical || !got.Anchor.Equal(tt.anchor, 1e-9) {
				t.Errorf("got %+v, %t; want anchor %v, side %v, %s, %s", got, ok, tt.anchor, tt.side, tt.align, tt.vertical)
			}
			b := got.Bind(&element.Element{ID: "text"})
			if b.ElementID != "text" || b.Mode != element.Orbit || math.Abs(b.FixedPoint[0]-tt.side[0]) > 2e-4 || math.Abs(b.FixedPoint[1]-tt.side[1]) > 2e-4 {
				t.Errorf("bound to %+v", b)
			}
		})
	}
	if got, ok := element.LabelTip(end, end, 6); ok {
		t.Errorf("an end without a direction got %+v", got)
	}
}
