package jsnum_test

import (
	"math"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func TestParity(t *testing.T) {
	unary := map[string]func(float64) float64{
		"sin": jsnum.Sin, "cos": jsnum.Cos, "tan": jsnum.Tan,
		"atan": jsnum.Atan, "asin": jsnum.Asin, "acos": jsnum.Acos, "round": jsnum.Round,
	}
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		if c.Fn == "random" {
			r := jsnum.NewRandom(paritytest.Arg[int32](t, c, 0), nil)
			out := make([]float64, 50)
			for i := range out {
				out[i] = r.Next()
			}
			return out
		}
		x := paritytest.Arg[float64](t, c, 0)
		if f := unary[c.Fn]; f != nil {
			return f(x)
		}
		switch c.Fn {
		case "atan2":
			return jsnum.Atan2(x, paritytest.Arg[float64](t, c, 1))
		case "hypot":
			return jsnum.Hypot(x, paritytest.Arg[float64](t, c, 1))
		case "pow":
			return jsnum.Pow(x, paritytest.Arg[float64](t, c, 1))
		case "string":
			return jsnum.String(x)
		case "int32":
			return jsnum.ToInt32(x)
		case "toFixed":
			return jsnum.ToFixed(x, paritytest.Arg[int](t, c, 1))
		}
		t.Fatalf("unknown function %s", c.Fn)
		return nil
	})
}

func TestSpecialValues(t *testing.T) {
	inf, nan := math.Inf(1), math.NaN()
	for _, tt := range []struct {
		name      string
		got, want float64
	}{
		{"1**NaN", jsnum.Pow(1, nan), nan},
		{"1**Infinity", jsnum.Pow(1, inf), nan},
		{"NaN**0", jsnum.Pow(nan, 0), 1},
		{"(-8)**(1/3)", jsnum.Pow(-8, 1.0/3), nan},
		{"(-2)**3", jsnum.Pow(-2, 3), -8},
		{"2**-1074", jsnum.Pow(2, -1074), 5e-324},
		{"sin(Infinity)", jsnum.Sin(inf), nan},
		{"sin(5e-324)", jsnum.Sin(5e-324), 5e-324},
		{"asin(1)", jsnum.Asin(1), math.Pi / 2},
		{"asin(1.1)", jsnum.Asin(1.1), nan},
		{"atan(Infinity)", jsnum.Atan(inf), math.Pi / 2},
		{"atan2(0,-1)", jsnum.Atan2(0, -1), math.Pi},
		{"hypot(NaN,Infinity)", jsnum.Hypot(nan, inf), inf},
		{"hypot()", jsnum.Hypot(), 0},
	} {
		if tt.got != tt.want && !(math.IsNaN(tt.got) && math.IsNaN(tt.want)) {
			t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func BenchmarkSin(b *testing.B) {
	x := 0.0
	for b.Loop() {
		x += 0.01
		jsnum.Sin(x)
	}
}
