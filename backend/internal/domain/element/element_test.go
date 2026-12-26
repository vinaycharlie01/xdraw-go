package element_test

import (
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func shape(t testing.TB, e *element.Element, dark, exporting bool) any {
	t.Helper()
	s, err := e.Shape(element.Look{Dark: dark, Exporting: exporting, Background: "#f5faff"})
	if err != nil {
		t.Fatal(err)
	}
	out := []any{}
	for _, d := range s.Drawables {
		dash := d.Options.StrokeLineDash
		if dash == nil {
			dash = []float64{}
		}
		parts := []any{d.Options.Stroke, d.Options.Fill, d.Options.StrokeWidth, dash}
		for _, set := range d.Sets {
			kind := map[rough.SetKind]string{rough.Path: "path", rough.FillPath: "fillPath", rough.FillSketch: "fillSketch"}[set.Kind]
			parts = append(parts, []string{kind, paritytest.Digest(set.SVGPath(-1))})
		}
		out = append(out, parts)
	}
	if e.Type == element.FreeDraw {
		out = append(out, paritytest.Digest(s.Stroke))
	}
	return out
}

func xy(p geom.Point) map[string]float64 { return map[string]float64{"x": p[0], "y": p[1]} }

func sticky(e *element.Element, shadow bool) any {
	start, steps := e.StickyOutline(shadow)
	out := []any{map[string]any{"type": "move", "point": xy(start)}}
	for _, s := range steps {
		if s.Curved {
			out = append(out, map[string]any{"type": "quadratic", "control": xy(s.Control), "point": xy(s.Point)})
		} else {
			out = append(out, map[string]any{"type": "line", "point": xy(s.Point)})
		}
	}
	return out
}

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		e := new(paritytest.Arg[element.Element](t, c, 0))
		m := element.NewMap([]*element.Element{e})
		switch c.Fn {
		case "label":
			label := new(paritytest.Arg[element.Element](t, c, 1))
			m = element.NewMap([]*element.Element{e, label})
			var closest any
			if at, ok := m.Path(e).Closest(paritytest.Arg[geom.Point](t, c, 2)); ok {
				closest = at
			}
			return []any{
				xy(m.LabelPosition(e, label)), m.BoxWithLabel(e), m.Bounds(e), m.Bounds(label),
				m.Path(e).Length(), closest,
			}
		case "sticky":
			now := time.UnixMilli(int64(paritytest.Arg[float64](t, c, 1))).UTC()
			var footer any
			if f, ok := e.StickyFooter(now); ok {
				footer = map[string]any{"text": f.Text, "x": f.At[0], "y": f.At[1]}
			}
			return []any{sticky(e, false), sticky(e, true), footer}
		}
		exporting := paritytest.Arg[bool](t, c, 1)
		return map[string]any{
			"light": shape(t, e, false, exporting), "dark": shape(t, e, true, exporting),
			"box": m.Box(e), "center": m.Center(e), "bounds": m.Bounds(e), "visible": m.VisibleBounds(e),
		}
	})
}
