package editor_test

import (
	"math"
	"slices"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// labelled is an arrow from 300,300 to 500,400 with a label in its middle, that
// is selected.
var labelled = []string{"key a", "key a", "key a", "drag 300,300 400,350 500,400", "key Enter", "type Hello world", "key Escape"}

// TestSlide drags at the label of an arrow, where the React app saves the label
// elsewhere than it shows it.
func TestSlide(t *testing.T) {
	m := measurer(t)
	for _, tt := range []struct {
		name  string
		steps []string
		along float64 // the place of the label on the arrow
	}{
		{"along", []string{"drag 430,350 400,335 350,310"}, 0.1},
		{"not with alt", []string{"alt+drag 430,350 400,335 350,310"}, 0.5},
		{"not when it isn't selected", []string{"key Escape", "drag 430,350 400,335 350,310"}, 0.5},
		{"not when another is selected too", []string{"key r", "drag 600,450 720,550", "ctrl a", "drag 430,350 400,335 350,310"}, 0.5},
		{"not under a shape", []string{"key r", "drag 420,340 460,370", "choose color-top-pick-#ffc9c9", "key Escape", "tap 330,315", "drag 440,355 400,330 350,310"}, 0.5},
		{"not by the knob in the middle", []string{"drag 400,350 400,330 350,310"}, 0.5},
		{"it stays when an end moves", []string{"drag 430,350 400,335 350,310", "drag 500,400 560,420 640,380"}, 0.1},
		{"it stays when the arrow is resized", []string{"drag 430,350 400,335 350,310", "drag 400,350 420,300 440,260", "drag 506,412 540,440 700,500"}, 0.1},
		{"while the points are edited", []string{"ctrl Enter", "drag 430,350 400,335 350,310"}, 0.1},
		{"a click while they are does nothing", []string{"ctrl Enter", "tap 430,350"}, 0.5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range slices.Concat(labelled, tt.steps) {
				play(t, e, step, &h)
			}
			if e.Writing() != nil {
				t.Error("it is being typed in")
			}
			all := e.Elements()
			i := 0
			for all[i].ContainerID == nil {
				i++
			}
			label, arrow := all[i], all[0]
			if math.Abs(*label.LabelPosition-tt.along) > 0.005 {
				t.Errorf("it is at %v, want %v", *label.LabelPosition, tt.along)
			}
			if len(arrow.Points) != 2 {
				return // a curve or bend; the recorded cases compare those
			}
			at, last := *label.LabelPosition, arrow.Points[1]
			want := geom.Point{arrow.X + at*last[0], arrow.Y + at*last[1]}
			if got := (geom.Point{label.X + label.Width/2, label.Y + label.Height/2}); geom.Distance(got, want) > 1e-6 {
				t.Errorf("its middle is %v, want %v on the arrow", got, want)
			}
		})
	}
}

// TestSettingsOfArrows looks at what is only shown: what an arrow would be
// attached to, the dots in the middles of sides, and the knobs for the focus.
func TestSettingsOfArrows(t *testing.T) {
	m := measurer(t)
	shape := []string{"key r", "drag 300,300 400,380"}
	hovers := slices.Clip(append(shape, "key a", "move 406,341"))
	drags := slices.Clip(append(slices.Clone(shape), "key a", "press 600,341 500,341 406,341"))
	aims := []string{
		"key r", "drag 300,200 460,300", "key r", "drag 700,400 860,520",
		"key a", "drag 250,600 400,600 560,600", "drag 560,600 640,500 692,480",
	}
	type shown struct{ attached, middle, knob bool }
	for _, tt := range []struct {
		name  string
		steps []string
		want  shown
	}{
		{"hovering", hovers, shown{attached: true, middle: true}},
		{"hovering with ctrl", append(hovers, "hold ctrl"), shown{}},
		{"hovering with ctrl let go of", append(hovers, "hold ctrl", "release ctrl"), shown{attached: true, middle: true}},
		{"hovering unbound", append([]string{"choose arrowBinding"}, hovers...), shown{}},
		{"hovering unbound with ctrl", append(append([]string{"choose arrowBinding"}, hovers...), "hold ctrl"), shown{attached: true, middle: true}},
		{"hovering without middles", append([]string{"choose midpointSnapping"}, hovers...), shown{attached: true}},
		{"dragging", drags, shown{attached: true, middle: true}},
		{"dragging with ctrl", append(drags, "hold ctrl"), shown{}},
		{"dragging with shift", append(drags, "hold shift"), shown{attached: true, knob: true}},
		{"dragging unbound", append([]string{"choose arrowBinding"}, drags...), shown{}},
		{"dragging unbound with ctrl", append(append([]string{"choose arrowBinding"}, drags...), "hold ctrl"), shown{attached: true, middle: true}},
		{"dragging without middles", append([]string{"choose midpointSnapping"}, drags...), shown{attached: true, knob: true}},
		{"focus", aims, shown{knob: true}},
		{"focus with ctrl", append(aims, "hold ctrl"), shown{}},
		{"focus unbound", append(aims, "choose arrowBinding"), shown{}},
		{"focus unbound with ctrl", append(aims, "choose arrowBinding", "hold ctrl"), shown{knob: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range tt.steps {
				play(t, e, step, &h)
			}
			near := e.Attachment()
			focuses, _ := e.Focuses()
			got := shown{attached: near != nil, middle: near != nil && near.Middle != nil, knob: len(focuses) > 0}
			if got != tt.want {
				t.Errorf("shows %+v, want %+v", got, tt.want)
			}
			if near != nil && !tt.want.middle && len(e.CloseMiddles()) > 0 {
				t.Errorf("shows the middles %v", e.CloseMiddles())
			}
		})
	}
}

// TestHoldAlone wants a modifier to change nothing that is only pressed, or that
// nobody drags.
func TestHoldAlone(t *testing.T) {
	m := measurer(t)
	for _, steps := range [][]string{
		{"key r", "drag 300,300 400,380"},
		{"key r", "drag 300,300 400,380", "press 404,384"},
		{"key a", "drag 300,300 400,350 500,420", "press 500,420"},
		{"key r", "drag 300,300 400,380", "press 300,340 330,340"},
	} {
		e, h := newEditor(m), hand{}
		for _, step := range steps {
			play(t, e, step, &h)
		}
		before := *e.Elements()[0]
		for _, held := range []editor.Modifiers{{Shift: true}, {Alt: true}, {Ctrl: true}, {}} {
			e.Hold(held)
			if now := *e.Elements()[0]; now.X != before.X || now.Y != before.Y || now.Width != before.Width || now.Height != before.Height {
				t.Errorf("%v: %+v changed it from %v to %v", steps, held, before, now)
			}
		}
	}
}
