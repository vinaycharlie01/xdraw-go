package ui

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestTip wants the free end of an arrow to light up when the text tool would
// write there, also when only Ctrl is pressed or released.
func TestTip(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	for _, step := range []string{"key a", "drag 400,300 500,300 600,300", "key t", "move 800,600"} {
		w.play(t, step)
	}
	// beyond the arrow, but in the circle, and off the lines that show what the
	// pointer is lined up with
	spot, plain := image.Rect(604, 303, 607, 306), w.Image()
	glows := func() bool { return differing(w.Image(), plain, spot) == spot.Dx()*spot.Dy() }
	check := func(when string, want bool) {
		t.Helper()
		cursor := s.CursorText
		if want {
			cursor = s.CursorPointer
		}
		lit := glows()
		if got := w.app.cursor.Peek(); lit != want || got != cursor {
			t.Errorf("%s: lit %t, cursor %v; want %t, %v", when, lit, got, want, cursor)
		}
	}
	check("away", false)
	w.play(t, "move 603,308")
	check("close", true)
	w.HoldModifiers(ui.Cmd)
	check("with ctrl", false)
	w.HoldModifiers(0)
	check("without ctrl again", true)
	w.play(t, "move 640,300")
	check("away again", false)
	w.play(t, "move 600,300")
	check("back", true)
	if err := w.Hover("Menu"); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	if glows() {
		t.Error("it is lit while the pointer is over the menu")
	}
}

// TestLookTip takes pictures of a lit end, and of a text being written there.
func TestLookTip(t *testing.T) {
	f := typesetter(t)
	for theme, name := range map[string]string{lightTheme: "go-tip", darkTheme: "go-dark-tip"} {
		w := themed(t, f, theme)
		for _, step := range []string{
			"key a", "drag 400,300 480,340 560,380", "key t", "tap 560,380", `type Hello\nthere`, "key Escape",
			"key a", "drag 700,500 700,400 700,300", "key t", "tap 700,300", "type above", "key Escape",
			"key a", "drag 1000,400 950,420 850,460", "key t", "move 850,460",
		} {
			w.play(t, step)
		}
		w.shoot(t, name)
	}
}
