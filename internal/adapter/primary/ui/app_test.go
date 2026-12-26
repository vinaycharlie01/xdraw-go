package ui

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
)

// TestSave wants the drawing to be kept once it rests, and as the window closes.
func TestSave(t *testing.T) {
	f := typesetter(t)
	const most = saveDelay * 3 / 4
	d := &desk{}
	w := open(t, f, d)
	w.play(t, "key r")
	w.play(t, rectangle)
	w.Advance(most)
	w.play(t, "key ArrowRight")
	w.Advance(most)
	if d.data != nil {
		t.Error("it is kept while it still changes")
	}
	w.Advance(saveDelay)
	if !bytes.Contains(d.data, []byte(`"rectangle"`)) {
		t.Fatal("it isn't kept")
	}
	w.play(t, "key Delete")
	w.Close()
	if bytes.Contains(d.data, []byte(`"rectangle"`)) {
		t.Error("the last change is lost as the window closes")
	}
}

func TestTipFades(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	const hint = "cursor hint"
	shows := func(when string, want bool) {
		t.Helper()
		if _, ok := w.Find(hint); ok != want {
			t.Errorf("%s: shown %t, want %t", when, ok, want)
		}
	}
	w.play(t, "move 600,400")
	w.play(t, "key a")
	shows("at first", true)
	w.Advance(tipShown * 3 / 4)
	w.play(t, "key a") // the next type of arrow
	w.Advance(tipShown * 3 / 4)
	shows("after another one", true)
	w.Advance(tipShown + 2*tipFades)
	shows("in the end", false)
}

// TestOpacity changes it by keyboard.
func TestOpacity(t *testing.T) {
	const name = "Opacity"
	w := open(t, typesetter(t), &desk{})
	w.play(t, "key r")
	w.play(t, rectangle)
	if err := w.Click(name); err != nil {
		t.Fatal(err)
	}
	if !w.Focused("canvas") {
		t.Error("the mouse leaves the keyboard at the slider")
	}
	for range 100 {
		if w.Focused(name) {
			break
		}
		w.Key(0, ui.KeyTab)
	}
	if !w.Focused(name) {
		t.Fatal("Tab doesn't reach the slider")
	}
	for _, tt := range []struct {
		key  ui.Key
		want float64
	}{{ui.KeyRight, 60}, {ui.KeyLeft, 50}, {ui.KeyHome, 0}, {ui.KeyEnd, 100}, {ui.KeyDown, 90}} {
		w.Key(0, tt.key)
		if got := w.app.editor.Elements()[0].Opacity; got != tt.want {
			t.Errorf("key %v: %v, want %v", tt.key, got, tt.want)
		}
	}
	if info, ok := w.AccessByRole(ui.RoleSlider, name); !ok || info.Now != 90 || info.Max != 100 {
		t.Errorf("screen readers get %+v", info)
	}
	w.app.act((*editor.Editor).Undo)()
	w.Frame()
	if info, _ := w.AccessByRole(ui.RoleSlider, name); info.Now != w.app.editor.Style().Opacity {
		t.Errorf("the slider is at %v after undoing, want %v", info.Now, w.app.editor.Style().Opacity)
	}
}

// turned is a photo of a camera that was held upright: white where its top is,
// which is its left side in the file.
func turned(t *testing.T, w, h int) []byte {
	t.Helper()
	photo := image.NewGray(image.Rect(0, 0, w, h))
	for i := range photo.Pix {
		if i%w < w/2 {
			photo.Pix[i] = 0xff
		}
	}
	var file bytes.Buffer
	if err := jpeg.Encode(&file, photo, nil); err != nil {
		t.Fatal(err)
	}
	// EXIF with one entry: the orientation (0x112) is 6, to turn it clockwise
	const exif = "\xff\xe1\x00\x22Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00"
	const start = 2 // of the file, before its first part
	return slices.Concat(file.Bytes()[:start], []byte(exif), file.Bytes()[start:])
}

// TestImagesKept wants images only for as long as they show, and the same
// picture after the pixels of a large one were let go of.
func TestImagesKept(t *testing.T) {
	f := typesetter(t)
	for _, tt := range []struct {
		name  string
		w, h  int
		frees bool // its pixels, once it was drawn
	}{{"small", 128, 64, false}, {"large", 2048, 1024, true}, {"too large", 4800, 400, false}} {
		t.Run(tt.name, func(t *testing.T) {
			url := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(turned(t, tt.w, tt.h))
			if got := decode(url); got.bitmap == nil || got.frees != tt.frees {
				t.Fatalf("decoded %+v", got)
			}
			w := open(t, f, &desk{data: []byte(`{"type":"xdraw","files":{"f":{"id":"f","mimeType":"image/jpeg","dataURL":"` + url + `"}},"elements":[` +
				`{"id":"a","type":"image","fileId":"f","status":"saved","x":500,"y":200,"width":200,"height":400,"opacity":100,"scale":[1,1]}]}`)})
			w.Frame()
			check := func(when string) {
				t.Helper()
				picture := w.Image()
				if top, bottom := picture.RGBAAt(600, 250).R, picture.RGBAAt(600, 550).R; top < 0xf0 || bottom > 0x0f {
					t.Errorf("%s: %x at the top and %x at the bottom", when, top, bottom)
				}
			}
			check("at first")
			w.play(t, "ctrl a") // draws it again
			if kept := w.app.painter.images["f"]; kept == nil || kept.frees {
				t.Errorf("kept %+v", kept)
			}
			check("later")
			w.play(t, "key Delete")
			if n := len(w.app.painter.images); n != 0 {
				t.Errorf("%d images are kept after deleting", n)
			}
			w.play(t, "ctrl z")
			w.play(t, "key Escape")
			check("after undoing")
		})
	}
}

// TestQuiet drags a box, which the toolbar and the panel needn't know of.
func TestQuiet(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	w.play(t, "key r")
	w.play(t, rectangle)
	w.play(t, "press 400,350 420,360")
	before, x := w.app.tick.Peek(), w.app.editor.Elements()[0].X
	w.play(t, "press 440,370 460,380 480,390")
	if moved := w.app.editor.Elements()[0].X != x; !moved || w.app.tick.Peek() != before {
		t.Errorf("moved %t, told %d times", moved, w.app.tick.Peek()-before)
	}
	w.play(t, "let")
	if w.app.tick.Peek() == before {
		t.Error("they aren't told of the end")
	}
}
