package editor_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The groups that elements are in have other names in every recording, so that
// the cases compare only how many there are.
func TestGroups(t *testing.T) {
	shapes := []string{
		"key r", "choose color-top-pick-#ffc9c9", "drag 300,200 350,230 400,260",
		"key r", "drag 450,200 500,230 550,260", "key r", "drag 600,200 650,230 700,260", "key Escape",
	}
	group := slices.Concat(shapes, []string{"ctrl a", "ctrl g", "key Escape"})
	nested := slices.Concat(shapes, []string{"tap 350,230", "shift+tap 500,230", "ctrl g", "shift+tap 650,230", "ctrl g", "key Escape"})
	tests := []struct {
		name  string
		start []string
		steps []string
		free  bool   // no element is in a frame
		want  string // a letter for each group of each element, from the inside out
	}{
		{name: "nested", start: nested, want: "AB AB B"},
		{name: "group in a group", start: group, steps: []string{"double 350,230", "shift+tap 500,230", "ctrl g"}, want: "AB AB B"},
		{name: "group in a nested group", start: nested, steps: []string{"double 350,230", "shift+tap 650,230", "ctrl g"}, want: "ABC ABC BC"},
		{name: "ungroup what is in a group", start: nested, steps: []string{"double 350,230", "ctrl+shift g"}, want: "A A A"},
		{name: "ungroup the outer group", start: nested, steps: []string{"tap 350,230", "ctrl+shift g"}, want: "A A -"},
		{name: "ungroup one element", start: group, steps: []string{"double 350,230", "ctrl+shift g"}, want: "A A A"},
		{name: "duplicate a group", start: group, steps: []string{"tap 350,230", "ctrl d"}, want: "A A A B B B"},
		{name: "duplicate in a group", start: group, steps: []string{"double 350,230", "ctrl d"}, want: "A A A A"},
		{name: "duplicate a group in a group", start: nested, steps: []string{"double 350,230", "ctrl d"}, want: "AB AB CB CB B"},
		{name: "duplicate in a nested group", start: nested, steps: []string{"double 350,230", "double 350,230", "ctrl d"}, want: "AB AB AB B"},
		{name: "alt drag in a group", start: group, steps: []string{"double 350,230", "alt+drag 350,230 360,300 360,400"}, want: "A A A A"},
		{name: "undo a group", start: group, steps: []string{"double 350,230", "shift+tap 500,230", "ctrl g", "ctrl z"}, want: "A A A"},
		{
			name: "out of a frame and the group", start: group,
			steps: []string{"key f", "drag 280,170 400,250 720,290", "key Escape", "double 350,230", "drag 350,230 360,300 360,450"},
			want:  "- A A -",
		},
		{
			name: "group with something in a frame", start: shapes,
			steps: []string{"key f", "drag 280,170 400,250 420,290", "key Escape", "tap 350,230", "shift+tap 500,230", "ctrl g"},
			want:  "A A - -", free: true,
		},
	}
	m := measurer(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range slices.Concat(test.start, test.steps) {
				play(t, e, step, &h)
			}
			names, got := map[string]string{}, []string{}
			for _, el := range e.Elements() {
				word := ""
				for _, g := range el.GroupIDs {
					if names[g] == "" {
						names[g] = fmt.Sprintf("%c", 'A'+len(names))
					}
					word += names[g]
				}
				if word == "" {
					word = "-"
				}
				got = append(got, word)
				if test.free && el.FrameID != nil {
					t.Error("an element is still in the frame")
				}
			}
			if s := strings.Join(got, " "); s != test.want {
				t.Errorf("groups %q, want %q", s, test.want)
			}
		})
	}
}

// TestOutlines has the borders of what is selected.
func TestOutlines(t *testing.T) {
	start := []string{
		"key r", "choose color-top-pick-#ffc9c9", "drag 300,200 350,230 400,260",
		"key r", "drag 450,200 500,230 550,260", "key r", "drag 600,200 650,230 700,260", "key Escape",
		"tap 350,230", "shift+tap 500,230", "ctrl g", "shift+tap 650,230", "ctrl g", "key Escape",
	}
	tests := []struct {
		name          string
		steps         []string
		groups, alone int
	}{
		{name: "nothing"},
		{name: "group", steps: []string{"tap 350,230"}, groups: 1},
		{name: "group in the entered one", steps: []string{"double 350,230"}, groups: 2},
		{name: "element in the entered one", steps: []string{"double 650,230"}, groups: 1, alone: 1},
		{name: "deep", steps: []string{"ctrl+tap 350,230"}, groups: 1, alone: 1},
	}
	m := measurer(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range slices.Concat(start, test.steps) {
				play(t, e, step, &h)
			}
			if groups, alone := e.Outlines(); len(groups) != test.groups || len(alone) != test.alone {
				t.Errorf("%d groups and %d alone, want %d and %d", len(groups), len(alone), test.groups, test.alone)
			}
		})
	}
}

// TestCorners has clicks inside of a shape that are close to a round corner.
func TestCorners(t *testing.T) {
	m := measurer(t)
	for _, at := range []string{"315,212", "485,212", "315,308", "485,308"} {
		e, h := newEditor(m), hand{}
		for _, step := range []string{"key r", "choose color-top-pick-#ffc9c9", "drag 300,200 350,230 500,320", "key Escape", "tap " + at} {
			play(t, e, step, &h)
		}
		if len(e.Selection()) != 1 {
			t.Errorf("a click at %s selects nothing", at)
		}
	}
}

// TestUnchanged has what does nothing, and is no step to undo then.
func TestUnchanged(t *testing.T) {
	tests := map[string][]string{
		"align what is in line":   {"ctrl a", "ctrl+shift ArrowUp"},
		"paste the look it has":   {"tap 350,230", "ctrl+alt c", "ctrl+alt v"},
		"paste without a copy":    {"tap 350,230", "ctrl+alt v"},
		"distribute what is even": {"ctrl a", "alt h"},
	}
	m := measurer(t)
	for name, steps := range tests {
		t.Run(name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range slices.Concat([]string{
				"key r", "choose color-top-pick-#ffc9c9", "drag 300,200 350,230 400,260",
				"key r", "drag 450,200 500,230 550,260", "key r", "drag 600,200 650,230 700,260", "key Escape",
			}, steps[:1]) {
				play(t, e, step, &h)
			}
			before := e.Elements()
			for _, step := range steps[1:] {
				play(t, e, step, &h)
			}
			if !slices.Equal(e.Elements(), before) {
				t.Error("something changed")
			}
		})
	}
}
