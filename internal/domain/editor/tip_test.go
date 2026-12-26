package editor_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// TestTipAt looks at which end of an arrow the text tool would write at.
func TestTipAt(t *testing.T) {
	const arrow = "drag 400,300 500,300 600,300"
	start, end := geom.Point{400, 300}, geom.Point{600, 300}
	m := measurer(t)
	for _, tt := range []struct {
		name  string
		steps []string
		at    geom.Point
		held  editor.Modifiers
		want  *geom.Point
	}{
		{"the end", []string{"key a", arrow, "key t"}, geom.Point{604, 306}, editor.Modifiers{}, &end},
		{"the start", []string{"key a", arrow, "key t"}, geom.Point{395, 300}, editor.Modifiers{}, &start},
		{"just too far", []string{"key a", arrow, "key t"}, geom.Point{611, 300}, editor.Modifiers{}, nil},
		{"the middle", []string{"key a", arrow, "key t"}, geom.Point{500, 300}, editor.Modifiers{}, nil},
		{"with ctrl", []string{"key a", arrow, "key t"}, end, editor.Modifiers{Ctrl: true}, nil},
		{"with shift", []string{"key a", arrow, "key t"}, end, editor.Modifiers{Shift: true}, &end},
		{"another tool", []string{"key a", arrow}, end, editor.Modifiers{}, nil},
		{"a line", []string{"key l", arrow, "key t"}, end, editor.Modifiers{}, nil},
		{"escaped", []string{"key a", arrow, "key t", "key Escape"}, end, editor.Modifiers{}, nil},
		{"while panning", []string{"key a", arrow, "key t", "hold"}, end, editor.Modifiers{}, nil},
		{"while pressed", []string{"key a", arrow, "key t", "press 700,500"}, end, editor.Modifiers{}, nil},
		{"while typing", []string{"key a", arrow, "click lock", "key t", "tap 700,500"}, end, editor.Modifiers{}, nil},
		{"attached already", []string{"key a", arrow, "key t", "tap 600,300", "type A", "key Escape", "key t"}, end, editor.Modifiers{}, nil},
		{"the other end is attached", []string{"key a", arrow, "key t", "tap 600,300", "type A", "key Escape", "key t"}, start, editor.Modifiers{}, &start},
		{"undone", []string{"key a", arrow, "key t", "tap 600,300", "type A", "key Escape", "ctrl z", "key t"}, end, editor.Modifiers{}, &end},
		{"below a filled shape", []string{"key a", arrow, "key r", "choose color-top-pick-#ffc9c9", "drag 560,260 600,300 640,340", "key t"}, end, editor.Modifiers{}, nil},
		{"above a filled shape", []string{"key r", "choose color-top-pick-#ffc9c9", "drag 560,260 600,300 640,340", "key a", "ctrl+" + arrow, "key t"}, end, editor.Modifiers{}, &end},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := newEditor(m)
			var at geom.Point
			for _, step := range tt.steps {
				play(t, e, step, &at)
			}
			got, ok := e.TipAt(tt.at, tt.held)
			if ok != (tt.want != nil) || ok && !got.Equal(*tt.want, 0.01) {
				t.Errorf("got %v, %t; want %v", got, ok, tt.want)
			}
		})
	}
}

// TestTipStays wants an arrow to stay where it is, whatever happens to the size
// of the text at its end.
func TestTipStays(t *testing.T) {
	m := measurer(t)
	for _, to := range []string{"600,300", "550,450", "400,500", "250,450", "200,300", "250,150", "400,100", "550,150", "600,380", "480,500"} {
		t.Run(to, func(t *testing.T) {
			e := newEditor(m)
			var at geom.Point
			do := func(steps ...string) {
				for _, step := range steps {
					play(t, e, step, &at)
				}
			}
			tip := func() geom.Point {
				arrow := e.Elements()[0]
				p := arrow.Points[len(arrow.Points)-1]
				return geom.Point{arrow.X + p[0], arrow.Y + p[1]}
			}
			do("key a", "drag 400,300 400,300 "+to, "key t", "tap "+to)
			was := tip()
			check := func(when string) {
				t.Helper()
				if got := tip(); !got.Equal(was, 0.05) {
					t.Errorf("%s: the arrow ends at %v, before at %v", when, got, was)
				}
				if e.Elements()[0].EndBinding == nil {
					t.Errorf("%s: the arrow isn't attached", when)
				}
			}
			check("pressed")
			do("type a")
			check("a letter")
			do(`type a considerably longer label\nwith a second line\nand a third`)
			check("three lines")
			do("key Escape")
			if text := e.Elements()[1]; text.Type != element.Text || !e.Selected(text.ID) {
				t.Fatalf("a %s is written, selected %t", text.Type, e.Selected(text.ID))
			}
			do("key Enter", "type short", "key Escape")
			check("edited again")
		})
	}
}

// TestTipFollows wants an arrow to go up to its text in another font.
func TestTipFollows(t *testing.T) {
	e := newEditor(measurer(t))
	var at geom.Point
	for _, step := range []string{"key a", "drag 400,300 500,250 600,200", "key t", "tap 600,200", `type one\ntwo`, "key Escape"} {
		play(t, e, step, &at)
	}
	next := e.Style()
	next.Font, next.FontSize = font.ComicShanns, 36
	e.Restyle(next)
	arrow, text := e.Elements()[0], e.Elements()[1]
	p := arrow.Points[len(arrow.Points)-1]
	if gap := text.X - arrow.X - p[0]; gap < 5.9 || gap > 6.1 {
		t.Errorf("%v between the arrow and the text, want 6", gap)
	}
}

// TestClickText looks at what a click of the text tool writes in.
func TestClickText(t *testing.T) {
	const box, small = "drag 300,200 400,260 500,400", "drag 380,280 400,300 420,320"
	m := measurer(t)
	for _, tt := range []struct {
		name  string
		steps []string
		of    int // what gets the label, or -1 for a text of its own
	}{
		{"near the middle of a shape", []string{"key r", box, "key t", "tap 410,310"}, 0},
		{"in a corner of a shape", []string{"key r", box, "key t", "tap 320,220"}, -1},
		{"near the middle with ctrl", []string{"key r", box, "key t", "ctrl+tap 410,310"}, -1},
		{"the smaller of two shapes", []string{"key r", small, "key r", box, "key t", "tap 400,300"}, 0},
		{"below a filled one", []string{"key r", small, "key r", "choose color-top-pick-#ffc9c9", box, "key t", "tap 400,300"}, 1},
		{"near the middle of an arrow", []string{"key a", "drag 300,300 400,300 500,300", "key t", "tap 410,300"}, 0},
		{"beside the middle of an arrow", []string{"key a", "drag 300,300 400,300 500,300", "key t", "tap 440,300"}, -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := newEditor(m)
			var at geom.Point
			for _, step := range tt.steps {
				play(t, e, step, &at)
			}
			play(t, e, "type A", &at)
			text := e.Writing()
			if text == nil {
				t.Fatal("nothing is written")
			}
			of := -1
			for i, el := range e.Elements() {
				if text.ContainerID != nil && el.ID == *text.ContainerID {
					of = i
				}
			}
			if of != tt.of {
				t.Errorf("labels %d, want %d", of, tt.of)
			}
		})
	}
}
