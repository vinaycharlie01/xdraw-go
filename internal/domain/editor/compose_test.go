package editor_test

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor/editortest"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/paritytest"
)

// composed is a drawing of a and b with an arrow between them, a note, and a
// text in a frame.
func composed(t *testing.T) *editor.Editor {
	t.Helper()
	e := newEditor(paritytest.Ruler{})
	err := e.Step(func() error {
		return put(e,
			editor.Draft{ID: "a", Type: element.Rect, Width: 100, Height: 60, Text: "One"},
			editor.Draft{ID: "b", Type: element.Ellipse, At: geom.Point{300, 0}, Width: 100, Height: 60},
			editor.Draft{ID: "ab", Type: element.Arrow, From: "a", To: "b", Text: "goes"},
			editor.Draft{ID: "note", Type: element.StickyNote, At: geom.Point{0, 200}, Width: 200, Height: 200, Text: "Milk"},
			editor.Draft{ID: "text", Type: element.Text, At: geom.Point{320, 220}, Text: "Words"},
			editor.Draft{ID: "frame", Type: element.Frame, At: geom.Point{300, 200}, Width: 300, Height: 200, Text: "Name"},
		)
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func put(e *editor.Editor, drafts ...editor.Draft) error {
	for _, d := range drafts {
		if _, err := e.Put(d); err != nil {
			return err
		}
	}
	return nil
}

func saved(t *testing.T, e *editor.Editor) string {
	t.Helper()
	data, err := json.Marshal(e.Elements())
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPut(t *testing.T) {
	e := composed(t)
	m := element.NewMap(e.Elements())
	for id, want := range map[string]string{"a": "One", "ab": "goes", "note": "Milk"} {
		if label := m.BoundText(m[id]); label == nil || label.OriginalText != want {
			t.Errorf("%s has the label %v, want %q", id, label, want)
		}
	}
	if s := m["text"]; s.Text != "Words" || s.X != 320 || s.Y != 220 || s.Width < 1 {
		t.Errorf("the text is %q at %v, %v", s.Text, s.X, s.Y)
	}
	if f := m["frame"]; f.Name == nil || *f.Name != "Name" || m["text"].FrameID == nil || *m["text"].FrameID != "frame" {
		t.Error("the frame has no name, or the text isn't in it")
	}
	ab := m["ab"]
	if ab.StartBinding == nil || ab.StartBinding.ElementID != "a" || ab.EndBinding == nil || ab.EndBinding.ElementID != "b" {
		t.Fatal("the arrow isn't attached")
	}
	if box := m.Box(ab); box[0] < 100 || box[0] > 115 || box[2] < 285 || box[2] > 300 || math.Abs(box[1]-30) > 1 {
		t.Errorf("the arrow is at %v, not between the shapes", box)
	}
	if err := e.Load(must(e.Save())); err != nil || len(e.Elements()) != len(m) {
		t.Errorf("read again: %d elements, %v", len(e.Elements()), err)
	}
}

func must(data []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return data
}

// TestStep wants changes to be undone at once, or not made at all.
func TestStep(t *testing.T) {
	e := composed(t)
	before := saved(t, e)
	broken := errors.New("broken")
	err := e.Step(func() error {
		if err := e.Delete("a", "note"); err != nil {
			return err
		}
		return broken
	})
	if !errors.Is(err, broken) || saved(t, e) != before {
		t.Errorf("error %v, and the drawing changed: %v", err, saved(t, e) != before)
	}
	if err := e.Step(func() error { return errors.Join(e.Delete("a"), e.Alter("b", editor.Change{X: new(500.0)})) }); err != nil {
		t.Fatal(err)
	}
	e.Undo()
	if len(e.Elements()) != 9 || e.Element("a") == nil || e.Element("b").X != 300 {
		t.Error("undo didn't take all of it back")
	}
	e.Redo()
	if e.Element("a") != nil || e.Element("b").X != 500 {
		t.Error("redo didn't make all of it again")
	}
	e.Undo()
	e.Undo()
	if len(e.Elements()) != 0 || e.CanUndo() {
		t.Error("the drawing wasn't made in one step")
	}
	if err := e.Step(func() error { return e.Step(func() error { return nil }) }); !errors.Is(err, editor.ErrBusy) {
		t.Errorf("a step in a step: %v", err)
	}
}

func TestAlter(t *testing.T) {
	e := composed(t)
	label := func(id string) *element.Element { return element.NewMap(e.Elements()).BoundText(e.Element(id)) }
	for _, tt := range []struct {
		name, id string
		change   editor.Change
		ok       func() bool
	}{
		{"arrows follow", "b", editor.Change{Y: new(100.0)}, func() bool { return e.Element("ab").Height > 40 && e.Element("b").X == 300 }},
		{"a label", "a", editor.Change{Text: new("Two"), Look: editor.Look{TextColor: new("#ff0000")}},
			func() bool { return label("a").Text == "Two" && label("a").StrokeColor == "#ff0000" }},
		{"a new label", "b", editor.Change{Text: new("B")}, func() bool { return label("b").Text == "B" }},
		{"no label", "b", editor.Change{Text: new("")}, func() bool { return label("b") == nil }},
		{"a long label makes the shape higher", "a", editor.Change{Text: new("many words that need several lines")},
			func() bool { return e.Element("a").Height > 60 && e.Element("a").Width == 100 }},
		{"a size", "note", editor.Change{Width: new(300.0), Height: new(250.0)},
			func() bool { return e.Element("note").Width == 300 && e.Element("note").Height == 250 }},
		{"a text", "text", editor.Change{Text: new("Other"), Look: editor.Look{FontSize: new(40.0)}},
			func() bool { return e.Element("text").Text == "Other" && e.Element("text").FontSize == 40 }},
		{"a frame takes what is in it", "frame", editor.Change{X: new(400.0), Text: new("New")},
			func() bool { return e.Element("text").X == 420 && *e.Element("frame").Name == "New" }},
		{"out of the frame", "text", editor.Change{X: new(-500.0)}, func() bool { return e.Element("text").FrameID == nil }},
		{"a look", "ab", editor.Change{Look: editor.Look{Dash: new("dashed"), Thickness: new(4.0), End: new(element.HeadBar), Start: new(element.HeadArrow)}},
			func() bool {
				ab := e.Element("ab")
				return ab.StrokeStyle == "dashed" && ab.StrokeWidth == 4 && *ab.EndArrowhead == element.HeadBar && *ab.StartArrowhead == element.HeadArrow
			}},
		{"an elbow arrow", "ab", editor.Change{Look: editor.Look{Arrow: new(editor.Elbow)}}, func() bool { return e.Element("ab").IsElbowArrow() }},
	} {
		if err := e.Step(func() error { return e.Alter(tt.id, tt.change) }); err != nil {
			t.Errorf("%s: %v", tt.name, err)
		} else if !tt.ok() {
			t.Errorf("%s: %+v", tt.name, *e.Element(tt.id))
		}
	}
}

func TestCopyTo(t *testing.T) {
	e := composed(t)
	for _, tt := range []struct {
		by     geom.Vector
		inside bool
	}{{geom.Vector{0, 20}, true}, {geom.Vector{0, 900}, false}} {
		err := e.Step(func() error {
			e.Select("text")
			e.CopyTo(tt.by)
			c := e.Selection()
			if len(c) != 1 || c[0].Y != 220+tt.by[1] || (c[0].FrameID != nil) != tt.inside {
				t.Errorf("copied by %v: %+v", tt.by, c)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestComposeInvalid wants errors that say what is wrong, and no change.
func TestComposeInvalid(t *testing.T) {
	e := composed(t)
	var file map[string]any
	if err := json.Unmarshal(must(e.Save()), &file); err != nil {
		t.Fatal(err)
	}
	for _, el := range file["elements"].([]any) {
		if el := el.(map[string]any); el["id"] == "note" {
			el["locked"] = true
		}
	}
	if err := e.Load(must(json.Marshal(file))); err != nil {
		t.Fatal(err)
	}
	before := saved(t, e)
	add := func(d editor.Draft) func() error { return func() error { return put(e, d) } }
	alter := func(id string, c editor.Change) func() error { return func() error { return e.Alter(id, c) } }
	for _, tt := range []struct {
		name, want string
		edit       func() error
	}{
		{"an id twice", "already", add(editor.Draft{ID: "a", Type: element.Rect, Width: 9, Height: 9})},
		{"no size", "width", add(editor.Draft{Type: element.Rect})},
		{"unknown type", "star", add(editor.Draft{Type: "star"})},
		{"an empty text", "letters", add(editor.Draft{Type: element.Text, Text: " "})},
		{"one point", "two points", add(editor.Draft{Type: element.Line, Points: []geom.Point{{1, 1}}})},
		{"no length", "same place", add(editor.Draft{Type: element.Line, Points: []geom.Point{{1, 1}, {1, 1}}})},
		{"to nothing", `"zz"`, add(editor.Draft{Type: element.Arrow, From: "a", To: "zz"})},
		{"to an arrow", "attached", add(editor.Draft{Type: element.Arrow, From: "a", To: "ab"})},
		{"half an arrow", "other end", add(editor.Draft{Type: element.Arrow, From: "a"})},
		{"a loop", "itself", add(editor.Draft{Type: element.Arrow, From: "a", To: "a"})},
		{"an attached line", "only arrows", add(editor.Draft{Type: element.Line, From: "a", To: "b"})},
		{"change nothing", `"zz"`, alter("zz", editor.Change{})},
		{"change a locked one", "locked", alter("note", editor.Change{X: new(1.0)})},
		{"delete a locked one", "locked", func() error { return e.Delete("note") }},
		{"delete nothing", `"zz"`, func() error { return e.Delete("a", "zz") }},
		{"resize an arrow", "points", alter("ab", editor.Change{Width: new(9.0)})},
		{"height of a text", "fontSize", alter("text", editor.Change{Height: new(9.0)})},
		{"empty a text", "delete", alter("text", editor.Change{Text: new("")})},
	} {
		if err := e.Step(tt.edit); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v, want it to mention %q", tt.name, err, tt.want)
		}
	}
	if saved(t, e) != before {
		t.Error("the drawing changed")
	}
}

func TestReveal(t *testing.T) {
	e := newEditor(paritytest.Ruler{})
	e.Reveal() // nothing to show
	if err := e.Step(func() error {
		return put(e, editor.Draft{ID: "a", Type: element.Rect, At: geom.Point{5000, 5000}, Width: 4000, Height: 100})
	}); err != nil {
		t.Fatal(err)
	}
	e.Reveal()
	v := e.View()
	lo, hi := v.Pixel(geom.Point{5000, 5000}), v.Pixel(geom.Point{9000, 5100})
	if lo[0] < 0 || lo[1] < 0 || hi[0] > editortest.Width || hi[1] > editortest.Height || hi[0]-lo[0] < 200 {
		t.Errorf("shown from %v to %v", lo, hi)
	}
	e.Reveal()
	if e.View() != v {
		t.Error("the view moved although all is shown")
	}
}
