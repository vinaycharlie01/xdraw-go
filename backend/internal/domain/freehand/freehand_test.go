package freehand_test

import (
	"math"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/freehand"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		var input []freehand.Input
		for _, p := range paritytest.Arg[[][]float64](t, c, 0) {
			in := freehand.At(geom.Point{p[0], p[1]})
			if len(p) == 3 {
				in.Pressure = p[2]
			}
			input = append(input, in)
		}
		o := paritytest.Arg[freehand.Options](t, c, 1)
		if c.Fn == "outline" {
			o.Easing = func(t float64) float64 { return jsnum.Sin(t * math.Pi / 2) }
			return freehand.Outline(input, o)
		}
		out := []map[string]any{}
		for _, p := range freehand.Points(input, o) {
			out = append(out, map[string]any{
				"point": p.Point, "pressure": p.Pressure, "vector": p.Vector,
				"distance": p.Distance, "runningLength": p.RunningLength,
			})
		}
		return out
	})
}
