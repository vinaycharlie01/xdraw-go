package ui

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
)

// The three buttons of the menu.
const (
	lightButton, darkButton, systemButton = "Light mode - Shift+Alt+D", "Dark mode - Shift+Alt+D", "System mode"
)

func themed(t *testing.T, f *fonts.Fonts, theme string) *window {
	t.Helper()
	d := &desk{}
	if theme != "" {
		d.settings = map[string]string{themeSetting: theme}
	}
	return open(t, f, d)
}

func TestTheme(t *testing.T) {
	const toggle = "alt+shift d"
	f := typesetter(t)
	for _, tt := range []struct {
		name   string
		kept   string
		system bool     // whether that is dark
		steps  []string // keys, or buttons of the menu
		dark   bool
		chosen string // is kept; "" for nothing
	}{
		{"light at first", "", true, nil, false, ""},
		{"kept light", lightTheme, true, nil, false, lightTheme},
		{"kept dark", darkTheme, false, nil, true, darkTheme},
		{"kept, unknown", "blue", true, nil, false, "blue"},
		{"dark system", systemTheme, true, nil, true, systemTheme},
		{"light system", systemTheme, false, nil, false, systemTheme},
		{"to dark", "", false, []string{toggle}, true, darkTheme},
		{"and back", "", false, []string{toggle, toggle}, false, lightTheme},
		{"away from a dark system", systemTheme, true, []string{toggle}, false, lightTheme},
		{"away from a light system", systemTheme, false, []string{toggle}, true, darkTheme},
		{"not with ctrl", "", false, []string{"ctrl+alt+shift d"}, false, ""},
		{"not with alt alone", "", false, []string{"alt d"}, false, ""},
		{"not while typing", "", false, []string{"click text", "tap 320,360", toggle}, false, ""},
		{"dark button", "", false, []string{darkButton}, true, darkTheme},
		{"light button", darkTheme, true, []string{lightButton}, false, lightTheme},
		{"system button", lightTheme, true, []string{systemButton}, true, systemTheme},
		{"one button after the other", "", false, []string{darkButton, systemButton, darkButton, lightButton}, false, lightTheme},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := themed(t, f, tt.kept)
			w.SetDark(tt.system)
			for _, step := range tt.steps {
				if step != lightButton && step != darkButton && step != systemButton {
					w.play(t, step)
					continue
				}
				if w.app.menu.Peek() != mainMenu { // it stays open
					if err := w.Click("Menu"); err != nil {
						t.Fatal(err)
					}
				}
				if err := w.Click(step); err != nil {
					t.Fatal(err)
				}
			}
			if got := w.app.dark(); got != tt.dark {
				t.Errorf("dark: %v, want %v", got, tt.dark)
			}
			if got := w.desk.settings[themeSetting]; got != tt.chosen {
				t.Errorf("kept %q, want %q", got, tt.chosen)
			}
		})
	}
}

func TestThemeFollowsSystem(t *testing.T) {
	f := typesetter(t)
	for _, tt := range []struct {
		theme string
		want  [3]bool // with a system that is dark, light and dark again
	}{
		{lightTheme, [3]bool{}},
		{darkTheme, [3]bool{true, true, true}},
		{systemTheme, [3]bool{true, false, true}},
	} {
		t.Run(tt.theme, func(t *testing.T) {
			w := themed(t, f, tt.theme)
			for i, want := range tt.want {
				w.SetDark(i%2 == 0)
				if got := w.app.dark(); got != want {
					t.Errorf("change %d: dark is %v, want %v", i, got, want)
				}
			}
		})
	}
}

// TestThemeTellsSystem checks that the frame of the window goes along.
func TestThemeTellsSystem(t *testing.T) {
	w := themed(t, typesetter(t), darkTheme)
	var told []string
	w.app.Appearance = func(theme string) { told = append(told, theme) }
	for _, theme := range []string{systemTheme, lightTheme} {
		w.app.setTheme(theme)
		w.Frame()
	}
	if len(told) != 2 || told[0] != systemTheme || told[1] != lightTheme {
		t.Errorf("told %q", told)
	}
}

// TestThemeOfDrawing switches with a drawing that is on the canvas already, so
// that its paths are kept from the other theme.
func TestThemeOfDrawing(t *testing.T) {
	w := themed(t, typesetter(t), "")
	for _, step := range []string{
		"key r", "drag 300,200 350,250 400,300", "choose color-top-pick-#ffc9c9", "click stickynote", "tap 700,400", "key Escape", "key r",
	} {
		w.play(t, step)
	}
	saved := func() []byte {
		data, err := w.app.editor.Keep()
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := saved()
	// The dark ones are what applyDarkModeFilter returns.
	places := []struct {
		name        string
		x, y        int
		light, dark color.RGBA
	}{
		{"canvas", 1100, 600, color.RGBA{255, 255, 255, 255}, color.RGBA{18, 18, 18, 255}},
		{"rectangle", 350, 250, color.RGBA{255, 201, 201, 255}, color.RGBA{90, 44, 44, 255}},
		{"no background, a square", 30, 180, color.RGBA{235, 235, 235, 255}, color.RGBA{32, 32, 38, 255}}, // a browser cuts the 37.8 to 37
		{"bar", 460, 20, color.RGBA{255, 255, 255, 255}, color.RGBA{35, 35, 41, 255}},
	}
	for i, dark := range []bool{false, true, false} {
		if i > 0 {
			w.play(t, "alt+shift d")
		}
		img := w.Image()
		for _, p := range places {
			want := p.light
			if dark {
				want = p.dark
			}
			if got := img.RGBAAt(p.x, p.y); got != want {
				t.Errorf("dark %v: %s is %v, want %v", dark, p.name, got, want)
			}
		}
	}
	if !bytes.Equal(before, saved()) {
		t.Error("the theme changed the drawing")
	}
}

func TestTogglesTheme(t *testing.T) {
	for _, tt := range []struct {
		key  string
		mods editor.Modifiers
		want bool
	}{
		{"d", editor.Modifiers{Alt: true, Shift: true}, true},
		{"d", editor.Modifiers{Alt: true, Shift: true, Ctrl: true}, false},
		{"d", editor.Modifiers{Alt: true}, false},
		{"d", editor.Modifiers{Shift: true}, false},
		{"d", editor.Modifiers{}, false},
		{"e", editor.Modifiers{Alt: true, Shift: true}, false},
	} {
		if got := togglesTheme(tt.key, tt.mods); got != tt.want {
			t.Errorf("%s with %+v: %v, want %v", tt.key, tt.mods, got, tt.want)
		}
	}
}
