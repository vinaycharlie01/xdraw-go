package editor_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

func TestClipboard(t *testing.T) {
	m := measurer(t)
	for _, tt := range []struct {
		name  string
		steps []string
		paste string // what is copied is pasted if this is empty
		count int
		text  string // of the last element
	}{
		{"a shape", []string{"key r", "drag 400,300 600,420"}, "", 2, ""},
		{"with its label", []string{"key r", "drag 400,300 600,420", "double 500,360", "type Hi", "key Escape"}, "", 4, "Hi"},
		{"a group", []string{"key r", "drag 400,300 600,420", "key r", "drag 700,300 800,420", "ctrl a", "ctrl g"}, "", 4, ""},
		{"nothing selected", []string{"key r", "drag 400,300 600,420", "key h"}, "", 1, ""},
		{"text", nil, "Hello\nworld", 1, "Hello\nworld"},
		{"other JSON", nil, `{"type":"other"}`, 1, `{"type":"other"}`},
		{"no elements", nil, `{"type":"xdraw/clipboard"}`, 0, ""},
		{"of the original", nil, `{"type":"excalidraw/clipboard","elements":[{"type":"rectangle","id":"a","x":0,"y":0,"width":10,"height":10}]}`, 1, ""},
		{"spaces", nil, " \n", 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, at := newEditor(m), geom.Point{}
			for _, step := range tt.steps {
				play(t, e, step, &at)
			}
			what := tt.paste
			if what == "" {
				what = e.Copy()
			}
			e.Paste(what, geom.Point{900, 600})
			all := e.Elements()
			if len(all) != tt.count {
				t.Fatalf("%d elements, want %d", len(all), tt.count)
			}
			if tt.count > 0 && all[len(all)-1].Text != tt.text {
				t.Errorf("text %q, want %q", all[len(all)-1].Text, tt.text)
			}
			ids := map[string]bool{}
			for _, el := range all {
				if ids[el.ID] {
					t.Errorf("%q is there twice", el.ID)
				}
				ids[el.ID] = true
			}
			if len(tt.steps) > 0 && len(all) > len(tt.steps)/2 && what != "" {
				e.Press("z", editor.Modifiers{Ctrl: true})
				if got := len(e.Elements()); got != tt.count/2 {
					t.Errorf("%d elements after undoing, want %d", got, tt.count/2)
				}
			}
		})
	}
}
