package editor_test

import (
	"slices"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// TestPoints covers what the port decides itself while points are edited, as the
// React app does something else, or nothing, in these cases.
func TestPoints(t *testing.T) {
	line := []string{"key l", "tap 300,300", "move 400,200", "tap 400,200", "move 500,300", "tap 500,300", "key Escape", "ctrl Enter"}
	bound := []string{"key r", "drag 300,300 400,380", "key r", "drag 700,450 820,550", "key a", "drag 405,340 550,420 694,500", "ctrl Enter"}
	all := []string{"tap 300,300", "shift+tap 400,200", "shift+tap 500,300", "key Delete"}
	whole := []geom.Point{{0, 0}, {100, -100}, {200, 0}}
	for _, tt := range []struct {
		name    string
		start   []string
		steps   []string
		points  []geom.Point // of the last element, if it is a line
		x       float64
		editing bool
		tied    bool
	}{
		{"all deleted", line, all, nil, 0, false, false},
		{"all deleted, then a new line", line, append(slices.Clone(all), "key l", "drag 300,300 350,350 400,400", "key Enter"), []geom.Point{{0, 0}, {100, 100}}, 300, true, false},
		{"undo deleting all", line, append(slices.Clone(all), "ctrl z"), whole, 300, true, false},
		{"undo dragging the line", line, []string{"drag 320,276 350,300 370,326", "ctrl z"}, whole, 300, true, false},
		{"escape with a loose point", line, []string{"alt+move 700,400", "key Escape"}, whole, 300, false, false},
		{"undo with a loose point", line, []string{"drag 400,200 420,190 440,180", "alt+move 700,400", "ctrl z"}, whole, 300, true, false},
		{"delete a point that was undone", line, []string{"alt+tap 700,400", "ctrl z", "key Delete"}, whole, 300, true, false},
		{"deleted once editing ended", line, []string{"ctrl a", "key Escape", "key Delete"}, nil, 0, false, false},
		{"click the line of a bound arrow", bound, []string{"drag 549,420 560,360 560,340", "tap 460,334"}, nil, 0, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, at := newEditor(nil), geom.Point{}
			for _, step := range append(slices.Clone(tt.start), tt.steps...) {
				play(t, e, step, &at)
			}
			if got := e.Edited() != nil; got != tt.editing {
				t.Errorf("editing is %v, want %v", got, tt.editing)
			}
			els := e.Elements()
			if len(els) == 0 {
				if tt.points != nil {
					t.Fatal("the line is gone")
				}
				return
			}
			el := els[len(els)-1]
			if tt.tied && (el.StartBinding == nil || el.EndBinding == nil) {
				t.Error("the arrow isn't bound anymore")
			}
			if tt.points != nil && (!slices.Equal(el.Points, tt.points) || el.X != tt.x) {
				t.Errorf("points are %v from %v, want %v from %v", el.Points, el.X, tt.points, tt.x)
			}
			if tt.points == nil && !tt.tied {
				t.Errorf("%d elements are left", len(els))
			}
		})
	}
}

func TestCanEditPoints(t *testing.T) {
	for _, tt := range []struct {
		name  string
		steps []string
		want  bool
	}{
		{"nothing", nil, false},
		{"line", []string{"key l", "drag 300,300 400,350 500,400"}, true},
		{"arrow", []string{"key a", "drag 300,300 400,350 500,400"}, true},
		{"elbow arrow", []string{"key a", "drag 300,300 400,350 500,400", "choose elbow-arrow"}, false},
		{"rectangle", []string{"key r", "drag 300,300 400,350 500,400"}, false},
		{"edited already", []string{"key l", "drag 300,300 400,350 500,400", "key Enter"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, at := newEditor(nil), geom.Point{}
			for _, step := range tt.steps {
				play(t, e, step, &at)
			}
			if got := e.CanEditPoints(); got != tt.want {
				t.Errorf("got %v", got)
			}
			if e.EditPoints(); tt.want && e.Edited() == nil {
				t.Error("editing didn't start")
			}
		})
	}
}
