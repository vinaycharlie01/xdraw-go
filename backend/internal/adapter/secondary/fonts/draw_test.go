package fonts

import (
	"bytes"
	"math"
	"testing"

	"github.com/go-text/typesetting/font"

	domain "github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
)

// bounds is a pen that notes how far it gets.
type bounds struct {
	contours               int
	left, top, right, down float64
}

func (b *bounds) see(points ...float64) {
	for i := 0; i < len(points); i += 2 {
		b.left, b.right = min(b.left, points[i]), max(b.right, points[i])
		b.top, b.down = min(b.top, points[i+1]), max(b.down, points[i+1])
	}
}
func (b *bounds) MoveTo(x, y float64)                 { b.contours++; b.see(x, y) }
func (b *bounds) LineTo(x, y float64)                 { b.see(x, y) }
func (b *bounds) QuadTo(cx, cy, x, y float64)         { b.see(cx, cy, x, y) }
func (b *bounds) CubeTo(ax, ay, bx, by, x, y float64) { b.see(ax, ay, bx, by, x, y) }

// TestDraw wants letters of about the size that was measured, above and below
// the baseline as they should be.
func TestDraw(t *testing.T) {
	f := newFonts(t)
	for _, tt := range []struct {
		name, line string
		family     domain.Family
		contours   int // the outlines, holes included
		below      bool
	}{
		{"nothing", "", domain.Xdrawfont, 0, false},
		{"a space", " ", domain.Xdrawfont, 0, false},
		{"a letter with a hole", "o", domain.Nunito, 2, false},
		{"an accent", "é", domain.Nunito, 2, false},
		{"below the line", "p", domain.Nunito, 2, true},
		{"two files", "Hж", domain.Xdrawfont, 0, false},
		{"the interface", "Hi", domain.Assistant, 3, false},
		{"system font", "Hi", domain.Helvetica, 3, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			of := domain.Font{Family: tt.family, Size: 100}
			b := bounds{left: math.Inf(1), top: math.Inf(1), right: math.Inf(-1), down: math.Inf(-1)}
			f.Draw(tt.line, of, &b)
			if tt.contours > 0 && b.contours != tt.contours {
				t.Errorf("%d outlines, want %d", b.contours, tt.contours)
			}
			if b.contours == 0 {
				if tt.line != "" && tt.line != " " {
					t.Fatal("not drawn")
				}
				return
			}
			width := f.LineWidth(tt.line, of)
			if b.left < -10 || b.right > width+10 || b.right-b.left < width*0.5 {
				t.Errorf("from %.1f to %.1f, but %.1f wide", b.left, b.right, width)
			}
			if b.top > -30 || b.top < -110 {
				t.Errorf("%.1f above the baseline", -b.top)
			}
			if below := b.down > 10; below != tt.below {
				t.Errorf("%.1f below the baseline", b.down)
			}
		})
	}
}

// TestTrueType reads the fonts with a program that doesn't know WOFF2.
func TestTrueType(t *testing.T) {
	f := newFonts(t)
	for _, tt := range []struct {
		name   string
		family domain.Family
		files  int
	}{
		{"one file", domain.Assistant, 1},
		{"several files", domain.Xdrawfont, 7},
		{"font of the system", domain.Helvetica, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := f.TrueType(tt.family)
			if err != nil || len(got) != tt.files {
				t.Fatalf("%d files, %v; want %d", len(got), err, tt.files)
			}
			for i, data := range got {
				if _, err := font.ParseTTF(bytes.NewReader(data)); err != nil {
					t.Errorf("file %d: %v", i, err)
				}
			}
		})
	}
}
