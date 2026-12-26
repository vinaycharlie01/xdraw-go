package ui

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestEraser looks at what the eraser is about to delete, while it is pressed.
func TestEraser(t *testing.T) {
	f := typesetter(t)
	const (
		box   = "drag 300,200 400,260 500,320"
		other = "drag 600,200 650,250 700,300"
		over  = "press 250,260 350,260"
	)
	// places on the left side of each box, away from the eraser
	left, right := image.Pt(300, 230), image.Pt(600, 230)
	both := []string{"key r", box, "key r", other}
	for _, tt := range []struct {
		name        string
		steps       []string
		left, right bool // whether the boxes are faint
		kept        int  // elements after the release
	}{
		{"nothing touched", append(both, "key e", "press 250,500 350,500"), false, false, 2},
		{"pressed only", append(both, "key e", "press 300,260"), false, false, 1},
		{"one", append(both, "key e", over), true, false, 1},
		{"both", append(both, "key e", over, "drag-on 650,260"), true, true, 0},
		{"alt spares one", append(both, "key e", over, "drag-on 650,260", "alt-on 590,260"), true, false, 1},
		{"alt spares both", append(both, "key e", over, "drag-on 650,260", "alt-on 250,260"), false, false, 2},
		{"erased after alt", append(both, "key e", over, "alt-on 250,260", "drag-on 350,260"), true, false, 1},
		{"a group", append(both, "ctrl a", "ctrl g", "key e", over), true, true, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			for _, step := range tt.steps {
				switch step {
				case "drag-on 650,260":
					w.MoveTo(ui.Point{X: 650, Y: 260})
				case "drag-on 350,260":
					w.MoveTo(ui.Point{X: 350, Y: 260})
				case "alt-on 590,260", "alt-on 250,260":
					w.HoldModifiers(ui.Alt)
					at := ui.Point{X: 590, Y: 260}
					if step == "alt-on 250,260" {
						at.X = 250
					}
					w.MoveTo(at)
					w.HoldModifiers(0)
				default:
					w.play(t, step)
					continue
				}
				w.Frame()
			}
			shown := w.Image()
			for _, side := range []struct {
				name string
				at   image.Point
				want bool
			}{{"left", left, tt.left}, {"right", right, tt.right}} {
				if got := darkest(shown, side.at) > 150; got != side.want {
					t.Errorf("%s box faint: %v, want %v (darkest %d)", side.name, got, side.want, darkest(shown, side.at))
				}
			}
			if got := len(w.app.editor.Elements()); got != 2 {
				t.Errorf("%d elements before the release, want 2", got)
			}
			at := w.app.at
			w.Release(spot(at))
			w.Frame()
			if got := len(w.app.editor.Elements()); got != tt.kept {
				t.Errorf("%d elements after the release, want %d", got, tt.kept)
			}
			if tt.kept < 2 {
				w.play(t, "ctrl z")
				if got := len(w.app.editor.Elements()); got != 2 {
					t.Errorf("%d elements after undoing, want 2", got)
				}
			}
		})
	}
}

// darkest is the red of the darkest pixel around a place.
func darkest(m *image.RGBA, at image.Point) uint8 {
	least := uint8(255)
	for y := at.Y - 4; y <= at.Y+4; y++ {
		for x := at.X - 6; x <= at.X+6; x++ {
			least = min(least, m.RGBAAt(x, y).R)
		}
	}
	return least
}

// TestEraserPointer wants a circle for a pointer, a trail that fades, and
// neither when the eraser is left.
func TestEraserPointer(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	inked := func(from, to image.Point) int {
		return differing(w.Image(), blank(w), image.Rectangle{Min: from, Max: to})
	}
	circle := func(x, y int) bool { return inked(image.Pt(x-7, y-7), image.Pt(x+7, y+7)) > 0 }

	w.play(t, "key e")
	w.play(t, "move 600,400")
	if got := w.app.cursor.Peek(); got != s.CursorNone {
		t.Errorf("cursor %v, want none", got)
	}
	if !circle(600, 400) {
		t.Error("no circle at the pointer")
	}
	*w.clock = time.Millisecond
	w.play(t, "press 600,400 620,400 640,400 660,400 680,400 700,400")
	if !circle(700, 400) || inked(image.Pt(650, 390), image.Pt(690, 410)) == 0 {
		t.Error("no trail behind the pointer")
	}
	*w.clock = 250 * time.Millisecond
	w.Frame() // it asks for frames by itself until it is gone
	w.Frame()
	if n := inked(image.Pt(590, 380), image.Pt(690, 420)); n > 0 {
		t.Errorf("%d pixels of the trail are left", n)
	}
	if !circle(700, 400) {
		t.Error("the circle went with the trail")
	}
	w.Release(ui.Point{X: 700, Y: 400})
	w.Frame()
	if err := w.Hover("Menu"); err == nil {
		w.Frame()
		if circle(700, 400) {
			t.Error("the circle stays when the pointer leaves the canvas")
		}
	} else {
		t.Error(err)
	}
	w.play(t, "move 700,400")
	w.play(t, "key v")
	if circle(700, 400) {
		t.Error("the circle stays with another tool")
	}
	if got := w.app.cursor.Peek(); got != s.CursorDefault {
		t.Errorf("cursor %v with another tool", got)
	}
}

// blank is a picture in the color of the canvas.
func blank(w *window) *image.RGBA {
	shown := w.Image()
	out, paper := image.NewRGBA(shown.Bounds()), shown.RGBAAt(1000, 600)
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = paper.R, paper.G, paper.B, paper.A
	}
	return out
}

// TestLookErasing takes pictures of the eraser at work, in both themes.
func TestLookErasing(t *testing.T) {
	f := typesetter(t)
	for theme, name := range map[string]string{lightTheme: "go-erasing", darkTheme: "go-dark-erasing"} {
		w := themed(t, f, theme)
		for _, step := range []string{
			"key r", "drag 300,200 400,260 500,320", "key Enter", "type Hello", "key Escape",
			"key r", "choose color-top-pick-#ffc9c9", "drag 600,200 650,250 700,320", "click ellipse", "drag 800,200 850,250 900,320", "key e",
		} {
			w.play(t, step)
		}
		*w.clock = time.Millisecond
		w.play(t, "press 250,260 350,250 450,250 550,250 610,250 620,250 630,250 640,250")
		w.shoot(t, name)
	}
}
