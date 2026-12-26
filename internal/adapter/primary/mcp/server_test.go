package mcp

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/disk"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/raster"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/service"
)

// connect starts a server on a new folder, and a client that talks to it.
func connect(t *testing.T) (session *mcp.ClientSession, folder string) {
	t.Helper()
	folder = t.TempDir()
	blobs, err := disk.Open(folder)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = blobs.Close() })
	f, err := fonts.New(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	source := editor.Source{ID: rand.Text, Random: func() float64 { return 1 }, Now: time.Now}
	drawings := service.NewDrawings(blobs, service.NewExporter(f, raster.New(f), time.Now), source, f)
	here, there := mcp.NewInMemoryTransports()
	server, err := NewServer(drawings, Options{Version: "test", Folder: folder}).Connect(t.Context(), here, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	session, err = mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), there, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session, folder
}

// call calls a tool with JSON, and returns what the model reads.
func call(t *testing.T, s *mcp.ClientSession, tool, arguments string) (message string, failed bool) {
	t.Helper()
	r, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: json.RawMessage(arguments)})
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	if len(r.Content) != 1 {
		t.Fatalf("%s: %d parts", tool, len(r.Content))
	}
	return r.Content[0].(*mcp.TextContent).Text, r.IsError
}

func TestTools(t *testing.T) {
	s, _ := connect(t)
	r, err := s.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range r.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" || tool.Title == "" || tool.Annotations == nil {
			t.Errorf("%s isn't described", tool.Name)
		}
		if tool.Annotations.ReadOnlyHint != (tool.Name == "describe_drawing") {
			t.Errorf("%s: read only is %v", tool.Name, tool.Annotations.ReadOnlyHint)
		}
	}
	want := "add_elements create_drawing create_from_mermaid create_graph delete_elements describe_drawing export_png export_svg " +
		"open_drawing organize_elements redo undo update_elements"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("the tools are\n%s, want\n%s", got, want)
	}
}

// TestSession uses each tool once or more, one after the other.
func TestSession(t *testing.T) {
	s, folder := connect(t)
	for _, tt := range []struct{ tool, arguments, want string }{
		{"create_drawing", `{"drawing":"a","background":"#fffce8"}`, "nothing yet"},
		{"add_elements", `{"drawing":"a","elements":[
			{"type":"box","id":"one","text":"One","color":"light blue"},
			{"type":"circle","id":"two","text":"Two","x":400,"y":0,"width":100,"height":80,"fillStyle":"hachure"},
			{"type":"arrow","id":"line","from":"One","to":"two","text":"goes","arrowType":"elbow","endArrowhead":"triangle"},
			{"type":"line","points":[[0,200],[100,300]],"strokeStyle":"dotted"},
			{"type":"sticky note","text":"Milk"}]}`, "New ids: one, two, line, "},
		{"update_elements", `{"drawing":"a","changes":[{"element":"One","text":"Uno","y":50,"textColor":"red","rounded":true}]}`, "Changed."},
		{"organize_elements", `{"drawing":"a","elements":["Uno","Two"],"action":"group"}`, "Done."},
		{"organize_elements", `{"drawing":"a","elements":["one"],"action":"duplicate","dy":500}`, "New ids: "},
		{"describe_drawing", `{"drawing":"a"}`, `"text":"Uno","x":0,"y":50,`},
		{"delete_elements", `{"drawing":"a","elements":["Milk"]}`, "undo brings it back"},
		{"undo", `{"drawing":"a"}`, "a sticky note"},
		{"redo", `{"drawing":"a"}`, "made again"},
		{"open_drawing", `{"drawing":"a"}`, `"from":"one","to":"two"`},
		{"create_graph", `{"drawing":"g","title":"T","direction":"right","nodes":[{"id":"db","label":"Data","group":"back","shape":"circle"}],
			"edges":[{"from":"app","to":"db","style":"dashed","bidirectional":true}],"groups":[{"id":"back"}]}`, "2 texts"},
		{"create_from_mermaid", `{"drawing":"g","source":"sequenceDiagram\n A->>B: hi"}`, "drawn"},
		{"export_svg", `{"drawing":"a","dark":true}`, filepath.Join(folder, "a.svg")},
		{"export_png", `{"drawing":"g","transparent":true}`, filepath.Join(folder, "g.png")},
		{"export_png", `{"drawing":"g","file":"small","scale":1}`, "small.png"},
	} {
		if message, failed := call(t, s, tt.tool, tt.arguments); failed || !strings.Contains(message, tt.want) {
			t.Errorf("%s: %s\nwant it to have %q", tt.tool, message, tt.want)
		}
	}
	var width [2]int
	for i, name := range []string{"g.png", "small.png"} {
		data, err := os.ReadFile(filepath.Join(folder, name))
		if err != nil {
			t.Fatal(err)
		}
		size, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		width[i] = size.Width
	}
	if d := width[0] - 2*width[1]; d < -2 || d > 2 {
		t.Errorf("the pictures are %v wide, want the first twice as wide", width)
	}
}

func TestLongList(t *testing.T) {
	s, _ := connect(t)
	call(t, s, "create_drawing", `{"drawing":"a"}`)
	shape := `{"type":"rectangle","x":0,"y":0},`
	call(t, s, "add_elements", `{"drawing":"a","elements":[`+strings.TrimSuffix(strings.Repeat(shape, mostListed+5), ",")+`]}`)
	if message, _ := call(t, s, "describe_drawing", `{"drawing":"a"}`); !strings.HasSuffix(message, "\n5 more elements are left out.") {
		t.Errorf("it ends with %q", message[max(0, len(message)-60):])
	}
	message, _ := call(t, s, "describe_drawing", `{"drawing":"a","from":300}`)
	if n := strings.Count(message, `"id"`); n != 5 {
		t.Errorf("the rest has %d elements", n)
	}
}

// TestMistakes wants sentences that say what to correct.
func TestMistakes(t *testing.T) {
	s, _ := connect(t)
	call(t, s, "create_graph", `{"drawing":"a","edges":[{"from":"Website","to":"Data"}]}`)
	add := func(el string) string { return `{"drawing":"a","elements":[` + el + `]}` }
	for _, tt := range []struct{ tool, arguments, want string }{
		{"open_drawing", `{"drawing":"b"}`, `There is no file "b.xdraw" in the folder`},
		{"add_elements", add(``), "Give at least one"},
		{"add_elements", add(`{"type":"star"}`), `"star"`},
		{"add_elements", add(`{"type":"box","x":5}`), "Element 1: give both x and y"},
		{"add_elements", add(`{"type":"box","x":1e9,"y":0}`), "x has to be from"},
		{"add_elements", add(`{"type":"box","color":"mauve"}`), `unknown color "mauve"`},
		{"add_elements", add(`{"type":"box","strokeStyle":"wavy"}`), "use one of dashed, dotted, solid"},
		{"add_elements", add(`{"type":"box","opacity":101}`), "opacity has to be from 0 to 100"},
		{"update_elements", `{"drawing":"a","changes":[{"element":"Websit","x":1}]}`, `did you mean "Website"?`},
		{"organize_elements", `{"drawing":"a","elements":["Website"],"action":"dance"}`, "bring_to_front"},
		{"create_graph", `{"drawing":"a"}`, "There is nothing to draw yet"},
		{"create_from_mermaid", `{"drawing":"a","source":""}`, "The Mermaid code is missing."},
		{"export_png", `{"drawing":"a","scale":-1}`, "Scale has to be from 0 to 20."},
	} {
		if message, failed := call(t, s, tt.tool, tt.arguments); !failed || !strings.Contains(message, tt.want) {
			t.Errorf("%s %s: %s\nwant it to have %q", tt.tool, tt.arguments, message, tt.want)
		}
	}
}
