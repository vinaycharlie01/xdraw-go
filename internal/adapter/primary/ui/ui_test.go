package ui

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/raster"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor/editortest"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/locale"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
	"github.com/vinaycharlie01/xdraw-go/internal/service"
)

// desk keeps a drawing in memory.
type desk struct {
	data     []byte
	settings map[string]string
}

func (d *desk) Drawing(context.Context) ([]byte, error) {
	if d.data == nil {
		return nil, port.ErrNotFound
	}
	return d.data, nil
}

func (d *desk) SaveDrawing(_ context.Context, data []byte) error {
	d.data = data
	return nil
}

func (d *desk) Setting(_ context.Context, name string) (string, error) {
	value, ok := d.settings[name]
	if !ok {
		return "", port.ErrNotFound
	}
	return value, nil
}

func (d *desk) SaveSetting(_ context.Context, name, value string) error {
	if d.settings == nil {
		d.settings = map[string]string{}
	}
	d.settings[name] = value
	return nil
}

// chooser answers dialogs.
type chooser struct {
	name  string
	open  []byte
	saved map[string][]byte
}

func (c *chooser) Open(context.Context, port.FileKind) (string, []byte, error) {
	if c.open == nil {
		return "", nil, port.ErrCancelled
	}
	return c.name, c.open, nil
}

func (c *chooser) Save(_ context.Context, name string, data []byte) error {
	c.saved[name] = data
	return nil
}

type window struct {
	*ui.Tester
	app     *App
	desk    *desk
	chooser *chooser
	end     geom.Point // where the last step left the pointer
	kept    editor.Modifiers
	clock   *time.Duration // how far the time goes on whenever it is asked for
}

func typesetter(t *testing.T) *fonts.Fonts {
	t.Helper()
	f, err := fonts.New(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func open(t *testing.T, f *fonts.Fonts, d *desk) *window {
	t.Helper()
	texts, err := locale.English()
	if err != nil {
		t.Fatal(err)
	}
	n, now, step := 0, time.Unix(1_700_000_000, 0), 40*time.Millisecond
	c := &chooser{saved: map[string][]byte{}}
	a, err := New(Config{
		Texts: texts, Fonts: f, Desk: d, Chooser: c,
		Exporter: service.NewExporter(f, raster.New(f), func() time.Time { return now }),
		Source: editor.Source{
			ID:     func() string { n++; return "id" + strconv.Itoa(n) },
			Random: func() float64 { n++; return float64(n) },
			Now:    func() time.Time { now = now.Add(step); return now },
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := &window{Tester: ui.NewTester(a.View, editortest.Width, editortest.Height), app: a, desk: d, chooser: c, clock: &step}
	t.Cleanup(w.Close)
	return w
}

var keys = func() map[string]ui.Key {
	out := map[string]ui.Key{}
	for k, name := range special {
		out[name] = k
	}
	for i := range 26 {
		out[string(rune('a'+i))] = ui.KeyA + ui.Key(i)
		out[string(rune('A'+i))] = ui.KeyA + ui.Key(i)
	}
	for i := range 10 {
		out[strconv.Itoa(i)] = ui.Key0 + ui.Key(i)
	}
	return out
}()

func mods(m editor.Modifiers) ui.Modifiers {
	var out ui.Modifiers
	if m.Shift {
		out |= ui.Shift
	}
	if m.Alt {
		out |= ui.Alt
	}
	if m.Ctrl {
		out |= ui.Cmd
	}
	return out
}

func spot(p geom.Point) ui.Point { return ui.Point{X: float32(p[0]), Y: float32(p[1])} }

// label finds the button of a tool by the name in front of its shortcut.
func (w *window) label(t *testing.T, name string) string {
	t.Helper()
	if name == "lock" {
		return w.app.Texts.Text("toolBar.lock") + " — Q"
	}
	for _, b := range buttons {
		if string(b) == name {
			return capitalize(w.app.Texts.Text("toolBar."+name)) + " — " + w.app.shortcut(b)
		}
	}
	t.Fatalf("no button %q", name)
	return ""
}

// panel are the labels of the buttons of the panel, by their names in the cases.
var panel = map[string]string{
	"sharp-arrow": "Sharp arrow", "round-arrow": "Curved arrow", "elbow-arrow": "Elbow arrow", "strokeWidth-bold": "Extra bold", "fontSize-large": "Large",
	"align-left": "Align left", "align-center-x": "Center horizontally", "align-right": "Align right", "distribute-x": "Distribute horizontally",
	"align-top": "Align top", "align-center-y": "Center vertically", "align-bottom": "Align bottom", "distribute-y": "Distribute vertically",
	"break-polygon": "Break polygon", "sloppiness-architect": "Architect", "color-top-pick-#ffc9c9": "Background #ffc9c9", "color-top-pick-#b2f2bb": "Background #b2f2bb", "color-top-pick-transparent": "Background transparent",
}

// settings are the labels of what is in the menu, by their names in the cases.
var settings = map[string]string{
	"arrowBinding": "Arrow binding", "midpointSnapping": "Snap to midpoints",
	"boxSelection-contain": "Select on: Wrap", "boxSelection-overlap": "Select on: Overlap", "unlockAllElements": "Unlock all",
}

// chooseHead opens the picker of an end, picks an arrowhead and closes it.
func (w *window) chooseHead(t *testing.T, end string, head element.Arrowhead) {
	t.Helper()
	i := slices.IndexFunc(allHeads, func(c headChoice) bool { return c.head == head })
	if i < 0 {
		t.Fatalf("no arrowhead %q", head)
	}
	click := func(label string) {
		if err := w.Click(label); err != nil {
			t.Fatal(err)
		}
		w.Frame()
	}
	click(end)
	if i >= len(commonHeads) && !w.app.more.Peek() {
		click("More options")
	}
	click(w.app.Texts.Text("labels.arrowhead_" + allHeads[i].label))
	click(end)
}

// click clicks what has a label. The end of the panel has to be scrolled to.
func (w *window) click(t *testing.T, label string) {
	t.Helper()
	if w.Click(label) == nil {
		return
	}
	w.app.scrolled.ScrollTo(0, w.app.scrolled.MaxY())
	w.Frame()
	if err := w.Click(label); err != nil {
		t.Fatal(err)
	}
}

// play does a step with the mouse or keyboard.
func (w *window) play(t *testing.T, step string) {
	t.Helper()
	s, err := editortest.Parse(step)
	if err != nil {
		t.Fatal(err)
	}
	if s.Keep(&w.kept) {
		w.HoldModifiers(mods(w.kept))
		w.Frame()
		return
	}
	held, kept := mods(s.With(w.kept)), mods(w.kept)
	move := func(points []geom.Point) {
		w.HoldModifiers(held)
		for _, p := range points {
			w.end = p
			w.MoveTo(spot(p))
		}
	}
	press := func(points []geom.Point, clicks int) {
		move(points[:1])
		w.PressButton(spot(points[0]), 0, clicks)
		move(points[1:])
	}
	release := func() {
		w.Release(spot(w.end))
		w.HoldModifiers(kept)
	}
	drag := func(points []geom.Point, clicks int) {
		press(points, clicks)
		release()
	}
	switch s.Verb {
	case "click":
		if err := w.Click(w.label(t, s.What)); err != nil {
			t.Fatal(err)
		}
	case "choose":
		if end, head, ok := editortest.Head(s.What); ok {
			w.chooseHead(t, end, head)
			break
		}
		if name, ok := settings[s.What]; ok {
			for _, label := range []string{"Menu", name, "Menu"} {
				if label == "Menu" && w.app.menu.Peek() == "" && s.What == "unlockAllElements" && !w.app.editor.CanUnlockAll() {
					break // it closed the menu
				}
				if err := w.Click(label); err != nil {
					t.Fatal(err)
				}
				w.Frame()
			}
			break
		}
		name, ok := panel[s.What]
		if !ok {
			t.Fatalf("no button %q", s.What)
		}
		w.click(t, name)
	case "key":
		key, ok := keys[s.What]
		if !ok {
			t.Fatalf("no key %q", s.What)
		}
		w.Key(held, key)
	case "type":
		w.Type(s.What)
	case "hold":
		w.KeyPress(held, ui.KeySpace)
	case "release":
		w.KeyRelease(held, ui.KeySpace)
	case "tap", "drag":
		drag(s.Points, 1)
	case "press":
		press(s.Points, 1)
		w.HoldModifiers(kept)
	case "drop":
		move(s.Points)
		release()
	case "let":
		release()
	case "double":
		drag(s.Points, 1)
		drag(s.Points, 2)
	case "move":
		move(s.Points)
		w.HoldModifiers(kept)
	case "wheel":
		w.Wheel(spot(s.Points[0]), float32(s.Points[1][0]), float32(s.Points[1][1]), true, held)
	default:
		t.Fatalf("unknown step %q", step)
	}
	w.Frame()
}

// TestCases does with the mouse and keyboard what was done in the React app,
// and wants the same drawing, the same selection and the same hint.
func TestCases(t *testing.T) {
	f := typesetter(t)
	editortest.Run(t, func(t *testing.T, c editortest.Case) {
		w := open(t, f, &desk{})
		for _, step := range c.Steps {
			w.play(t, step)
		}
		w.MoveTo(spot(editortest.End))
		w.Frame()
		editortest.Check(t, w.app.editor, c.Want)
		if got := w.app.hint(); got != c.Want.Hint {
			t.Errorf("hint %q, want %q", got, c.Want.Hint)
		}
		if u := w.Untracked(); len(u) > 0 {
			t.Errorf("untracked reads: %v", u)
		}
	})
}

// shoot writes a picture of the window, for looking at, if XDRAW_SHOTS is set.
func (w *window) shoot(t *testing.T, name string) {
	t.Helper()
	folder := os.Getenv("XDRAW_SHOTS")
	if folder == "" {
		return
	}
	w.Advance(100 * time.Millisecond)
	file, err := os.Create(filepath.Join(folder, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(png.Encode(file, w.Image()), file.Close()); err != nil {
		t.Fatal(err)
	}
}

// TestEditPoints starts editing the points of a line with the button in the panel.
func TestEditPoints(t *testing.T) {
	for _, tt := range []struct{ name, step, button string }{
		{"line", "key l", "Edit line"},
		{"arrow", "key a", "Edit arrow"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, typesetter(t), &desk{})
			w.play(t, tt.step)
			w.play(t, "drag 500,300 600,350 700,400")
			if err := w.Click(tt.button); err != nil {
				t.Fatal(err)
			}
			w.Frame()
			if w.app.editor.Edited() == nil {
				t.Fatal("the points aren't edited")
			}
			if err := w.Click(tt.button); err == nil {
				t.Error("the button is still there")
			}
			w.play(t, "tap 500,300")
			if got := w.app.editor.Picked(); len(got) != 1 {
				t.Errorf("picked %v, want one point", got)
			}
		})
	}
}

// TestLook takes pictures of what the cases can't check. They are written to
// the folder XDRAW_SHOTS names, for comparing with the React app by eye.
func TestLook(t *testing.T) {
	f := typesetter(t)
	arrow := []string{"key a", "drag 500,300 600,350 700,400"}
	crooked := []string{"key l", "tap 300,300", "move 400,200", "tap 400,200", "move 500,300", "tap 500,300", "move 600,250", "tap 600,250", "key Escape"}
	crooked = crooked[:len(crooked):len(crooked)] // each case adds its own steps
	for _, tt := range []struct {
		name  string
		steps []string
	}{
		{"empty", nil},
		{"rectangle", []string{"key r", "drag 400,300 500,350 600,420"}},
		{"scene", []string{
			"key r", "drag 300,150 400,200 480,260", "click ellipse", "drag 550,150 600,200 730,260", "click diamond", "drag 800,150 900,200 980,300",
			"click arrow", "drag 480,205 500,205 548,205", "key l", "drag 300,350 350,380 480,420", "key p", "drag 550,350 580,400 620,340 660,420 720,360",
			"click selection", "double 390,205", "type Hello world", "key Escape", "click stickynote", "tap 900,480", "type Buy milk", "key Escape",
			"click text", "tap 320,560", "type Text in Go\\nsecond line", "key Escape", "ctrl a", "ctrl g",
		}},
		{"arrow", arrow},
		{"grid", []string{"ctrl '", "key r", "drag 400,300 500,350 600,420"}},
		{"grid zoomed out", []string{"ctrl '", "ctrl -", "ctrl -", "ctrl -", "ctrl -", "ctrl -", "ctrl -"}},
		{"grid zoomed in", []string{"ctrl '", "ctrl =", "ctrl =", "ctrl =", "ctrl =", "ctrl =", "wheel 640,400 13,17"}},
		{"locked", []string{"key r", "drag 400,300 500,350 600,420", "ctrl+shift l"}},
		{"locked selected", []string{"key r", "drag 400,300 500,350 600,420", "ctrl+shift l", "ctrl a"}},
		{"target", []string{"key f", "drag 500,200 600,300 800,500", "key r", "choose color-top-pick-#ffc9c9", "drag 300,200 350,230 400,260", "press 350,230 500,250 580,300"}},
		{"enclosed", []string{"key r", "drag 300,200 350,230 400,260", "key r", "drag 450,200 500,230 550,260", "key f", "press 250,150 500,300 600,350"}},
		{"typing", []string{"click text", "tap 320,360", "type Hello there"}},
		{"line", []string{"key l", "tap 300,200", "move 400,300", "tap 400,300", "move 500,250", "tap 500,250", "key Escape"}},
		{"points", append(crooked, "ctrl Enter")},
		{"points picked", append(crooked, "ctrl Enter", "tap 400,200", "shift+tap 500,300")},
		{"points hover", append(crooked, "ctrl Enter", "move 500,300")},
		{"points polygon", []string{"key l", "tap 300,300", "move 400,200", "tap 400,200", "move 500,300", "tap 500,300", "move 300,300", "tap 300,300", "ctrl Enter", "tap 300,300"}},
		{"points box", append(crooked, "ctrl Enter", "shift+press 413,201 450,260 550,340")},
		{"polygon", []string{"key l", "tap 300,300", "move 400,200", "tap 400,200", "move 500,300", "tap 500,300", "key Escape", "choose color-top-pick-#ffc9c9", "move 800,650"}},
		{"box", []string{"key r", "drag 400,300 500,350 600,420", "click selection", "drag 300,250 400,300 500,500"}},
		{"lasso", []string{"key r", "choose color-top-pick-#ffc9c9", "drag 400,250 500,300 580,380", "key r", "drag 700,280 750,320 820,400", "click selection", "press 320,180 600,180 900,180 900,480 320,480 320,180"}},
		{"guides move", []string{"key r", "drag 300,250 350,300 400,330", "key r", "drag 600,500 650,530 720,560", "alt s", "press 660,530 640,520 463,363"}},
		{"guides gap", []string{
			"key r", "drag 400,350 450,380 500,410", "key r", "drag 600,350 650,380 700,410", "key r", "drag 900,600 930,620 960,640", "alt s",
			"press 930,620 920,610 833,365",
		}},
		{"guides gap down", []string{
			"key r", "drag 400,240 450,270 500,300", "key r", "drag 400,400 450,430 500,460", "key r", "drag 900,600 930,620 960,640", "alt s",
			"press 930,620 920,610 475,353",
		}},
		{"guides crosshair", []string{"key r", "drag 300,250 350,300 400,330", "alt s", "key r", "move 500,400", "move 404,335"}},
		{"guides draw", []string{"key r", "drag 300,250 350,300 400,330", "alt s", "key r", "press 600,500 500,450 404,335 404,334"}},
		{"guides resize zoom", []string{"key r", "drag 500,350 550,400 580,420", "ctrl =", "ctrl =", "ctrl =", "ctrl =", "ctrl =", "key r", "drag 600,500 650,530 720,560", "alt s", "press 724,564 740,590 800,660 547,454 547,455"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			for _, step := range tt.steps {
				w.play(t, step)
			}
			w.shoot(t, "go-"+tt.name)
		})
	}
	for _, end := range []string{startPicker, endPicker} {
		t.Run(end, func(t *testing.T) {
			w := open(t, f, &desk{})
			for _, step := range arrow {
				w.play(t, step)
			}
			for _, label := range []string{end, "More options"} {
				if err := w.Click(label); err != nil {
					t.Fatal(err)
				}
				w.Frame()
			}
			w.shoot(t, "go-"+end)
		})
	}
	for _, tt := range []struct {
		name  string
		steps []string
		click []string
	}{
		{"scene", []string{
			"key r", "drag 300,150 400,200 480,260", "choose color-top-pick-#ffc9c9", "click ellipse", "drag 550,150 600,200 730,260",
			"click arrow", "drag 480,205 500,205 548,205", "key p", "drag 550,350 580,400 620,340 660,420 720,360",
			"click stickynote", "tap 900,480", "type Buy milk", "key Escape", "key f", "drag 800,150 900,250 1000,330",
		}, nil},
		{"selected", []string{"key r", "drag 400,300 500,350 600,420"}, nil},
		{"arrow", arrow, nil},
		{"arrowhead", arrow, []string{endPicker, "More options"}},
		{"points", append(crooked, "ctrl Enter", "tap 400,200"), nil},
		{"typing", []string{"click text", "tap 320,360", "type Hello there"}, nil},
		{"picker", []string{"key r"}, []string{"Stroke"}},
		{"guides", []string{"key r", "drag 300,250 350,300 400,330", "key r", "drag 600,500 650,530 720,560", "alt s", "press 660,530 640,520 463,363"}, nil},
		{"menu", nil, []string{"Menu"}},
		{"grid", []string{"ctrl '", "key r", "drag 400,300 500,350 600,420", "ctrl+shift l"}, nil},
		{"target", []string{"key f", "drag 500,200 600,300 800,500", "key r", "drag 300,200 350,230 400,260", "press 300,230 500,250 580,300"}, nil},
		{"more", nil, []string{"More tools"}},
	} {
		t.Run("dark "+tt.name, func(t *testing.T) {
			w := themed(t, f, darkTheme)
			for _, step := range tt.steps {
				w.play(t, step)
			}
			for _, label := range tt.click {
				if err := w.Click(label); err != nil {
					t.Fatal(err)
				}
				w.Frame()
			}
			w.shoot(t, "go-dark-"+tt.name)
		})
	}
	for _, menu := range []string{"Menu", "More tools"} {
		t.Run(menu, func(t *testing.T) {
			w := open(t, f, &desk{})
			if err := w.Click(menu); err != nil {
				t.Fatal(err)
			}
			w.shoot(t, "go-"+menu)
		})
	}
}

const (
	rectangle = "drag 400,300 500,350 600,420"
	onePixel  = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
)

// TestPointer wants what shows at the pointer: the cursor, and the icon of a
// line that a key picked.
func TestPointer(t *testing.T) {
	f := typesetter(t)
	sharp := []string{"key a", "key a", "key a", "drag 300,300 400,300 500,300"}
	elbow := []string{"key a", "key a", "drag 300,300 400,400 500,500"}
	labelled := slices.Clip(append(slices.Clone(sharp), "key Enter", "type Hello world", "key Escape"))
	bound := []string{"key r", "drag 500,250 600,300 700,350", "key a", "key a", "drag 300,300 400,300 495,300"}
	for _, tt := range []struct {
		name  string
		steps []string
		want  s.CursorShape
		icon  string
	}{
		{"nothing", []string{"move 600,600"}, s.CursorDefault, ""},
		{"line by letter", []string{"move 600,600", "key l"}, s.CursorCrosshair, "line"},
		{"line by digit", []string{"move 600,600", "key a", "key 6"}, s.CursorCrosshair, "line"},
		{"line soon after an arrow", []string{"move 600,600", "key a", "key l"}, s.CursorCrosshair, "arrow-round"},
		{"arrow", []string{"move 600,600", "key a"}, s.CursorCrosshair, "arrow-round"},
		{"elbow arrow", []string{"move 600,600", "key a", "key a"}, s.CursorCrosshair, "arrow-elbow"},
		{"sharp arrow", []string{"move 600,600", "key a", "key a", "key a"}, s.CursorCrosshair, "arrow-sharp"},
		{"shapes have none", []string{"move 600,600", "key r"}, s.CursorCrosshair, ""},
		{"pressing hides it", []string{"move 600,600", "key a", "tap 300,300"}, s.CursorCrosshair, ""},
		{"nobody knows where", []string{"key a"}, s.CursorCrosshair, ""},
		{"over an arrow", append(sharp, "move 350,300"), s.CursorMove, ""},
		{"over its end", append(sharp, "move 503,300"), s.CursorPointer, ""},
		{"over its middle", append(sharp, "move 400,302"), s.CursorPointer, ""},
		{"beside it", append(sharp, "move 400,360"), s.CursorDefault, ""},
		{"over a part of an elbow arrow", append(elbow, "move 400,400"), s.CursorPointer, ""},
		{"over an elbow arrow", append(elbow, "move 400,350"), s.CursorMove, ""},
		{"over a label", append(labelled, "move 440,300"), s.CursorGrab, ""},
		{"over the middle below a label", append(labelled, "move 400,300"), s.CursorPointer, ""},
		{"over a label that isn't selected", append(labelled, "key Escape", "move 440,300"), s.CursorMove, ""},
		{"dragging a label", append(labelled, "press 440,300 420,300"), s.CursorGrabbing, ""},
		{"pressing a label", append(labelled, "press 440,300"), s.CursorGrab, ""},
		{"over a bound elbow arrow", append(bound, "move 350,300"), s.CursorDefault, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			for _, step := range tt.steps {
				w.play(t, step)
			}
			w.Frame()
			if got := w.app.cursor.Peek(); got != tt.want {
				t.Errorf("cursor %v, want %v", got, tt.want)
			}
			if got := w.app.tip.icon.Peek(); got != tt.icon {
				t.Errorf("icon %q, want %q", got, tt.icon)
			}
		})
	}
}

// TestBeside wants an element next to the pointer to stay in the window.
func TestBeside(t *testing.T) {
	for _, tt := range []struct {
		name               string
		at, size, room, to float32
	}{
		{"after", 100, 28, 800, 116},
		{"before at the edge", 780, 28, 800, 736},
		{"just fits", 756, 28, 800, 772},
		{"no room at all", 5, 28, 20, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := beside(tt.at, tt.size, tt.room); got != tt.to {
				t.Errorf("got %v, want %v", got, tt.to)
			}
		})
	}
}

// TestActions uses the panel, the menus and the files.
func TestActions(t *testing.T) {
	f := typesetter(t)
	pixel, err := base64.StdEncoding.DecodeString(onePixel)
	if err != nil {
		t.Fatal(err)
	}
	holding, err := drawing.Embed(pixel, []byte(`{"type":"xdraw","elements":[{"id":"a","type":"ellipse","width":50,"height":40}]}`))
	if err != nil {
		t.Fatal(err)
	}
	insert := []string{"More tools", "Insert image"}
	kinds := func(w *window) string {
		var all []string
		for _, e := range w.app.editor.Elements() {
			all = append(all, string(e.Type))
		}
		return strings.Join(all, " ")
	}
	drawn := []string{"key r", rectangle}
	first := func(e *editor.Editor) *element.Element { return e.Elements()[0] }
	for _, tt := range []struct {
		name  string
		steps []string
		file  []byte   // the user opens
		click []string // labels
		then  []string // steps after the clicks
		want  func(w *window) (got, want any)
	}{
		{"stroke", drawn, nil, []string{"Stroke #e03131"}, nil, func(w *window) (any, any) { return first(w.app.editor).StrokeColor, "#e03131" }},
		{"background", drawn, nil, []string{"Background #ffc9c9"}, nil, func(w *window) (any, any) { return first(w.app.editor).BackgroundColor, "#ffc9c9" }},
		{"fill", drawn, nil, []string{"Background #ffc9c9", "Hachure"}, nil, func(w *window) (any, any) { return first(w.app.editor).FillStyle, "hachure" }},
		{"no fill without a background", drawn, nil, nil, nil, func(w *window) (any, any) { return w.HasText("Fill"), false }},
		{"width", drawn, nil, []string{"Extra bold"}, nil, func(w *window) (any, any) { return first(w.app.editor).StrokeWidth, 4.0 }},
		{"dashes", drawn, nil, []string{"Dashed"}, nil, func(w *window) (any, any) { return first(w.app.editor).StrokeStyle, "dashed" }},
		{"sloppiness", drawn, nil, []string{"Cartoonist"}, nil, func(w *window) (any, any) { return first(w.app.editor).Roughness, 2.0 }},
		{"sharp edges", drawn, nil, []string{"Sharp"}, nil, func(w *window) (any, any) { return first(w.app.editor).Roundness == nil, true }},
		{"arrow type", []string{"key a", "drag 300,300 400,400 500,500"}, nil, []string{"Elbow arrow"}, nil, func(w *window) (any, any) { return first(w.app.editor).Elbowed, true }},
		{"no arrowheads for lines", []string{"key l", "drag 300,300 400,400 500,500"}, nil, nil, nil, func(w *window) (any, any) { return w.HasText("Arrowheads"), false }},
		{"no edges for arrows", []string{"key a", "drag 300,300 400,400 500,500"}, nil, nil, nil, func(w *window) (any, any) { return w.HasText("Edges"), false }},
		{"no arrow type for lines", []string{"key l", "drag 300,300 400,400 500,500"}, nil, nil, nil, func(w *window) (any, any) { return w.HasText("Arrow type"), false }},
		{"panel after turning", []string{"key r", rectangle, "drag 500,280 600,360 640,360"}, nil, []string{"Dashed"}, nil, func(w *window) (any, any) { return first(w.app.editor).StrokeStyle, "dashed" }},
		{"opacity", drawn, nil, []string{"Opacity"}, nil, func(w *window) (any, any) { return first(w.app.editor).Opacity, 50.0 }},
		{"font size", []string{"click text", "tap 320,360", "type Hi", "key Escape"}, nil, []string{"Large"}, nil, func(w *window) (any, any) { return first(w.app.editor).FontSize, 28.0 }},
		{"style while typing", []string{"click text", "tap 320,360", "type Hi"}, nil, []string{"Code"}, nil, func(w *window) (any, any) { return first(w.app.editor).FontFamily, font.ComicShanns }},
		{"duplicate", drawn, nil, []string{"Duplicate"}, nil, func(w *window) (any, any) { return len(w.app.editor.Elements()), 2 }},
		{"delete", drawn, nil, []string{"Delete"}, nil, func(w *window) (any, any) { return len(w.app.editor.Elements()), 0 }},
		{"group", []string{"key r", rectangle, "key r", "drag 700,300 800,400", "ctrl a"}, nil, []string{"Group selection"}, nil, func(w *window) (any, any) { return len(first(w.app.editor).GroupIDs), 1 }},
		{"ungroup", []string{"key r", rectangle, "key r", "drag 700,300 800,400", "ctrl a", "ctrl g"}, nil, []string{"Ungroup selection"}, nil, func(w *window) (any, any) { return len(first(w.app.editor).GroupIDs), 0 }},
		{"send to back", []string{"key r", rectangle, "key o", "drag 700,300 800,400"}, nil, []string{"Send to back"}, nil, func(w *window) (any, any) { return first(w.app.editor).Type, element.Ellipse }},
		{"undo", drawn, nil, []string{"Undo"}, nil, func(w *window) (any, any) { return len(w.app.editor.Elements()), 0 }},
		{"redo", drawn, nil, []string{"Undo", "Redo"}, nil, func(w *window) (any, any) { return len(w.app.editor.Elements()), 1 }},
		{"zoom", nil, nil, []string{"Zoom in", "Zoom in", "Zoom out"}, nil, func(w *window) (any, any) { return w.app.editor.View().Zoom, 1.1 }},
		{"reset zoom", nil, nil, []string{"Zoom in", "Reset zoom"}, nil, func(w *window) (any, any) { return w.app.editor.View().Zoom, 1.0 }},
		{"keys after a button", drawn, nil, []string{"Dashed"}, []string{"key Delete"}, func(w *window) (any, any) { return len(w.app.editor.Elements()), 0 }},
		{"clear", drawn, nil, []string{"Menu", "Reset the canvas"}, nil, func(w *window) (any, any) { return len(w.app.editor.Elements()), 0 }},
		{"canvas", nil, nil, []string{"Menu", "Canvas background #f5faff"}, nil, func(w *window) (any, any) { return w.app.editor.Background(), "#f5faff" }},
		{"frame", nil, nil, []string{"More tools", "Frame tool"}, []string{"drag 400,300 600,420"}, func(w *window) (any, any) { return first(w.app.editor).Type, element.Frame }},
		{"save", drawn, nil, []string{"Menu", "Save to..."}, nil, func(w *window) (any, any) {
			return bytes.Contains(w.chooser.saved["drawing.xdraw"], []byte(`"rectangle"`)), true
		}},
		{"export", drawn, nil, []string{"Menu", "Export image...", "Export to SVG"}, nil, func(w *window) (any, any) {
			return bytes.HasPrefix(bytes.TrimSpace(w.chooser.saved["drawing.svg"]), []byte("<svg")), true
		}},
		{"open", drawn, []byte(`{"type":"xdraw","elements":[]}`), []string{"Menu", "Open"}, nil, func(w *window) (any, any) { return len(w.app.editor.Elements()), 0 }},
		{"open nothing", drawn, nil, []string{"Menu", "Open"}, nil, func(w *window) (any, any) { return w.app.message.Peek(), "" }},
		{"open something else", drawn, []byte("hello"), []string{"Menu", "Open"}, nil, func(w *window) (any, any) {
			return strings.HasPrefix(w.app.message.Peek(), "a: ") && len(w.app.editor.Elements()) == 1, true
		}},
		{"insert an image", nil, pixel, insert, nil, func(w *window) (any, any) { return first(w.app.editor).Type, element.Image }},
		{"insert an image with a drawing", drawn, holding, insert, nil, func(w *window) (any, any) { return kinds(w), "rectangle image" }},
		{"insert something else", drawn, []byte("hello"), insert, nil, func(w *window) (any, any) {
			return kinds(w) + ", " + w.app.message.Peek(), "rectangle, a: Unsupported file type."
		}},
		{"open an image with its drawing", drawn, holding, []string{"Menu", "Open"}, nil, func(w *window) (any, any) { return kinds(w) + w.app.message.Peek(), "ellipse" }},
		{"open an image without a drawing", drawn, pixel, []string{"Menu", "Open"}, nil, func(w *window) (any, any) {
			return kinds(w) + ", " + w.app.message.Peek(), "rectangle, a: Scene couldn't be restored from this image file"
		}},
		{"open a photo", drawn, []byte("\xff\xd8\xff\xe0"), []string{"Menu", "Open"}, nil, func(w *window) (any, any) {
			return kinds(w) + ", " + w.app.message.Peek(), "rectangle, a: Scene couldn't be restored from this image file"
		}},
		{"copy and paste", drawn, nil, nil, []string{"ctrl c", "move 900,600", "ctrl v"}, func(w *window) (any, any) {
			all := w.app.editor.Elements()
			return fmt.Sprint(len(all), all[len(all)-1].X, all[len(all)-1].Y), "2 800 540"
		}},
		{"cut and paste", drawn, nil, nil, []string{"ctrl x", "move 900,600", "ctrl v"}, func(w *window) (any, any) { return len(w.app.editor.Elements()), 1 }},
		{"copy styles", drawn, nil, nil, []string{"ctrl+alt c"}, func(w *window) (any, any) { return w.app.message.Peek(), "Copied styles." }},
		{"copy styles and deselect", drawn, nil, nil, []string{"ctrl+alt c", "key Escape"}, func(w *window) (any, any) { return len(w.app.editor.Selection()), 0 }},
		{"snap to objects", nil, nil, []string{"Menu", "Snap to objects"}, nil, func(w *window) (any, any) { return w.app.editor.Snapping(), true }},
		{"snap to objects and back", nil, nil, []string{"Menu", "Snap to objects", "Snap to objects"}, nil, func(w *window) (any, any) { return w.app.editor.Snapping(), false }},
		{"arrow binding", nil, nil, []string{"Menu", "Arrow binding"}, nil, func(w *window) (any, any) { return w.app.editor.Binding(), false }},
		{"arrow binding and back", nil, nil, []string{"Menu", "Arrow binding", "Arrow binding"}, nil, func(w *window) (any, any) { return w.app.editor.Binding(), true }},
		{"snap to midpoints", nil, nil, []string{"Menu", "Snap to midpoints"}, nil, func(w *window) (any, any) { return w.app.editor.Midpoints(), false }},
		{"keeps the settings of arrows", nil, nil, []string{"Menu", "Arrow binding", "Snap to midpoints"}, nil, func(w *window) (any, any) {
			w.app.Keep()
			next := open(t, f, w.desk).app.editor
			return next.Binding() || next.Midpoints(), false
		}},
		{"grid", nil, nil, []string{"Menu", "Toggle grid", "Menu"}, []string{"key r", "drag 303,207 414,269"}, func(w *window) (any, any) {
			el := first(w.app.editor)
			return [4]float64{el.X, el.Y, el.Width, el.Height}, [4]float64{300, 200, 120, 60}
		}},
		{"unlocks what was clicked", append(drawn, "ctrl+shift l"), nil, []string{"Unlock"}, nil, func(w *window) (any, any) { return first(w.app.editor).Locked, false }},
		{"unlocks all", append(drawn, "ctrl+shift l", "key Escape"), nil, []string{"Menu", "Unlock all"}, nil, func(w *window) (any, any) { return first(w.app.editor).Locked, false }},
		{"keeps what a box selects", nil, nil, []string{"Menu", "Select on: Overlap"}, nil, func(w *window) (any, any) {
			w.app.Keep()
			return open(t, f, w.desk).app.editor.Touching(), true
		}},
		{"keeps snapping", append(drawn, "alt s"), nil, nil, nil, func(w *window) (any, any) {
			w.app.Keep()
			return open(t, f, w.desk).app.editor.Snapping(), true
		}},
		{"kept", drawn, nil, nil, nil, func(w *window) (any, any) {
			w.app.Keep()
			return len(open(t, f, w.desk).app.editor.Elements()), 1
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			w.chooser.name, w.chooser.open = "a", tt.file
			for _, step := range tt.steps {
				w.play(t, step)
			}
			for _, label := range tt.click {
				w.click(t, label)
				w.Frame()
			}
			for _, step := range tt.then {
				w.play(t, step)
			}
			if got, want := tt.want(w); got != want {
				t.Errorf("%v, want %v", got, want)
			}
		})
	}
}
