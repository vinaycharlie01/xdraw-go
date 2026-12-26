package editor_test

import (
	"bytes"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

// TestGuides wants lines while something snaps, and none afterwards. Where
// things end up is in the recorded cases.
func TestGuides(t *testing.T) {
	m := measurer(t)
	two := []string{"key r", "drag 300,250 350,300 400,330", "key r", "drag 600,500 650,530 720,560", "alt s"}
	for _, tt := range []struct {
		name  string
		steps []string
		want  int
	}{
		{"moved beside", []string{"press 660,530 640,520 500,440"}, 0},
		{"moved to an edge", []string{"press 660,530 640,520 363,640"}, 1},
		{"moved to a corner", []string{"press 660,530 640,520 463,363"}, 2},
		{"ctrl", []string{"press 660,530 640,520 500,440", "ctrl+move 463,363"}, 0},
		{"dropped", []string{"drag 660,530 640,520 463,363"}, 0},
		{"turned off", []string{"press 660,530 640,520 463,363", "alt s"}, 0},
		{"resized", []string{"press 596,496 560,450 399,329"}, 2},
		{"resized beside", []string{"press 596,496 560,450 450,360"}, 0},
		{"drawn", []string{"key r", "press 700,600 500,450 404,335"}, 2},
		{"crosshair", []string{"key r", "move 404,450"}, 2},
		{"crosshair with ctrl", []string{"key r", "ctrl+move 404,450"}, 0},
		{"crosshair of a note", []string{"key n", "move 404,450"}, 0},
		{"crosshair, then another tool", []string{"key r", "move 404,450", "key v"}, 0},
		{"crosshair, then a drag elsewhere", []string{"key r", "move 404,450", "press 500,450 520,470"}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, at := newEditor(m), geom.Point{}
			for _, step := range append(two[:len(two):len(two)], tt.steps...) {
				play(t, e, step, &at)
			}
			if got := e.Guides(); len(got) != tt.want {
				t.Errorf("%d lines %v, want %d", len(got), got, tt.want)
			}
		})
	}
}

// TestSnappingStays wants the setting to be kept with the drawing on this
// computer, but not to be in files.
func TestSnappingStays(t *testing.T) {
	m := measurer(t)
	for _, tt := range []struct {
		name string
		on   bool // when it is written
		was  bool // of the editor that reads it
		data func(e *editor.Editor) ([]byte, error)
		want bool
	}{
		{"kept on", true, false, (*editor.Editor).Keep, true},
		{"kept off", false, true, (*editor.Editor).Keep, false},
		{"a file leaves it off", true, false, (*editor.Editor).Save, false},
		{"a file leaves it on", false, true, (*editor.Editor).Save, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			from, to := newEditor(m), newEditor(m)
			if tt.on {
				from.Press("s", editor.Modifiers{Alt: true})
			}
			if tt.was {
				to.Press("s", editor.Modifiers{Alt: true})
			}
			data, err := tt.data(from)
			if err != nil {
				t.Fatal(err)
			}
			if err := to.Load(data); err != nil {
				t.Fatal(err)
			}
			if to.Snapping() != tt.want {
				t.Errorf("snapping is %t, want %t", to.Snapping(), tt.want)
			}
			if data, err = to.Save(); err != nil || bytes.Contains(data, []byte("Snap")) {
				t.Errorf("the setting is in a file (%v): %s", err, data)
			}
		})
	}
}
