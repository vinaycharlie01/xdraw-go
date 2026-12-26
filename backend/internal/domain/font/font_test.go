package font_test

import (
	"encoding/json"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		f := paritytest.Arg[font.Family](t, c, 0)
		if c.Fn == "css" {
			return f.CSS()
		}
		return f.Baseline(paritytest.Arg[float64](t, c, 1), paritytest.Arg[float64](t, c, 2))
	})
}

func TestFamilyJSON(t *testing.T) {
	for _, want := range []string{`5`, `"google:Roboto"`} {
		var f font.Family
		if err := json.Unmarshal([]byte(want), &f); err != nil {
			t.Fatal(err)
		}
		if got, err := json.Marshal(f); err != nil || string(got) != want {
			t.Errorf("round trip of %s = %s, %v", want, got, err)
		}
	}
}

func TestNamed(t *testing.T) {
	if got := font.Named("Cascadia"); got != font.Cascadia {
		t.Errorf("Named(Cascadia) = %v", got)
	}
	if got := font.Named("Wingdings"); got != font.Default {
		t.Errorf("Named(Wingdings) = %v, want the default", got)
	}
}
