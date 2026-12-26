package text

import (
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func TestParity(t *testing.T) {
	var ruler paritytest.Ruler
	twenty := font.Font{Size: 20}
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		s := paritytest.Arg[string](t, c, 0)
		switch c.Fn {
		case "tokens":
			return tokens(s)
		case "wrap":
			var out [][]any
			for _, l := range WrapLines(ruler, s, twenty, paritytest.Arg[float64](t, c, 1)) {
				out = append(out, []any{l.Text, l.Start, l.End})
			}
			return out
		case "cjk":
			return ContainsCJK(s)
		case "rtl":
			return IsRTL(s)
		case "size":
			w, h := Size(ruler, s, twenty, 1.25)
			return [2]float64{w, h}
		}
		t.Fatalf("unknown function %s", c.Fn)
		return nil
	})
}

func TestTruncate(t *testing.T) {
	var ruler paritytest.Ruler
	f := font.Font{Size: 10}
	full := ruler.LineWidth("Roadmap", f)
	for width, want := range map[float64]string{
		full:     "Roadmap",
		full - 1: "Roa...",
		1:        "",
	} {
		got := Truncate(ruler, "Roadmap", f, width)
		if ruler.LineWidth(got, f) > width || (want == "") != (got == "") || want == "Roadmap" && got != want {
			t.Errorf("Truncate to %v = %q", width, got)
		}
		if got != "" && got != "Roadmap" && !strings.HasSuffix(got, "...") {
			t.Errorf("Truncate to %v = %q, want an ellipsis", width, got)
		}
	}
}
