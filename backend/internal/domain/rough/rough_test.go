package rough_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func draw(t testing.TB, c paritytest.Case) (rough.Drawable, error) {
	o := rough.DefaultOptions()
	if err := json.Unmarshal(c.In[1], &o); err != nil {
		t.Fatal(err)
	}
	unseeded := jsnum.NewRandom(99, nil)
	o.Unseeded = unseeded.Next

	args := paritytest.Arg[[]json.RawMessage](t, c, 0)
	num := func(i int) float64 {
		var v float64
		if err := json.Unmarshal(args[i], &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	points := func() (p []rough.Point) {
		if err := json.Unmarshal(args[0], &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	switch c.Fn {
	case "line":
		return rough.Line(num(0), num(1), num(2), num(3), o), nil
	case "rectangle":
		return rough.Rectangle(num(0), num(1), num(2), num(3), o), nil
	case "ellipse":
		return rough.Ellipse(num(0), num(1), num(2), num(3), o), nil
	case "circle":
		return rough.Circle(num(0), num(1), num(2), o), nil
	case "ellipseArc":
		return rough.EllipseArc(num(0), num(1), num(2), num(3), num(4), num(5), o), nil
	case "linearPath":
		return rough.LinearPath(points(), o), nil
	case "polygon":
		return rough.Polygon(points(), o), nil
	case "curve":
		return rough.Curve(points(), o), nil
	case "path":
		var d string
		if err := json.Unmarshal(args[0], &d); err != nil {
			t.Fatal(err)
		}
		return rough.SVGPath(d, o)
	}
	t.Fatalf("unknown shape %s", c.Fn)
	return rough.Drawable{}, nil
}

func TestParity(t *testing.T) {
	kinds := map[rough.SetKind]string{rough.Path: "path", rough.FillPath: "fillPath", rough.FillSketch: "fillSketch"}
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		d, err := draw(t, c)
		if err != nil {
			return "error"
		}
		out := [][]any{}
		for _, s := range d.Sets {
			path := s.SVGPath(-1)
			if len(path) >= 600 {
				path = paritytest.Digest(path)
			}
			out = append(out, []any{kinds[s.Kind], len(s.Ops), path, paritytest.Digest(s.SVGPath(2))})
		}
		return out
	})
}

func TestMalformedPath(t *testing.T) {
	// The original loops forever on a number after a closed path.
	for _, d := range []string{"M0 0Z5", "M", "M 1 L", "hello", "M0 0 A 1 1"} {
		if _, err := rough.SVGPath(d, rough.DefaultOptions()); !errors.Is(err, rough.ErrPath) {
			t.Errorf("SVGPath(%q) error = %v, want ErrPath", d, err)
		}
	}
}

func TestInputPointsAreKept(t *testing.T) {
	points := []rough.Point{{0, 0}, {10, 0}, {10, 33.7075484089997}}
	o := rough.DefaultOptions()
	o.Fill, o.FillStyle, o.Seed = "red", rough.FillCrossHatch, 7
	rough.Polygon(points, o)
	if points[2] != (rough.Point{10, 33.7075484089997}) {
		t.Errorf("the fill moved the caller's points: %v", points)
	}
}

func BenchmarkRectangleHachure(b *testing.B) {
	o := rough.DefaultOptions()
	o.Fill, o.Seed = "red", 7
	for b.Loop() {
		rough.Rectangle(0, 0, 400, 300, o)
	}
}
