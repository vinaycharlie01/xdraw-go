package element_test

import (
	"errors"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
)

// TestTooMuch has shapes that small files can ask for. Without a limit each of
// them takes all the time and memory there is.
func TestTooMuch(t *testing.T) {
	loop := func(size float64) []geom.Point { return []geom.Point{{0, 0}, {size, 0}, {size, size}, {0, 0}} }
	round := &element.Roundness{Type: 3}
	turns := make([]geom.Point, 200_000)
	for i := range turns {
		turns[i] = geom.Point{float64(i % 7), float64(i % 2 * 9)}
	}
	for _, tt := range []struct {
		name string
		e    element.Element
		much bool
	}{
		{"a large hachure", element.Element{Type: element.Rect, Width: 1e5, Height: 1e5}, false},
		{"a huge one", element.Element{Type: element.Rect, Width: 100, Height: 1e9}, true},
		{"cross-hatch", element.Element{Type: element.Diamond, Width: 1e9, Height: 1e9, FillStyle: rough.FillCrossHatch}, true},
		{"dots", element.Element{Type: element.Rect, Width: 1e6, Height: 1e6, FillStyle: rough.FillDots}, true},
		{"dashes", element.Element{Type: element.Rect, Width: 1e6, Height: 1e6, FillStyle: rough.FillDashed}, true},
		{"zigzag", element.Element{Type: element.Rect, Width: 1e7, Height: 1e7, FillStyle: rough.FillZigzag}, true},
		{"zigzag line", element.Element{Type: element.Rect, Width: 1e5, Height: 1e5, FillStyle: rough.FillZigzagLine}, true},
		{"a huge solid rectangle", element.Element{Type: element.Rect, Width: 1e15, Height: 1e15, FillStyle: rough.FillSolid}, false},
		{"round corners", element.Element{Type: element.Rect, Width: 1e100, Height: 1e100, FillStyle: rough.FillSolid, Roundness: round}, true},
		{"an ellipse", element.Element{Type: element.Ellipse, Width: 1e12, Height: 1e12, FillStyle: rough.FillSolid}, true},
		{"an endless ellipse", element.Element{Type: element.Ellipse, Width: 1e300, Height: 1e300, FillStyle: rough.FillSolid}, true},
		{"a line", element.Element{Type: element.Line, Points: loop(1e9)}, true},
		{"a stroke", element.Element{Type: element.FreeDraw, Points: loop(1e9)}, true},
		{"a stroke with many turns", element.Element{Type: element.FreeDraw, Points: turns}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := tt.e
			e.ID, e.StrokeColor, e.BackgroundColor, e.StrokeWidth, e.Roughness, e.Seed = "a", "#000000", "#ff0000", 1, 1, 1
			if e.FillStyle == "" {
				e.FillStyle = rough.FillHachure
			}
			if _, err := e.Shape(element.DefaultLook()); errors.Is(err, rough.ErrTooMuch) != tt.much {
				t.Errorf("too much: %t; %v", !tt.much, err)
			}
			element.NewMap([]*element.Element{&e}).Bounds(&e) // must end as well
		})
	}
}
