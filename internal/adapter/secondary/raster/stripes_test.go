package raster

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// mixed has something of everything, across the whole image.
const mixed = `<defs><symbol id="p"><image href="` + twoByOne + `" width="100%" height="100%"></image></symbol>` +
	`<mask id="m"><rect x="0" y="0" width="60" height="40" fill="#fff"></rect><rect x="20" y="5" width="20" height="25" fill="#000"></rect></mask></defs>` +
	`<rect x="0" y="0" width="60" height="40" fill="#ffc"></rect>` +
	`<path d="M2 3 C 20 60, 40 -20, 58 37" stroke="#00f" stroke-width="3" fill="none" stroke-dasharray="5 2"></path>` +
	`<path d="M5 5 L55 12 L30 38 Z" fill="#f00" opacity="0.5" transform="rotate(20 30 20)"></path>` +
	`<use href="#p" width="20" height="30" opacity="0.7" transform="translate(30 5) rotate(10 10 15)"></use>` +
	`<g mask="url(#m)"><path d="M0 0 L60 40" stroke="#0a0" stroke-width="6" fill="none"></path></g>` +
	`<text x="5" y="30" font-family="Nunito, sans-serif" font-size="16px" fill="#111">Hello</text>`

// TestStripes wants the same picture however much of it is drawn at once.
func TestStripes(t *testing.T) {
	r := rasterizer(t)
	source := `<svg viewBox="0 0 60 40" width="180" height="120">` + mixed + `</svg>`
	draw := func(stripe int) (pixels []byte) {
		t.Helper()
		r.stripe = stripe
		data, err := r.PNG(t.Context(), source, false)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		size := img.Bounds()
		if size.Dx() != 180 || size.Dy() != 120 {
			t.Fatalf("the size is %v", size)
		}
		for y := range size.Dy() {
			for x := range size.Dx() {
				r, g, b, a := img.At(x, y).RGBA()
				pixels = append(pixels, byte(r>>8), byte(g>>8), byte(b>>8), byte(a>>8))
			}
		}
		return pixels
	}
	want := draw(stripePixels)
	for _, rows := range []int{1, 7, 32, 50, 119} {
		if !bytes.Equal(draw(rows*180), want) {
			t.Errorf("stripes of %d rows look different", rows)
		}
	}
}

func TestTooLarge(t *testing.T) {
	const small = `<svg viewBox="0 0 1 1" `
	r := rasterizer(t)
	for _, tt := range []struct {
		name, size string
		large      bool
		want       port.TooLarge
	}{
		{"asked about", `width="100000" height="10001"`, false, port.TooLarge{Width: 100000, Height: 10001, Possible: true}},
		{"too many pixels", `width="100000" height="100000"`, true, port.TooLarge{Width: 100000, Height: 100000}},
		{"too wide", `width="1048577" height="1"`, true, port.TooLarge{Width: 1048577, Height: 1}},
		{"endless", `width="1e300" height="1e300"`, true, port.TooLarge{Width: 1<<31 - 1, Height: 1<<31 - 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.PNG(t.Context(), small+tt.size+`></svg>`, tt.large)
			got, ok := errors.AsType[*port.TooLarge](err)
			if !ok || *got != tt.want {
				t.Errorf("error %#v, want %#v", err, tt.want)
			}
		})
	}
}

// TestStripesStop wants errors and a cancelled context to end a large image.
func TestStripesStop(t *testing.T) {
	r := rasterizer(t)
	r.stripe = 1000
	const tag = `<svg viewBox="0 0 10 10" width="1000" height="1000">`
	if data, err := r.PNG(t.Context(), tag+`<path d="M0 0 H5"></path></svg>`, false); data != nil || err == nil {
		t.Error("it drew what it doesn't know")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if data, err := r.PNG(ctx, tag+`<rect width="5" height="5"></rect></svg>`, false); data != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("error %v after it was cancelled", err)
	}
}
