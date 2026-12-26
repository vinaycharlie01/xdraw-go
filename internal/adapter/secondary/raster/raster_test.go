package raster

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

func rasterizer(t *testing.T) *Rasterizer {
	t.Helper()
	f, err := fonts.New(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return New(f)
}

func svg(inside string) string {
	return `<svg viewBox="0 0 40 40" width="80" height="80"><!--x--><defs></defs>` + inside + `</svg>`
}

// twoByOne is a picture of a red and a blue pixel.
const twoByOne = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAIAAAABCAIAAAB7QOjdAAAADUlEQVR4nGP4zwAE/wEHAAH/4iOeWQAAAABJRU5ErkJggg=="

// TestPNG looks at the colors of places in the SVG, which is drawn at double
// size.
func TestPNG(t *testing.T) {
	r := rasterizer(t)
	var (
		none  = color.RGBA{}
		black = color.RGBA{A: 255}
		red   = color.RGBA{R: 255, A: 255}
		half  = color.RGBA{R: 128, A: 128}
	)
	type at map[image.Point]color.RGBA
	for name, tt := range map[string]struct {
		inside string
		want   at
	}{
		"a rectangle":      {`<rect x="10" y="10" width="20" height="20" fill="red"></rect>`, at{{20, 20}: red, {5, 20}: none, {10, 10}: red}},
		"round corners":    {`<rect x="0" y="0" width="40" height="40" rx="20" fill="red"></rect>`, at{{20, 20}: red, {2, 2}: none, {20, 1}: red}},
		"half":             {`<g fill-opacity="0.5"><rect width="40" height="40" fill="red"></rect></g>`, at{{20, 20}: half}},
		"opacities":        {`<g opacity="0.5"><g opacity="0.5"><rect width="40" height="40" fill="red" fill-opacity="1"></rect></g></g>`, at{{20, 20}: {R: 64, A: 64}}},
		"nonzero":          {`<path d="M 0 0 L 40 0 L 40 40 L 0 40 Z M 10 10 L 30 10 L 30 30 L 10 30 Z"></path>`, at{{20, 20}: black}},
		"even and odd":     {`<g fill-rule="evenodd"><path d="M 0 0 L 40 0 L 40 40 L 0 40 Z M 10 10 L 30 10 L 30 30 L 10 30 Z"></path></g>`, at{{20, 20}: none, {5, 5}: black}},
		"curves":           {`<path d="M0 20 C0 -5, 40 -5, 40 20 Q 20 60 0 20"></path>`, at{{20, 10}: black, {20, 35}: black, {2, 2}: none, {39, 39}: none}},
		"a line":           {`<path d="M 5 20 L 35 20" fill="none" stroke="red" stroke-width="4"></path>`, at{{20, 20}: red, {20, 24}: none, {4, 20}: red, {1, 20}: none}},
		"dashes":           {`<path d="M 0 20 L 40 20" fill="none" stroke="red" stroke-width="1" stroke-dasharray="5 15"></path>`, at{{3, 20}: red, {13, 20}: none, {23, 20}: red}},
		"dashes from half": {`<path d="M 0 20 L 40 20" fill="none" stroke="red" stroke-width="1" stroke-dasharray="5 15" stroke-dashoffset="10"></path>`, at{{3, 20}: none, {13, 20}: red}},
		"turned":           {`<rect width="20" height="4" fill="red" transform="translate(10 18) rotate(90 10 2)"></rect>`, at{{20, 12}: red, {12, 20}: none}},
		"clipped": {`<clipPath id="k"><rect width="20" height="40"></rect></clipPath><g clip-path="url(#k)"><rect width="40" height="40" fill="red"></rect></g>`,
			at{{10, 20}: red, {30, 20}: none}},
		"a hole for a label": {`<mask id="m"><rect width="5" height="5" fill="#fff"></rect><rect x="10" y="10" width="20" height="20" fill="#000"></rect></mask>` +
			`<g mask="url(#m)"><rect width="40" height="40" fill="red"></rect></g>`, at{{20, 20}: none, {35, 35}: red}},
		"numbers that aren't": {`<path d="M NaN 0 L 1 1"></path><rect width="40" height="40" fill="red"></rect>`, at{{20, 20}: red}},
		"far away":            {`<path d="M -1e9 20 L 1e9 20" stroke="red" stroke-width="4"></path>`, at{{20, 20}: red}},
		"a picture": {`<symbol id="i"><image href="` + twoByOne + `" width="100%" height="100%"></image></symbol><use href="#i" width="40" height="40"></use>`,
			at{{3, 20}: red, {37, 20}: {B: 255, A: 255}}},
		"a mirrored picture": {`<symbol id="i"><image href="` + twoByOne + `" width="100%" height="100%"></image></symbol>` +
			`<use href="#i" width="40" height="40" transform="translate(20 20) scale(-1 1) translate(-20 -20)"></use>`, at{{37, 20}: red}},
	} {
		t.Run(name, func(t *testing.T) {
			data, err := r.PNG(t.Context(), svg(tt.inside), false)
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds() != image.Rect(0, 0, 80, 80) {
				t.Errorf("it is %v", img.Bounds())
			}
			for p, want := range tt.want {
				got := color.RGBAModel.Convert(img.At(2*p.X, 2*p.Y)).(color.RGBA)
				if !near(got, want) {
					t.Errorf("%v at %v, want %v", got, p, want)
				}
			}
		})
	}
}

func near(a, b color.RGBA) bool {
	for _, d := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B), int(a.A) - int(b.A)} {
		if d < -2 || d > 2 {
			return false
		}
	}
	return true
}

func TestPNGText(t *testing.T) {
	r := rasterizer(t)
	// ink is where the letters are, from left to right in the SVG
	ink := func(attrs, letters string) (left, right int, err error) {
		data, err := r.PNG(t.Context(), svg(`<text y="30" font-family="Nunito, sans-serif" font-size="16px" `+attrs+`>`+letters+`</text>`), false)
		if data == nil {
			t.Fatal(err)
		}
		img, _ := png.Decode(bytes.NewReader(data))
		left = 80
		for x := range 80 {
			for y := range 80 {
				if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
					left, right = min(left, x), max(right, x)
				}
			}
		}
		return left / 2, right / 2, err
	}
	for name, tt := range map[string]struct {
		attrs       string
		least, most int
	}{
		"start":             {`x="0" text-anchor="start"`, 0, 12},
		"middle":            {`x="20" text-anchor="middle"`, 12, 28},
		"end":               {`x="40" text-anchor="end"`, 28, 40},
		"from the right":    {`x="0" text-anchor="end" direction="rtl"`, 0, 12},
		"an unknown family": {`x="0" font-family="Nothing"`, 0, 14},
	} {
		t.Run(name, func(t *testing.T) {
			if left, right, err := ink(tt.attrs, "H"); err != nil || left < tt.least || right > tt.most || left >= right {
				t.Errorf("from %d to %d (%v), want it from %d to %d", left, right, err, tt.least, tt.most)
			}
		})
	}
	if _, right, err := ink("", "H 🎉"); right == 0 || !errors.As(err, new(*port.Incomplete)) {
		t.Errorf("an emoji: ink up to %d, error %v", right, err)
	}
}

func TestPNGInvalid(t *testing.T) {
	r := rasterizer(t)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for name, tt := range map[string]struct {
		ctx context.Context
		svg string
	}{
		"nothing":      {t.Context(), ""},
		"cut off":      {t.Context(), "<svg><g>"},
		"not an SVG":   {t.Context(), "<p></p>"},
		"no size":      {t.Context(), "<svg></svg>"},
		"too large":    {t.Context(), `<svg viewBox="0 0 1 1" width="100000" height="100000"></svg>`},
		"endless":      {t.Context(), `<svg viewBox="0 0 1 1" width="Infinity" height="1"></svg>`},
		"unknown tag":  {t.Context(), svg("<script></script>")},
		"unknown path": {t.Context(), svg(`<path d="M 0 0 A 1 1"></path>`)},
		"odd numbers":  {t.Context(), svg(`<path d="M 0 0 L 1"></path>`)},
		"cancelled":    {cancelled, svg(`<rect width="1" height="1"></rect>`)},
	} {
		t.Run(name, func(t *testing.T) {
			if data, err := r.PNG(tt.ctx, tt.svg, false); data != nil || err == nil {
				t.Errorf("got %d bytes and the error %v", len(data), err)
			}
		})
	}
	lost := svg(`<symbol id="i"><image href="data:image/svg+xml;base64,PHN2Zy8+" width="100%" height="100%"></image></symbol><use href="#i" width="9" height="9"></use>`)
	if data, err := r.PNG(t.Context(), lost, false); data == nil || err == nil || !strings.Contains(err.Error(), "pictures") {
		t.Errorf("a picture that can't be read: %d bytes, error %v", len(data), err)
	}
}
