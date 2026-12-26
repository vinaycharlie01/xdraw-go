package ui

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSteady presses the canvas and wants the panel and the hint to stay as
// they were. They blinked when they went for as long as the button was down.
func TestSteady(t *testing.T) {
	f := typesetter(t)
	const panel = "Selected shape actions"
	second := []string{"key r", rectangle, "key r", "drag 700,300 750,350 900,420"}
	for _, tt := range []struct {
		name          string
		steps         []string
		press         string
		panel, hinted bool // whether they show while pressed
		same          bool // whether nothing of them changes
	}{
		{"the selected box", []string{"key r", rectangle}, "press 400,350", true, true, true},
		{"another box", second, "press 400,350", true, true, true},
		{"dragging a box", []string{"key r", rectangle}, "press 400,350 420,360 440,370", true, false, false},
		{"resizing a box", []string{"key r", rectangle}, "press 604,424 620,440 640,460", true, false, false},
		{"drawing a box", []string{"key r"}, "press 600,500 650,550 700,600", true, false, false},
		{"dragging a line", []string{"key l", "drag 300,300 400,300 500,300"}, "press 350,300 360,320 370,340", true, true, true},
		{"beside the box", []string{"key r", rectangle}, "press 700,600", false, true, false},
		{"an empty canvas", nil, "press 700,600", false, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			for _, step := range tt.steps {
				w.play(t, step)
			}
			look := func() (string, *image.RGBA) { return w.app.hint(), w.Image() }
			hint, before := look()
			w.play(t, tt.press)
			pressed, during := look()
			if _, ok := w.Find(panel); ok != tt.panel {
				t.Errorf("panel %v while pressed, want %v", ok, tt.panel)
			}
			if (pressed != "") != tt.hinted {
				t.Errorf("hint %q while pressed", pressed)
			}
			if !tt.same {
				return
			}
			if pressed != hint {
				t.Errorf("hint %q while pressed, was %q", pressed, hint)
			}
			for _, part := range []image.Rectangle{image.Rect(16, 72, 218, 740), image.Rect(200, 66, 1000, 100)} {
				if n := differing(before, during, part); n > 0 {
					t.Errorf("%d pixels of %v changed", n, part)
				}
			}
		})
	}
}

func differing(a, b *image.RGBA, part image.Rectangle) int {
	n := 0
	for y := part.Min.Y; y < part.Max.Y; y++ {
		for x := part.Min.X; x < part.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// TestPanelStaysScrolled chooses something in a panel that is taller than the
// window, which must not jump back to its top.
func TestPanelStaysScrolled(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	w.Resize(1280, 420)
	w.play(t, "key r")
	w.play(t, "drag 400,150 450,200 500,250")
	w.Scroll(ui.Point{X: 100, Y: 250}, 0, 150)
	w.Frame()
	y := w.app.scrolled.Y()
	if y == 0 {
		t.Fatal("the panel didn't scroll")
	}
	if err := w.Click("Cartoonist"); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	if got := w.app.scrolled.Y(); got != y {
		t.Errorf("scrolled to %v after a choice, was at %v", got, y)
	}
	if got := w.app.editor.Selection()[0].Roughness; got != 2 {
		t.Errorf("roughness %v, want 2", got)
	}
	w.play(t, "tap 1000,300") // the panel goes
	w.play(t, "tap 450,150")
	if got := w.app.scrolled.Y(); got != 0 {
		t.Errorf("a new panel starts at %v", got)
	}
}
