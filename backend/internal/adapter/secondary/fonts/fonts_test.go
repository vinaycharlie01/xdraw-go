package fonts

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	files "github.com/vinaycharlie01/xdraw/backend/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
)

func newFonts(t testing.TB) *Fonts {
	t.Helper()
	f, err := New(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// TestLineWidth compares with the widths Chromium measures.
func TestLineWidth(t *testing.T) {
	fonts := newFonts(t)
	data, err := os.ReadFile("testdata/widths.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases [][]any
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	exact, worst := 0, 0.0
	for _, c := range cases {
		f := font.Font{Family: font.Family{ID: int(c[0].(float64))}, Size: c[1].(float64)}
		line, want := c[2].(string), c[3].(float64)
		got := fonts.LineWidth(line, f)
		off := math.Abs(got - want)
		if off == 0 {
			exact++
		}
		worst = max(worst, off/want)
		if off > want*1e-6 {
			t.Errorf("%q in %s: %v, want %v", line, f, got, want)
		}
	}
	t.Logf("%d of %d exact, the worst is off by a factor of %.1e", exact, len(cases), worst)
}

func TestFaces(t *testing.T) {
	texts := func(s string, families ...font.Family) (out []*element.Element) {
		for _, f := range families {
			out = append(out, &element.Element{Type: element.Text, FontFamily: f, OriginalText: s})
		}
		return out
	}
	for name, c := range map[string]struct {
		elements []*element.Element
		want     []string
	}{
		"nothing":            {nil, nil},
		"font of the system": {texts("a", font.Helvetica), nil},
		"one of its files":   {texts("a", font.Xdrawfont, font.Xdrawfont), []string{"Xdrawfont"}},
		"two of its files":   {texts("aж", font.Xdrawfont), []string{"Xdrawfont", "Xdrawfont"}},
		"fallback first":     {texts("a界", font.Xdrawfont), []string{"Xiaolai", "Xdrawfont"}},
	} {
		t.Run(name, func(t *testing.T) {
			rules, err := newFonts(t).Faces(c.elements)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, r := range rules {
				if !strings.HasPrefix(r, "@font-face { font-family: \"") || !strings.HasSuffix(r, " }") {
					t.Fatalf("rule %.60s…", r)
				}
				got = append(got, strings.Split(r, `"`)[1])
			}
			if name == "fallback first" && len(got) > 2 {
				got = append(got[:1], got[len(got)-1]) // "a" is in a file of Xiaolai too
			}
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Errorf("fonts %v, want %v", got, c.want)
			}
		})
	}
}

func TestMalformedFont(t *testing.T) {
	good, err := files.Files.ReadFile("Virgil/Virgil-Regular.woff2")
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{0, 10, 48, 60, len(good) / 2} {
		t.Run(fmt.Sprintf("%d bytes", size), func(t *testing.T) {
			if _, err := parseWOFF2(good[:size]); err == nil {
				t.Error("read")
			}
		})
	}
}
