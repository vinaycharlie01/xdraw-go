// Package editortest holds what the React app did in a table of cases: steps,
// and what they led to. The editor, and the window around it, are tested with
// the same table.
package editortest

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// Width and Height are the size of the window that was recorded.
const (
	Width  = 1280
	Height = 800
)

// End is where the pointer goes after the last step, out of the way.
var End = geom.Point{640, 720}

// tolerance is how much numbers may differ.
const tolerance = 1e-3

//go:embed cases.json
var recorded []byte

// Case is a row of the table.
type Case struct {
	Name  string   `json:"name"`
	Steps []string `json:"steps"`
	Want  Outcome  `json:"want"`
}

// Outcome is what an editor holds after the steps.
type Outcome struct {
	Tool     string           `json:"tool"`
	Locked   bool             `json:"locked"`
	Hint     string           `json:"hint"` // with <kbd> around keys
	Scroll   geom.Point       `json:"scroll"`
	Zoom     float64          `json:"zoom"`
	Selected []int            `json:"selected"` // as positions in Elements
	Elements []map[string]any `json:"elements"`

	tolerance float64 // of what is in the elements
}

// Step is something a person does.
type Step struct {
	Verb   string // click, choose, key, type, hold, release, tap, double, move, drag, press, drop, let or wheel
	What   string // the tool, button, key or text
	Points []geom.Point
	Held   editor.Modifiers
}

// Different says why the port does something else than the React app in a case.
// Those are left out, and listed here so that nobody takes them for done.
var Different = map[string]string{
	"bind label the arrow":                        "the React app saves where the label was before the shape moved, and puts it on the arrow when it draws; the port saves where it is",
	"elbow labelled follows":                      "the same as for the label of any other arrow",
	"elbow end dragged to top":                    "the React app doesn't bind the end when the very last move of the pointer changed how many corners the arrow has; the port always binds it where it was dropped",
	"zoom in to the end":                          "the React app loses a turn of the wheel right after it zoomed; the port doesn't",
	"points labelled drag the end":                "the same as for the label of any other arrow",
	"points bound click the arrow":                "the React app lets go of the end of a bound arrow when its line is clicked while its points are edited; the port only picks no point",
	"points undo deleting all":                    "the React app needs a second Ctrl + Z to bring back a line all points of which were deleted, and doesn't select it; the port does it with one",
	"points undo dragging the line":               "the React app can't undo anything anymore after a line was dragged while its points are edited; the port undoes the drag",
	"points alt move then escape":                 "the React app keeps the point that follows the pointer with Alt when Escape is pressed; the port drops it, as it does without Alt",
	"polygon fill a line whose ends are near":     "the React app keeps the size that the line had before its last point joined the first; the port saves the size of its points",
	"label along then move the shape":             "the same as for the label of any other arrow",
	"label along then an end":                     "the same as for the label of any other arrow",
	"label along with alt":                        "the same as for the label of any other arrow",
	"label along of an arrow that isn't selected": "the same as for the label of any other arrow",
	"label along by the knob":                     "the same as for the label of any other arrow",
	"label along under a shape":                   "the same as for the label of any other arrow",
	"label along among several":                   "the same as for the label of any other arrow",
	"label along then sharp resize":               "the same as for the label of any other arrow",
	"unbinding click by click with ctrl":          "the React app doesn't select a new arrow when Ctrl is held at the click that ends it; the port does, as it does without",
	"label click in points":                       "the React app is left with knobs on an arrow that isn't selected, and saves nothing; the port goes on editing the points",
	"inside types then click":                     "the React app also counts the label of a shape in a group as selected; in the port a label is selected with its shape",
	"align frame takes along":                     "the React app moves only the frame and leaves behind what is in it; the port takes that along, as dragging does",
	"points alt and shift click":                  "the React app locks the angle of a new point from the last point but one until the pointer moves again; the port always does from the last",
}

// seeded are cases that turn or resize a curved line, or snap to one. Its box is that of the
// curve as drawn by hand, which is another one for every random seed, so that
// the React app itself ends up to a pixel or two elsewhere each time.
var seeded = map[string]float64{
	"bind turn two":                        2,
	"bind resize a bent arrow bound twice": 1,
	"snap resize line":                     5,
	"snap line":                            2,
	"snap arrow":                           2,
	"snap label of an arrow":               2,
	"snap an arrow":                        1.1,
	"snap an arrow unties":                 1,
	"align attached arrow too":             1.1,
	"align arrow and shape":                1.1,
	"align line":                           1.1,
	// not by chance: the end of the arrow moves by 0.002, and the React app saves
	// its label where that was before
	"tip arrow with a label":  2e-3,
	"label along then a type": 2e-3, // the same
}

// Run runs a test for each case.
func Run(t *testing.T, test func(t *testing.T, c Case)) {
	t.Helper()
	var cases []Case
	if err := json.Unmarshal(recorded, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if why := Different[c.Name]; why != "" {
				t.Skip(why)
			}
			c.Want.tolerance = max(tolerance, seeded[c.Name])
			test(t, c)
		})
	}
}

// Parse reads a step. Modifiers come first, joined by a plus.
func Parse(step string) (Step, error) {
	verb, what, _ := strings.Cut(step, " ")
	s := Step{What: what}
	for word := range strings.SplitSeq(verb, "+") {
		switch word {
		case "shift":
			s.Held.Shift = true
		case "ctrl":
			s.Held.Ctrl = true
		case "alt":
			s.Held.Alt = true
		default:
			s.Verb = word
		}
	}
	switch s.Verb {
	case "":
		s.Verb = "key"
	case "type":
		s.What = strings.ReplaceAll(what, `\n`, "\n")
	case "tap", "double", "move", "drag", "press", "drop", "wheel":
		for word := range strings.FieldsSeq(what) {
			x, y, _ := strings.Cut(word, ",")
			var p geom.Point
			var errX, errY error
			p[0], errX = strconv.ParseFloat(x, 64)
			p[1], errY = strconv.ParseFloat(y, 64)
			if errX != nil || errY != nil {
				return s, fmt.Errorf("step %q: %q isn't a point", step, word)
			}
			s.Points = append(s.Points, p)
		}
	}
	return s, nil
}

// Keep changes the modifiers that stay held from step to step, if that is what
// the step does.
func (s Step) Keep(kept *editor.Modifiers) bool {
	if s.Verb != "hold" && s.Verb != "release" {
		return false
	}
	switch down := s.Verb == "hold"; s.What {
	case "shift":
		kept.Shift = down
	case "ctrl":
		kept.Ctrl = down
	case "alt":
		kept.Alt = down
	default:
		return false
	}
	return true
}

// With are the modifiers held in a step, with those that stay held.
func (s Step) With(kept editor.Modifiers) editor.Modifiers {
	return editor.Modifiers{Shift: s.Held.Shift || kept.Shift, Alt: s.Held.Alt || kept.Alt, Ctrl: s.Held.Ctrl || kept.Ctrl}
}

// Head reads which end of an arrow a step chooses a head for, and the head,
// which is "" for none.
func Head(what string) (end string, head element.Arrowhead, ok bool) {
	end, name, ok := strings.Cut(what, " ")
	if name == "none" {
		name = ""
	}
	return end, element.Arrowhead(name), ok
}

// Check compares an editor with what was recorded, but for the hint.
func Check(t *testing.T, e *editor.Editor, want Outcome) {
	t.Helper()
	tools, view := e.Tools(), e.View()
	if string(tools.Active.Type) != want.Tool || tools.Active.Locked != want.Locked {
		t.Errorf("tool %q, locked %t; want %q, %t", tools.Active.Type, tools.Active.Locked, want.Tool, want.Locked)
	}
	if !near(view.Zoom, want.Zoom, tolerance) || !near(view.Scroll[0], want.Scroll[0], tolerance) || !near(view.Scroll[1], want.Scroll[1], tolerance) {
		t.Errorf("view %v, want scroll %v, zoom %v", view, want.Scroll, want.Zoom)
	}
	var selected []int
	for i, el := range e.Elements() {
		if e.Selected(el.ID) {
			selected = append(selected, i)
		}
	}
	if fmt.Sprint(selected) != fmt.Sprint(want.Selected) {
		t.Errorf("selected %v, want %v", selected, want.Selected)
	}
	data, err := e.Save()
	if err != nil {
		t.Fatal(err)
	}
	var saved struct{ Elements []map[string]any }
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Elements) != len(want.Elements) {
		t.Fatalf("%d elements, want %d", len(saved.Elements), len(want.Elements))
	}
	places := map[string]string{}
	for i, el := range saved.Elements {
		if id, ok := el["id"].(string); ok {
			places[id] = "#" + strconv.Itoa(i)
		}
	}
	for i, el := range want.Elements {
		for name, value := range el {
			if list, ok := value.([]any); ok && len(list) == 0 && saved.Elements[i][name] == nil {
				continue // boundElements, after undoing
			}
			if got := placed(saved.Elements[i][name], places); !same(name, got, value, want.tolerance) {
				t.Errorf("element %d: %s is %v, want %v", i, name, got, value)
			}
		}
	}
}

func near(a, b, tolerance float64) bool { return math.Abs(a-b) <= tolerance }

// placed replaces ids by the positions of what they name, such as "#2".
func placed(v any, places map[string]string) any {
	switch v := v.(type) {
	case string:
		if place, ok := places[v]; ok {
			return place
		}
	case []any:
		for i := range v {
			v[i] = placed(v[i], places)
		}
	case map[string]any:
		for name := range v {
			v[name] = placed(v[name], places)
		}
	}
	return v
}

// same compares JSON values. The ids are different every time: newer cases hold
// positions instead, like #2, and the ids in the others aren't compared.
func same(name string, got, want any, tolerance float64) bool {
	switch want := want.(type) {
	case float64:
		x, ok := got.(float64)
		return ok && near(x, want, tolerance)
	case string:
		s, ok := got.(string)
		named := name == "id" || name == "frameId" || name == "containerId" || name == "elementId"
		return ok && (s == want || named && !strings.HasPrefix(want, "#"))
	case []any:
		list, ok := got.([]any)
		if !ok || len(list) != len(want) {
			return false
		}
		for i := range want {
			if name != "groupIds" && !same(name, list[i], want[i], tolerance) {
				return false
			}
		}
		return true
	case map[string]any:
		m, ok := got.(map[string]any)
		if !ok {
			return false
		}
		for key := range want {
			if !same(key, m[key], want[key], tolerance) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(got, want)
}
