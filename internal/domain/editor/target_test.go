package editor_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
)

// TestTargetFrame wants the frame that something would go into. The first frame
// is at 500,200 to 800,500, and the shapes are left of it.
func TestTargetFrame(t *testing.T) {
	const frame = "drag 500,200 600,300 800,500"
	m := measurer(t)
	shape := []string{"key f", frame, "key r", "choose color-top-pick-#ffc9c9", "drag 300,200 350,230 400,260"}
	inside := []string{"key f", frame, "key r", "choose color-top-pick-#ffc9c9", "drag 550,250 600,280 650,310"}
	for _, tt := range []struct {
		name  string
		setup []string
		steps []string
		want  bool
	}{
		{"pressed", shape, []string{"press 350,230"}, false},
		{"over it", shape, []string{"press 350,230 500,250 600,300"}, true},
		{"beside it", shape, []string{"press 350,230 360,300 370,400"}, false},
		{"over it and away", shape, []string{"press 350,230 600,300 400,600"}, false},
		{"half over it", shape, []string{"press 350,230 450,260 490,300"}, false},
		{"dropped", shape, []string{"drag 350,230 500,250 600,300"}, false},
		{"in its own", inside, []string{"press 600,280 610,290 620,300"}, true},
		{"out of its own", inside, []string{"press 600,280 500,180 400,150"}, false},
		{"a group of which one is over it", append(shape[:len(shape):len(shape)], "key r", "drag 300,300 350,330 400,360", "ctrl a", "key Escape", "tap 350,230", "shift+tap 350,302", "ctrl g"), []string{"press 350,230 400,250 520,280"}, true},
		{"the frame itself", shape, []string{"press 500,350 520,360 530,370"}, false},
		{"about to draw", shape, []string{"key r", "move 600,300"}, true},
		{"about to draw beside it", shape, []string{"key r", "move 350,400"}, false},
		{"drawing out of it", shape, []string{"key r", "press 600,300 400,400 300,450"}, true},
		{"drawing into it", shape, []string{"key r", "press 420,300 500,300 600,400"}, false},
		{"drawn", shape, []string{"key r", "drag 420,300 440,300 450,400"}, false},
		{"a selection alone", shape, []string{"key Escape", "move 600,300"}, false},
		{"another tool", shape, []string{"key r", "move 600,300", "key h"}, false},
		{"the eraser", shape, []string{"key e", "move 600,300"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range append(tt.setup[:len(tt.setup):len(tt.setup)], tt.steps...) {
				play(t, e, step, &h)
			}
			if got := e.TargetFrame() != nil; got != tt.want {
				t.Errorf("target %v, want %v", got, tt.want)
			}
		})
	}
}

// TestEnclosed wants a box for each element and group that a frame takes.
func TestEnclosed(t *testing.T) {
	m := measurer(t)
	two := []string{"key r", "drag 300,200 350,230 400,260", "key r", "drag 450,200 500,230 550,260"}
	for _, tt := range []struct {
		name  string
		steps []string
		want  int
	}{
		{"both", []string{"key f", "press 250,150 500,300 600,350"}, 2},
		{"one", []string{"key f", "press 250,150 400,300 430,350"}, 1},
		{"half of one", []string{"key f", "press 250,150 300,300 350,350"}, 0},
		{"a group", []string{"ctrl a", "ctrl g", "key f", "press 250,150 500,300 600,350"}, 1},
		{"dropped", []string{"key f", "drag 250,150 500,300 600,350"}, 0},
		{"another shape", []string{"key r", "press 250,150 500,300 600,350"}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range append(two[:len(two):len(two)], tt.steps...) {
				play(t, e, step, &h)
			}
			if got := len(e.Enclosed()); got != tt.want {
				t.Errorf("%d boxes, want %d", got, tt.want)
			}
		})
	}
}

// TestGridOfFile wants the grid of a drawing to be used, and kept with it.
func TestGridOfFile(t *testing.T) {
	m := measurer(t)
	file := func(state string) string {
		return `{"type":"xdraw","version":2,"elements":[],"files":{},"appState":{` + state + `}}`
	}
	for _, tt := range []struct {
		name, state string
		want        editor.Grid
	}{
		{"none", ``, editor.Grid{Size: 20, Step: 5}},
		{"on", `"gridModeEnabled":true`, editor.Grid{On: true, Size: 20, Step: 5}},
		{"another size", `"gridModeEnabled":true,"gridSize":30,"gridStep":2`, editor.Grid{On: true, Size: 30, Step: 2}},
		{"nothing", `"gridSize":0,"gridStep":0`, editor.Grid{Size: 1, Step: 1}},
		{"wrong", `"gridSize":"x","gridStep":-3`, editor.Grid{Size: 20, Step: 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := newEditor(m)
			if err := e.Load([]byte(file(tt.state))); err != nil {
				t.Fatal(err)
			}
			if got := e.Grid(); got != tt.want {
				t.Errorf("grid %+v, want %+v", got, tt.want)
			}
			data, err := e.Save()
			if err != nil {
				t.Fatal(err)
			}
			next := newEditor(m)
			if err := next.Load(data); err != nil {
				t.Fatal(err)
			}
			if got := next.Grid(); got != tt.want {
				t.Errorf("saved grid %+v, want %+v", got, tt.want)
			}
		})
	}
	t.Run("draws on it", func(t *testing.T) {
		e, h := newEditor(m), hand{}
		if err := e.Load([]byte(file(`"gridModeEnabled":true,"gridSize":30`))); err != nil {
			t.Fatal(err)
		}
		for _, step := range []string{"key r", "drag 307,214 350,250 401,262"} {
			play(t, e, step, &h)
		}
		if el := e.Elements()[0]; el.X != 300 || el.Y != 210 || el.Width != 90 || el.Height != 60 {
			t.Errorf("%v,%v %v by %v, want 300,210 90 by 60", el.X, el.Y, el.Width, el.Height)
		}
	})
	t.Run("pastes on it", func(t *testing.T) {
		e, h := newEditor(m), hand{}
		for _, step := range []string{"key r", "drag 303,207 351,233 414,269", "ctrl '"} {
			play(t, e, step, &h)
		}
		e.Paste(e.Copy(), h.at)
		x, y := e.Elements()[1].X, e.Elements()[1].Y
		if x != 360 || y != 240 {
			t.Errorf("pasted at %v,%v, want 360,240", x, y)
		}
	})
}

// TestTouchingStays wants the kind of selection box to be kept with the
// settings, but not to be saved in a file.
func TestTouchingStays(t *testing.T) {
	m := measurer(t)
	e := newEditor(m)
	e.ToggleTouching()
	for _, tt := range []struct {
		name string
		save func() ([]byte, error)
		want bool
	}{{"kept", e.Keep, true}, {"in a file", e.Save, false}} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := tt.save()
			if err != nil {
				t.Fatal(err)
			}
			next := newEditor(m)
			if err := next.Load(data); err != nil {
				t.Fatal(err)
			}
			if got := next.Touching(); got != tt.want {
				t.Errorf("touching %v, want %v", got, tt.want)
			}
		})
	}
}
