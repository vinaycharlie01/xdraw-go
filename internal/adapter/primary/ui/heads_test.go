package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
)

// TestHeadByKey wants what handleKeyDown of IconPicker.tsx does.
func TestHeadByKey(t *testing.T) {
	const none = element.Arrowhead("")
	for _, tt := range []struct {
		name string
		now  element.Arrowhead
		key  string
		mods editor.Modifiers
		more bool
		want element.Arrowhead
		ok   bool
	}{
		{"letter", none, "e", editor.Modifiers{}, false, element.HeadTriangle, true},
		{"letter of none", element.HeadBar, "q", editor.Modifiers{}, true, none, true},
		{"letter of one that is hidden", none, "z", editor.Modifiers{}, false, element.HeadBar, true},
		{"letter with Shift", none, "e", editor.Modifiers{Shift: true}, false, element.HeadTriangle, true},
		{"letter with Ctrl", none, "z", editor.Modifiers{Ctrl: true}, false, none, false},
		{"letter with Alt", none, "s", editor.Modifiers{Alt: true}, false, none, false},
		{"letter of nothing", none, "p", editor.Modifiers{}, false, none, false},
		{"no letter", none, "", editor.Modifiers{}, false, none, false},
		{"right", none, "ArrowRight", editor.Modifiers{}, false, element.HeadArrow, true},
		{"right to a hidden one", element.HeadTriangleOutline, "ArrowRight", editor.Modifiers{}, false, element.HeadCircle, true},
		{"right at the end", element.CardinalityZeroOrMany, "ArrowRight", editor.Modifiers{}, true, none, true},
		{"left at the start", none, "ArrowLeft", editor.Modifiers{}, false, element.CardinalityZeroOrMany, true},
		{"tab", element.HeadArrow, "Tab", editor.Modifiers{}, false, element.HeadTriangle, true},
		{"tab back", element.HeadArrow, "Tab", editor.Modifiers{Shift: true}, false, none, true},
		{"down in one row", element.HeadArrow, "ArrowDown", editor.Modifiers{}, false, element.HeadArrow, true},
		{"down", element.HeadArrow, "ArrowDown", editor.Modifiers{}, true, element.HeadCircleOutline, true},
		{"down to a shorter row", element.HeadDiamondOutline, "ArrowDown", editor.Modifiers{}, true, element.HeadBar, true},
		{"down at the end", element.CardinalityZeroOrMany, "ArrowDown", editor.Modifiers{}, true, element.HeadArrow, true},
		{"up at the start", element.HeadTriangle, "ArrowUp", editor.Modifiers{}, true, element.CardinalityZeroOrMany, true},
		{"up", element.HeadBar, "ArrowUp", editor.Modifiers{}, true, element.HeadCircle, true},
		{"down from a hidden one", element.HeadCircle, "ArrowDown", editor.Modifiers{}, false, element.HeadCircleOutline, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := headByKey(tt.now, tt.key, tt.mods, tt.more); got != tt.want || ok != tt.ok {
				t.Errorf("%q, %t; want %q, %t", got, ok, tt.want, tt.ok)
			}
		})
	}
}

// TestHeadPicker uses the picker with the mouse and the keyboard.
func TestHeadPicker(t *testing.T) {
	f := typesetter(t)
	arrow := []string{"key a", "drag 500,300 600,350 700,400"}
	two := []string{"key a", "drag 500,300 600,350 700,400", "choose arrowhead_end bar", "key a", "drag 500,500 600,550 700,600", "choose arrowhead_end circle", "ctrl a"}
	for _, tt := range []struct {
		name   string
		steps  []string
		click  []string
		keys   []ui.Key
		then   []string // steps, after the keys
		finish element.Arrowhead
		menu   string // that is open in the end
		more   bool
	}{
		{"stays open", arrow, []string{endPicker, "Triangle"}, nil, nil, element.HeadTriangle, endPicker, false},
		{"letters", arrow, []string{endPicker}, []ui.Key{ui.KeyE, ui.KeyR}, nil, element.HeadTriangleOutline, endPicker, false},
		{"letters after a click", arrow, []string{endPicker, "Triangle"}, []ui.Key{ui.KeyQ}, nil, "", endPicker, false},
		{"hidden ones show once picked", arrow, []string{endPicker}, []ui.Key{ui.KeyZ}, nil, element.HeadBar, endPicker, true},
		{"tab", arrow, []string{endPicker}, []ui.Key{ui.KeyTab}, nil, element.HeadTriangle, endPicker, false},
		{"Enter closes", arrow, []string{endPicker}, []ui.Key{ui.KeyE, ui.KeyEnter}, nil, element.HeadTriangle, "", false},
		{"Escape closes, and nothing else", arrow, []string{endPicker}, []ui.Key{ui.KeyE, ui.KeyEscape}, nil, element.HeadTriangle, "", false},
		{"the canvas has no keys meanwhile", arrow, []string{endPicker}, []ui.Key{ui.KeyDelete}, nil, element.HeadArrow, endPicker, false},
		{"the canvas has the keys again", arrow, []string{endPicker}, []ui.Key{ui.KeyE, ui.KeyEscape}, []string{"ctrl z"}, element.HeadArrow, "", false},
		{"pressing the canvas closes", arrow, []string{endPicker}, nil, []string{"tap 1000,600"}, element.HeadArrow, "", false},
		{"several show as none", two, nil, nil, nil, "", "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			for _, step := range tt.steps {
				w.play(t, step)
			}
			for _, label := range tt.click {
				if err := w.Click(label); err != nil {
					t.Fatal(err)
				}
				w.Frame()
			}
			for _, k := range tt.keys {
				w.Key(0, k)
				w.Frame()
			}
			for _, step := range tt.then {
				w.play(t, step)
			}
			if n := len(w.app.editor.Elements()); n == 0 {
				t.Fatal("the arrow is gone")
			}
			if _, finish := w.app.editor.Arrowheads(); finish != tt.finish {
				t.Errorf("head %q, want %q", finish, tt.finish)
			}
			if got := w.app.menu.Peek(); got != tt.menu {
				t.Errorf("menu %q, want %q", got, tt.menu)
			}
			if got := w.app.more.Peek(); got != tt.more {
				t.Errorf("more options %t, want %t", got, tt.more)
			}
			if u := w.Untracked(); len(u) > 0 {
				t.Errorf("untracked reads: %v", u)
			}
		})
	}
}

// TestHeadPictures wants an icon for both ends of every arrowhead.
func TestHeadPictures(t *testing.T) {
	for _, c := range allHeads {
		for _, atStart := range []bool{true, false} {
			if name := headPicture(c.head, atStart); c.head != "" && name == headPicture("", atStart) {
				t.Errorf("no icon for %q, at the start: %t", c.head, atStart)
			}
		}
	}
}
