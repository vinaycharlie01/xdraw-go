package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/disk"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/diagram"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/paritytest"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

type fakePixels struct{ err error }

func (f fakePixels) PNG(_ context.Context, svg string, _ bool) ([]byte, error) {
	return []byte("PNG of " + svg[:4]), f.err
}

func newDrawings(t *testing.T) (*Drawings, string) {
	t.Helper()
	folder := t.TempDir()
	files, err := disk.Open(folder)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = files.Close() })
	n := 0
	source := editor.Source{
		ID:     func() string { n++; return fmt.Sprint("id", n) },
		Random: func() float64 { n++; return float64(n) },
		Now:    time.Now,
	}
	exporter := NewExporter(fakeFonts{}, fakePixels{&port.Incomplete{Err: errors.New("no emojis")}}, time.Now)
	return NewDrawings(files, exporter, source, paritytest.Ruler{}), folder
}

func shape(id, text string) port.NewElement {
	return port.NewElement{Draft: editor.Draft{ID: id, Type: element.Rect, Text: text}}
}

func add(t *testing.T, s *Drawings, name string, elements ...port.NewElement) port.Drawing {
	t.Helper()
	d, err := s.Add(t.Context(), name, elements)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func ids(d port.Drawing) string {
	var out []string
	for _, it := range d.Items {
		out = append(out, it.ID)
	}
	return strings.Join(out, " ")
}

func TestDrawings(t *testing.T) {
	s, folder := newDrawings(t)
	ctx := t.Context()
	d, err := s.Create(ctx, "plans/a", "light blue")
	if err != nil || d.Name != "plans/a.xdraw" || d.CanUndo {
		t.Fatalf("created %+v, %v", d, err)
	}
	if data, err := os.ReadFile(filepath.Join(folder, "plans", "a.xdraw")); err != nil || !strings.Contains(string(data), "#a5d8ff") {
		t.Errorf("the file is %s, %v", data, err)
	}
	arrow := port.NewElement{Draft: editor.Draft{ID: "xy", Type: element.Arrow, From: "First", To: "y"}, Color: "red"}
	d = add(t, s, "plans/a", shape("x", "First"), shape("y", "Second"), arrow)
	if ids(d) != "x y xy" || strings.Join(d.New, " ") != "x y xy" || d.Items[2].Start != "x" || d.Items[2].Finish != "y" || d.Items[2].Stroke != "#ef4444" {
		t.Errorf("added %+v", d)
	}
	if x, y := d.Items[0].Box, d.Items[1].Box; x[2]+nextTo != y[0] || x[1] != y[1] {
		t.Errorf("x is at %v and y at %v, want them next to each other", x, y)
	}
	d, err = s.Update(ctx, "plans/a", []port.ElementChange{
		{Element: "First", Change: editor.Change{Text: new("Second")}},
		{Element: "Second", Change: editor.Change{Text: new("First")}, Color: "green"},
	})
	if err != nil || d.Items[0].Text != "Second" || d.Items[1].Text != "First" || d.Items[1].Fill != "#b2f2bb" {
		t.Errorf("changed to %+v, %v", d.Items, err)
	}
	for _, tt := range []struct {
		action port.Action
		of     []string
		want   string // ids, bottom to top
		ok     func(d port.Drawing) bool
	}{
		{port.ActionToFront, []string{"x"}, "y xy x", nil},
		{port.ActionBackward, []string{"x"}, "y x xy", nil},
		{port.ActionToBack, []string{"xy"}, "xy y x", nil},
		{port.ActionForward, []string{"y"}, "xy x y", nil},
		{port.ActionGroup, []string{"x", "y"}, "xy x y", func(d port.Drawing) bool { return d.Items[1].Group != "" && d.Items[1].Group == d.Items[2].Group }},
		{port.ActionUngroup, []string{"x"}, "xy x y", func(d port.Drawing) bool { return d.Items[1].Group == "" }},
	} {
		d, err := s.Organize(ctx, "plans/a", tt.of, port.Organizing{Action: tt.action})
		if err != nil || ids(d) != tt.want || tt.ok != nil && !tt.ok(d) {
			t.Errorf("%s: %s, %v, want %s", tt.action, ids(d), err, tt.want)
		}
	}
	d, err = s.Organize(ctx, "plans/a", []string{"y"}, port.Organizing{Action: port.ActionDuplicate, By: geom.Vector{0, 300}})
	if err != nil || len(d.Items) != 4 || len(d.New) != 1 {
		t.Errorf("duplicated: %+v, %v", d, err)
	}
	if d, err = s.Delete(ctx, "plans/a", []string{"x", "y"}); err != nil || len(d.Items) != 2 {
		t.Errorf("deleted: %s, %v", ids(d), err)
	}
	if d, err = s.Undo(ctx, "plans/a"); err != nil || len(d.Items) != 4 || !d.CanRedo {
		t.Errorf("undone: %+v, %v", d, err)
	}
	if d, err = s.Redo(ctx, "plans/a"); err != nil || len(d.Items) != 2 || d.CanRedo {
		t.Errorf("redone: %+v, %v", d, err)
	}
}

// TestDrawingsChangedOutside wants what the user does in the app to count.
func TestDrawingsChangedOutside(t *testing.T) {
	s, folder := newDrawings(t)
	if _, err := s.Create(t.Context(), "a", ""); err != nil {
		t.Fatal(err)
	}
	add(t, s, "a", shape("x", ""))
	file := filepath.Join(folder, "a.xdraw")
	if err := os.WriteFile(file, []byte(strings.ReplaceAll(box, `"a"`, `"user"`)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Undo(t.Context(), "a"); err == nil {
		t.Error("undo went back over what the user did")
	}
	if d := add(t, s, "a", shape("y", "")); ids(d) != "user y" {
		t.Errorf("the drawing has %q", ids(d))
	}
	if err := os.WriteFile(file, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add(t.Context(), "a", []port.NewElement{shape("z", "")}); err == nil {
		t.Error("a broken file was written over")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(t.Context(), "a"); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("a deleted drawing: %v", err)
	}
}

func TestDrawingsOpenExcalidraw(t *testing.T) {
	s, folder := newDrawings(t)
	other := strings.Replace(box, "xdraw", "excalidraw", 1)
	if err := os.WriteFile(filepath.Join(folder, "b.excalidraw"), []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := s.Open(t.Context(), "b.excalidraw")
	if err != nil || d.Name != "b.xdraw" || ids(d) != "a" || len(d.Warnings) != 1 {
		t.Errorf("opened %+v, %v", d, err)
	}
	if data, _ := os.ReadFile(filepath.Join(folder, "b.excalidraw")); string(data) != other {
		t.Error("the original changed")
	}
	if _, err := s.Open(t.Context(), "b.excalidraw"); err == nil {
		t.Error("the copy was written over")
	}
}

func TestDrawingsDiagrams(t *testing.T) {
	s, _ := newDrawings(t)
	g := &diagram.Graph{Edges: []diagram.Edge{{From: "a", To: "b", EndHead: element.HeadArrow}}}
	first, err := s.Graph(t.Context(), "g", g)
	if err != nil || ids(first) != "a b e1" {
		t.Fatalf("drew %q, %v", ids(first), err)
	}
	second, err := s.Mermaid(t.Context(), "g", "graph TD\n a --> b\n click a x")
	if err != nil || strings.Join(second.New, " ") != "a-2 b-2 e1-2" || len(second.Warnings) != 1 {
		t.Fatalf("drew %v, %v", second, err)
	}
	if low, high := first.Items[1].Box, second.Items[3].Box; high[1] < low[3]+50 {
		t.Errorf("the second at %v isn't below the first at %v", high, low)
	}
	if last := second.Items[5]; last.Start != "a-2" || last.Finish != "b-2" {
		t.Errorf("the new arrow connects %q and %q", last.Start, last.Finish)
	}
	if d, err := s.Undo(t.Context(), "g"); err != nil || ids(d) != "a b e1" {
		t.Errorf("undone: %q, %v", ids(d), err)
	}
}

func TestDrawingsExport(t *testing.T) {
	s, folder := newDrawings(t)
	if _, err := s.Create(t.Context(), "a", ""); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		request             port.ImageRequest
		file, starts, fails string
		warnings            int
	}{
		{request: port.ImageRequest{}, file: "a.svg", starts: "<svg"},
		{request: port.ImageRequest{}, fails: "already exists"},
		{request: port.ImageRequest{Replace: true}, file: "a.svg", starts: "<svg"},
		{request: port.ImageRequest{Pixels: true}, file: "a.png", starts: "PNG of <svg", warnings: 1},
		{request: port.ImageRequest{Pixels: true, File: "out/b.png"}, file: "out/b.png", starts: "PNG"},
		{request: port.ImageRequest{File: "../b"}, fails: "can't be the name"},
	} {
		file, warnings, err := s.Export(t.Context(), "a", tt.request)
		if tt.fails != "" {
			if err == nil || !strings.Contains(err.Error(), tt.fails) {
				t.Errorf("%+v: %v, want it to mention %q", tt.request, err, tt.fails)
			}
			continue
		}
		data, _ := os.ReadFile(filepath.Join(folder, filepath.FromSlash(file)))
		if err != nil || file != tt.file || !strings.HasPrefix(string(data), tt.starts) || len(warnings) < tt.warnings {
			t.Errorf("%+v: wrote %.20q to %q with %v, %v", tt.request, data, file, warnings, err)
		}
	}
}

func TestDrawingsInvalid(t *testing.T) {
	s, folder := newDrawings(t)
	ctx := t.Context()
	if _, err := s.Create(ctx, "a", ""); err != nil {
		t.Fatal(err)
	}
	add(t, s, "a", shape("x", "Here"))
	before, _ := os.ReadFile(filepath.Join(folder, "a.xdraw"))
	organize := func(a port.Action, of ...string) func() error {
		return func() error { _, err := s.Organize(ctx, "a", of, port.Organizing{Action: a}); return err }
	}
	create := func(name, background string) func() error {
		return func() error { _, err := s.Create(ctx, name, background); return err }
	}
	for name, tt := range map[string]struct {
		do   func() error
		want string
	}{
		"exists":         {create("a", ""), "already exists"},
		"no name":        {create(" ", ""), "can't be the name"},
		"outside":        {create("../b", ""), "can't be the name"},
		"absolute":       {create("/tmp/b", ""), "can't be the name"},
		"hidden":         {create(".git/b", ""), "can't be the name"},
		"for Windows":    {create(`c:\b`, ""), "can't be the name"},
		"color":          {create("b", "mauve"), "unknown color"},
		"see-through":    {create("b", "transparent"), "see-through"},
		"no such file":   {func() error { _, err := s.Open(ctx, "zz"); return err }, "there is no file"},
		"one fails":      {func() error { _, err := s.Add(ctx, "a", []port.NewElement{shape("n", ""), shape("x", "")}); return err }, "element 2"},
		"typo":           {func() error { _, err := s.Delete(ctx, "a", []string{"Hre"}); return err }, `did you mean "Here"`},
		"nothing given":  {func() error { _, err := s.Delete(ctx, "a", nil); return err }, "which elements"},
		"group of one":   {organize(port.ActionGroup, "x"), "at least two"},
		"unknown action": {organize("dance", "x"), "unknown action"},
		"nothing undone": {func() error { _, err := s.Redo(ctx, "a"); return err }, "nothing to redo"},
		"mermaid":        {func() error { _, err := s.Mermaid(ctx, "b", "gantt"); return err }, "gantt"},
	} {
		if err := tt.do(); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v, want it to mention %q", name, err, tt.want)
		}
	}
	if after, _ := os.ReadFile(filepath.Join(folder, "a.xdraw")); string(after) != string(before) {
		t.Error("the file changed")
	}
	if files, _ := os.ReadDir(folder); len(files) != 1 {
		t.Errorf("the folder has %v", files)
	}
}

// TestDrawingsMany opens more drawings than are kept.
func TestDrawingsMany(t *testing.T) {
	s, _ := newDrawings(t)
	for i := range openDrawings + 3 {
		name := fmt.Sprint(i)
		if _, err := s.Create(t.Context(), name, ""); err != nil {
			t.Fatal(err)
		}
		add(t, s, name, shape("x", ""))
	}
	if len(s.open) != openDrawings {
		t.Errorf("%d are open", len(s.open))
	}
	if d, err := s.Open(t.Context(), "0"); err != nil || d.CanUndo || ids(d) != "x" {
		t.Errorf("the first is %+v, %v", d, err)
	}
	if d, err := s.Open(t.Context(), fmt.Sprint(openDrawings+2)); err != nil || !d.CanUndo {
		t.Errorf("the last is %+v, %v", d, err)
	}
}
