package color_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/color"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func orNull(s string, ok bool) any {
	if !ok {
		return nil
	}
	return s
}

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		s := paritytest.Arg[string](t, c, 0)
		switch c.Fn {
		case "hex":
			return orNull(color.ToHex(s))
		case "dark":
			return color.Dark(s)
		case "undark":
			return color.Undark(s)
		case "alpha":
			return color.WithAlpha(s, paritytest.Arg[float64](t, c, 1))
		case "tests":
			return []bool{color.IsTransparent(s), color.IsOpaque(s), color.IsDark(s, color.DefaultDarkThreshold)}
		case "normalize":
			return orNull(color.NormalizeInput(s))
		case "readable":
			return color.MostReadable(s, paritytest.Arg[[]string](t, c, 1))
		}
		t.Fatalf("unknown function %q", c.Fn)
		return nil
	})
}

func TestRGBA(t *testing.T) {
	for _, tt := range []struct {
		css     string
		r, g, b uint8
		a       float64
		ok      bool
	}{
		{"#1e1e1e", 30, 30, 30, 1, true},
		{"rgba(255, 0, 10, 0.5)", 255, 0, 10, 0.5, true},
		{"transparent", 0, 0, 0, 0, true},
		{"nonsense", 0, 0, 0, 0, false},
	} {
		t.Run(tt.css, func(t *testing.T) {
			r, g, b, a, ok := color.RGBA(tt.css)
			if ok != tt.ok || ok && (r != tt.r || g != tt.g || b != tt.b || a != tt.a) {
				t.Errorf("%d %d %d %v %t", r, g, b, a, ok)
			}
		})
	}
}
