package diagram

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/paritytest"
)

// places checks that shapes don't cover one another, except for zones, and that
// arrows start and end at the shapes they are attached to. It returns the boxes.
func places(t *testing.T, drafts []editor.Draft) map[string]box {
	t.Helper()
	r, boxes := ruler{paritytest.Ruler{}}, map[string]box{}
	var solid []string
	for _, d := range drafts {
		if _, there := boxes[d.ID]; there || d.ID == "" {
			t.Errorf("the id %q isn't unique", d.ID)
		}
		b := r.boxOf(d)
		boxes[d.ID] = b
		switch zone := d.Opacity != nil; {
		case zone, len(d.Points) > 0, d.Type == element.Text:
		default:
			for _, other := range solid {
				if o := boxes[other]; o.X < b.right() && b.X < o.right() && o.Y < b.bottom() && b.Y < o.bottom() {
					t.Errorf("%q at %v covers %q at %v", d.ID, b, other, o)
				}
			}
			solid = append(solid, d.ID)
		}
		for i, id := range []string{d.From, d.To} {
			if id == "" {
				continue
			}
			p := d.Points[i*(len(d.Points)-1)]
			b, there := boxes[id]
			if !there || p[0] < b.X-1 || p[0] > b.right()+1 || p[1] < b.Y-1 || p[1] > b.bottom()+1 {
				t.Errorf("an end of %q at %v isn't at %q, which is at %v", d.ID, p, id, b)
			}
		}
	}
	return boxes
}

func TestGraphLayout(t *testing.T) {
	inside := func(a, b box) bool {
		return a.X >= b.X && a.Y >= b.Y && a.right() <= b.right() && a.bottom() <= b.bottom()
	}
	for dir, follows := range map[string]func(a, b box) bool{
		"down":  func(a, b box) bool { return a.bottom() < b.Y },
		"up":    func(a, b box) bool { return a.Y > b.bottom() },
		"right": func(a, b box) bool { return a.right() < b.X },
		"left":  func(a, b box) bool { return a.X > b.right() },
	} {
		t.Run(dir, func(t *testing.T) {
			g := &Graph{
				Title: "Title", Direction: dir,
				Nodes: []Node{
					{ID: "a", Label: "a label that is long enough to wrap over lines"}, {ID: "b", Shape: "decision", Group: "g"},
					{ID: "c", Shape: "circle", Group: "in"}, {ID: "d", Group: "in"}, {ID: "e", Color: "#000000"}, {ID: "lonely"},
				},
				Edges: []Edge{
					{From: "a", To: "b", Label: "go", EndHead: "arrow"}, {From: "a", To: "b", Style: "dashed"}, {From: "b", To: "c"},
					{From: "c", To: "d"}, {From: "d", To: "a", Label: "back"}, {From: "a", To: "a"}, {From: "a", To: "e"}, {From: "e", To: "in"},
				},
				Groups: []Group{{ID: "g", Label: "Outer"}, {ID: "in", Label: "Inner", Parent: "g"}},
			}
			drafts, err := g.Layout(paritytest.Ruler{})
			if err != nil {
				t.Fatal(err)
			}
			b := places(t, drafts)
			if !inside(b["in"], b["g"]) || !inside(b["c"], b["in"]) || !inside(b["b"], b["g"]) {
				t.Error("a group doesn't contain what is in it")
			}
			if !follows(b["a"], b["g"]) {
				t.Errorf("a at %v and what follows at %v don't go %s", b["a"], b["g"], dir)
			}
			for _, d := range drafts {
				if d.ID == "e" && *d.TextColor != light {
					t.Errorf("dark letters on %s", *d.Background)
				}
			}
		})
	}
}

func TestGraphLayoutInvalid(t *testing.T) {
	a := []Node{{ID: "a"}}
	for name, tt := range map[string]struct {
		g    Graph
		want string
	}{
		"empty":             {Graph{}, "nothing to draw"},
		"duplicate node":    {Graph{Nodes: []Node{{ID: "a"}, {ID: "a"}}}, "own id"},
		"typo in edge end":  {Graph{Nodes: []Node{{ID: "database"}}, Edges: []Edge{{From: "database", To: "databse"}}}, `did you mean "database"?`},
		"no edge end":       {Graph{Nodes: a, Edges: []Edge{{From: "a"}}}, "from and to"},
		"group cycle":       {Graph{Nodes: a, Groups: []Group{{ID: "g", Parent: "h"}, {ID: "h", Parent: "g"}}}, "group"},
		"unknown shape":     {Graph{Nodes: []Node{{ID: "a", Shape: "star"}}}, `unknown shape "star"`},
		"unknown color":     {Graph{Nodes: []Node{{ID: "a", Color: "mauve"}}}, `unknown color "mauve"`},
		"unknown direction": {Graph{Nodes: a, Direction: "XX"}, `unknown direction "XX"`},
		"unknown style":     {Graph{Nodes: a, Edges: []Edge{{From: "a", To: "a", Style: "wavy"}}}, `unknown style "wavy"`},
		"too many nodes":    {Graph{Nodes: make([]Node, MaxNodes+1)}, "limit"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := tt.g.Layout(paritytest.Ruler{}); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

// TestGraphLayoutLarge lays out the worst graph the limits allow: a long chain
// that many edges skip over.
func TestGraphLayoutLarge(t *testing.T) {
	g := &Graph{}
	for i := range MaxNodes {
		g.Nodes = append(g.Nodes, Node{ID: fmt.Sprint(i)})
		if i > 0 {
			g.Edges = append(g.Edges, Edge{From: fmt.Sprint(i - 1), To: fmt.Sprint(i)})
		}
	}
	for i := 0; len(g.Edges) < MaxEdges; i++ {
		g.Edges = append(g.Edges, Edge{From: fmt.Sprint(i % 20), To: fmt.Sprint(MaxNodes - 1 - i%17)})
	}
	start := time.Now()
	if _, err := g.Layout(paritytest.Ruler{}); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 30*time.Second {
		t.Errorf("it took %v", d)
	}
}

func TestSequenceLayout(t *testing.T) {
	s := &Sequence{
		Title:        "T",
		Participants: []Participant{{ID: "a", Actor: true}, {ID: "b"}, {ID: "c", Label: "Service"}},
		Steps: []Step{
			{Kind: StepBlockStart, Text: "loop"},
			{Kind: StepMessage, From: "a", To: "c", Text: "a rather long message label", Head: "arrow"},
			{Kind: StepBlockStart, Text: "alt"}, {Kind: StepMessage, From: "c", To: "c", Text: "think"},
			{Kind: StepBlockElse, Text: "else"}, {Kind: StepNote, From: "c", To: "c", Text: "note", Side: "right"},
			{Kind: StepBlockEnd}, {Kind: StepBlockEnd},
			{Kind: StepNote, From: "a", To: "b", Text: "over both", Side: "over"},
		},
	}
	drafts, err := s.Layout(paritytest.Ruler{})
	if err != nil {
		t.Fatal(err)
	}
	places(t, drafts)
	s.Steps = append(s.Steps, Step{Kind: StepMessage, From: "a", To: "zz"})
	if _, err := s.Layout(paritytest.Ruler{}); err == nil {
		t.Error("a message to an unknown participant was drawn")
	}
}

func TestPaint(t *testing.T) {
	for _, tt := range []struct{ in, fill, stroke, err string }{
		{"light blue", "#a5d8ff", "#4a9eed", ""},
		{"Green", "#b2f2bb", "#22c55e", ""},
		{"#123456", "#123456", "#123456", ""},
		{"transparent", "transparent", "transparent", ""},
		{"gren", "", "", `did you mean "green"`},
	} {
		fill, stroke, err := Paint(tt.in)
		if tt.err != "" {
			if err == nil || !strings.Contains(err.Error(), tt.err) {
				t.Errorf("Paint(%q): error %v", tt.in, err)
			}
			continue
		}
		if fill != tt.fill || stroke != tt.stroke || err != nil {
			t.Errorf("Paint(%q) = %q, %q, %v", tt.in, fill, stroke, err)
		}
	}
}

func shapes() []*element.Element {
	label := "Web app"
	return []*element.Element{
		{ID: "a", Type: element.Rect, Width: 100.4, Height: 50, BackgroundColor: "#a5d8ff", BoundElements: []element.BoundElement{{ID: "al", Type: "text"}}},
		{ID: "al", Type: element.Text, Text: "Web\napp", OriginalText: label, ContainerID: new("a"), Width: 10, Height: 10},
		{ID: "b", Type: element.Ellipse, X: 200, Y: -20, Width: 50, Height: 50, BackgroundColor: "transparent", GroupIDs: []string{"in", "out"}},
		{ID: "t1", Type: element.Text, OriginalText: "Same", Y: 90, Width: 10, Height: 10},
		{ID: "t2", Type: element.Text, OriginalText: "same", Y: 90, Width: 10, Height: 10},
		{ID: "ab", Type: element.Arrow, Points: []geom.Point{{0, 0}, {10, 0}}, Width: 10, StartBinding: &element.Binding{ElementID: "a"}, EndBinding: &element.Binding{ElementID: "b"}},
	}
}

func TestDescribe(t *testing.T) {
	items := Describe(shapes())
	if got, want := Contents(items), "a rectangle, an ellipse, 2 texts and an arrow"; got != want {
		t.Errorf("Contents: %q, want %q", got, want)
	}
	if got := Contents(nil); got != "nothing yet" {
		t.Errorf("an empty drawing has %q", got)
	}
	a, b, ab := items[0], items[1], items[4]
	if a.Text != "Web app" || a.Fill != "#a5d8ff" || a.Box[2] != 100 || b.Fill != "" || b.Group != "out" || ab.Start != "a" || ab.Finish != "b" {
		t.Errorf("described as %+v", items)
	}
	if got := Below(shapes()); math.Abs(got[1]-180) > 1 || got[0] != 0 {
		t.Errorf("below it is %v", got)
	}
}

func TestFind(t *testing.T) {
	for ref, want := range map[string]string{"a": "a", "al": "a", "web APP": "a", "ab": "ab"} {
		if got, err := Find(shapes(), ref); got != want || err != nil {
			t.Errorf("Find(%q) = %q, %v", ref, got, err)
		}
	}
	for ref, want := range map[string]string{"Web ap": `did you mean "Web app"?`, "Same": "t1, t2", "": "nothing called"} {
		if _, err := Find(shapes(), ref); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Find(%q): %v, want it to mention %q", ref, err, want)
		}
	}
}
