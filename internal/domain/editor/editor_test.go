package editor_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor/editortest"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

func measurer(t *testing.T) text.Measurer {
	t.Helper()
	m, err := fonts.New(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func newEditor(m text.Measurer) *editor.Editor {
	n, now := 0, time.Unix(0, 0)
	e := editor.New(editor.Source{
		ID:     func() string { n++; return "id" + strconv.Itoa(n) },
		Random: func() float64 { n++; return float64(n) },
		Now:    func() time.Time { now = now.Add(40 * time.Millisecond); return now },
	}, m)
	e.Resize(editortest.Width, editortest.Height)
	return e
}

// buttons are those of the panel.
var buttons = map[string]func(e *editor.Editor){
	"sharp-arrow":                func(e *editor.Editor) { e.SetArrowType(editor.Sharp) },
	"round-arrow":                func(e *editor.Editor) { e.SetArrowType(editor.Round) },
	"elbow-arrow":                func(e *editor.Editor) { e.SetArrowType(editor.Elbow) },
	"break-polygon":              (*editor.Editor).BreakPolygon,
	"arrowBinding":               (*editor.Editor).ToggleBinding,
	"midpointSnapping":           (*editor.Editor).ToggleMidpoints,
	"color-top-pick-#ffc9c9":     fill("#ffc9c9"),
	"color-top-pick-#b2f2bb":     fill("#b2f2bb"),
	"color-top-pick-transparent": fill("transparent"),
	"align-left":                 align(editor.Across, editor.Start),
	"align-center-x":             align(editor.Across, editor.Middle),
	"align-right":                align(editor.Across, editor.End),
	"align-top":                  align(editor.Down, editor.Start),
	"align-center-y":             align(editor.Down, editor.Middle),
	"align-bottom":               align(editor.Down, editor.End),
	"distribute-x":               func(e *editor.Editor) { e.Distribute(editor.Across) },
	"distribute-y":               func(e *editor.Editor) { e.Distribute(editor.Down) },
	"fontSize-large": func(e *editor.Editor) {
		next := e.Style()
		next.FontSize = 28
		e.Restyle(next)
	},
	"unlockAllElements":    (*editor.Editor).UnlockAll,
	"boxSelection-contain": func(e *editor.Editor) { touch(e, false) },
	"boxSelection-overlap": func(e *editor.Editor) { touch(e, true) },
	"sloppiness-architect": func(e *editor.Editor) {
		next := e.Style()
		next.Roughness = 0
		e.Restyle(next)
	},
	"strokeWidth-bold": func(e *editor.Editor) {
		next := e.Style()
		next.Width = 4
		e.Restyle(next)
	},
}

func align(axis editor.Axis, to editor.Edge) func(*editor.Editor) {
	return func(e *editor.Editor) { e.Align(axis, to) }
}

func touch(e *editor.Editor, on bool) {
	if e.Touching() != on {
		e.ToggleTouching()
	}
}

func fill(background string) func(*editor.Editor) {
	return func(e *editor.Editor) {
		next := e.Style()
		next.Background = background
		e.Restyle(next)
	}
}

// hand is where the pointer is, and which modifiers stay held.
type hand struct {
	at   geom.Point
	kept editor.Modifiers
}

// play does what a window would for a step.
func play(t *testing.T, e *editor.Editor, step string, h *hand) {
	t.Helper()
	s, err := editortest.Parse(step)
	if err != nil {
		t.Fatal(err)
	}
	if s.Keep(&h.kept) {
		e.Hold(h.kept)
		return
	}
	s.Held = s.With(h.kept)
	if len(s.Points) > 0 { // the modifiers are pressed before the mouse does anything
		e.Hold(s.Held)
		defer func() { e.Hold(h.kept) }()
	}
	move := func(points []geom.Point) {
		for _, p := range points {
			if p == h.at && len(points) == 1 {
				continue // a pointer that is there already doesn't move
			}
			h.at = p
			e.Move(p, s.Held)
		}
	}
	press := func(points []geom.Point) {
		move(points[:1])
		e.Down(points[0], s.Held, false)
		move(points[1:])
	}
	drag := func(points []geom.Point) {
		if e.UnlockButtonAt(points[0]) { // the window has a button there
			e.Unlock()
			return
		}
		press(points)
		e.Up(h.at, s.Held)
	}
	switch s.Verb {
	case "click":
		if s.What == "lock" {
			e.ToggleLock()
		} else {
			e.ClickTool(tool.Type(s.What))
		}
	case "choose":
		if end, head, ok := editortest.Head(s.What); ok {
			e.SetArrowhead(end == "arrowhead_start", head)
			return
		}
		choose, ok := buttons[s.What]
		if !ok {
			t.Fatalf("no button %q", s.What)
		}
		choose(e)
	case "key":
		if e.Writing() != nil && s.What == "Escape" {
			e.Written(true)
		} else {
			e.Press(s.What, s.Held)
		}
	case "type":
		e.Type(s.What)
	case "hold":
		e.Press(" ", s.Held)
	case "release":
		e.Release(" ")
	case "tap", "drag":
		drag(s.Points)
	case "press":
		press(s.Points)
	case "drop":
		move(s.Points)
		e.Up(h.at, s.Held)
	case "let":
		e.Up(h.at, s.Held)
	case "double":
		drag(s.Points)
		drag(s.Points)
		e.DoubleClick(s.Points[0], s.Held)
	case "move":
		move(s.Points)
	case "wheel":
		e.Wheel(s.Points[0], geom.Vector(s.Points[1]), s.Held)
	default:
		t.Fatalf("unknown step %q", step)
	}
}

// TestCases does what was done in the React app, and wants the same outcome.
func TestCases(t *testing.T) {
	m := measurer(t)
	editortest.Run(t, func(t *testing.T, c editortest.Case) {
		e, h := newEditor(m), hand{}
		for _, step := range c.Steps {
			play(t, e, step, &h)
		}
		e.Move(editortest.End, editor.Modifiers{})
		editortest.Check(t, e, c.Want)
	})
}
