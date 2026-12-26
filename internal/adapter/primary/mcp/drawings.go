package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/diagram"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// mostListed is how many elements are listed at once, to keep replies short.
const mostListed = 300

// registerDrawings adds the tools for drawings as a whole.
func (t *tools) registerDrawings(s *mcp.Server) {
	offer(s, "create_drawing", "New drawing",
		"Makes an empty drawing to add elements to. It fails if there is a drawing with that name. "+
			"create_graph and create_from_mermaid don't need it: they make the drawing themselves.", adds, t.create)
	offer(s, "open_drawing", "Open drawing",
		"Opens a drawing from the folder of the server and lists what is in it. "+
			"A .excalidraw file is copied to a .xdraw file first, and stays as it is.", adds, t.open)
	offer(s, "describe_drawing", "Describe drawing",
		"Lists what is in a drawing, also what the user changed in the app: ids, types, texts, places, sizes and colors, and what the arrows connect. "+
			"Places are the top left, in pixels; y grows downwards.", reads, t.describe)
	offer(s, "undo", "Undo", "Takes back the last change that was made to a drawing with these tools. What one call did is one step.", adds, t.undo)
	offer(s, "redo", "Redo", "Makes a change again that was undone.", adds, t.redo)
	offer(s, "export_svg", "Export as SVG",
		"Writes a drawing as an SVG image into the folder of the drawing, with its fonts, so that it looks the same everywhere and stays sharp at any size. Good for web pages and documents.", replaces, t.exportSVG)
	offer(s, "export_png", "Export as PNG",
		"Writes a drawing as a PNG picture into the folder of the drawing. Good for chats, slides and wherever an SVG isn't taken.", replaces, t.exportPNG)
}

type drawingInput struct {
	Drawing string `json:"drawing" jsonschema:"Name of the drawing, such as login flow. It can be in a folder: plans/login flow."`
}

type createInput struct {
	drawingInput
	Background string `json:"background,omitempty" jsonschema:"Color of the canvas; white by default."`
}

func (t *tools) create(ctx context.Context, in createInput) (string, *changed, error) {
	d, err := t.drawings.Create(ctx, in.Drawing, in.Background)
	return t.changed("Made it.", d, err)
}

func (t *tools) undo(ctx context.Context, in drawingInput) (string, *changed, error) {
	d, err := t.drawings.Undo(ctx, in.Drawing)
	return t.changed("The last change is undone.", d, err)
}

func (t *tools) redo(ctx context.Context, in drawingInput) (string, *changed, error) {
	d, err := t.drawings.Redo(ctx, in.Drawing)
	return t.changed("The change is made again.", d, err)
}

type listed struct {
	Drawing  string   `json:"drawing"`
	File     string   `json:"file"`
	Contents string   `json:"contents"`
	Elements []item   `json:"elements"`
	Left     int      `json:"left,omitempty" jsonschema:"How many more elements there are; continue with from."`
	Warnings []string `json:"warnings,omitempty"`
}

type item struct {
	ID          string  `json:"id"`
	Type        string  `json:"type"`
	Text        string  `json:"text,omitempty"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	StrokeColor string  `json:"strokeColor,omitempty"`
	Background  string  `json:"backgroundColor,omitempty"`
	From        string  `json:"from,omitempty"`
	To          string  `json:"to,omitempty"`
	Frame       string  `json:"frame,omitempty"`
	Group       string  `json:"group,omitempty"`
	Locked      bool    `json:"locked,omitempty"`
}

type describeInput struct {
	drawingInput
	From int `json:"from,omitempty" jsonschema:"How many elements to leave out, for the rest of a long list."`
}

func (t *tools) open(ctx context.Context, in drawingInput) (string, *listed, error) {
	return t.list(ctx, in.Drawing, 0)
}

func (t *tools) describe(ctx context.Context, in describeInput) (string, *listed, error) {
	return t.list(ctx, in.Drawing, in.From)
}

func (t *tools) list(ctx context.Context, name string, from int) (string, *listed, error) {
	d, err := t.drawings.Open(ctx, name)
	if err != nil {
		return "", nil, err
	}
	out := &listed{Drawing: d.Name, File: t.path(d.Name), Contents: diagram.Contents(d.Items), Warnings: d.Warnings, Elements: []item{}}
	rest := d.Items[min(max(from, 0), len(d.Items)):]
	for _, it := range rest[:min(len(rest), mostListed)] {
		out.Elements = append(out.Elements, item{
			ID: it.ID, Type: string(it.Type), Text: it.Text,
			X: it.Box[0], Y: it.Box[1], Width: it.Box[2] - it.Box[0], Height: it.Box[3] - it.Box[1],
			StrokeColor: it.Stroke, Background: it.Fill, From: it.Start, To: it.Finish,
			Frame: it.Frame, Group: it.Group, Locked: it.Locked,
		})
	}
	out.Left = len(rest) - len(out.Elements)
	// also as text, for clients that only show that to the model
	data, err := json.Marshal(out.Elements)
	if err != nil {
		return "", nil, fmt.Errorf("list the elements: %w", err)
	}
	message := fmt.Sprintf("%s has %s.\n%s", out.File, out.Contents, data)
	if out.Left > 0 {
		message += fmt.Sprintf("\n%d more elements are left out.", out.Left)
	}
	return withWarnings(message, d.Warnings), out, nil
}

type exportInput struct {
	drawingInput
	File        string  `json:"file,omitempty" jsonschema:"Name of the image; that of the drawing by default."`
	Dark        bool    `json:"dark,omitempty" jsonschema:"Use dark colors."`
	Transparent bool    `json:"transparent,omitempty" jsonschema:"Leave the background out."`
	Scale       float64 `json:"scale,omitempty" jsonschema:"Enlarge the image by this factor. The default is 1 for an SVG, and 2 for a PNG, for it to be sharp."`
	Replace     bool    `json:"replace,omitempty" jsonschema:"Replace an image that has the name already."`
}

type exported struct {
	File     string   `json:"file"`
	Warnings []string `json:"warnings,omitempty"`
}

func (t *tools) exportSVG(ctx context.Context, in exportInput) (string, *exported, error) {
	return t.export(ctx, in, false)
}

func (t *tools) exportPNG(ctx context.Context, in exportInput) (string, *exported, error) {
	if in.Scale == 0 {
		in.Scale = 2
	}
	return t.export(ctx, in, true)
}

func (t *tools) export(ctx context.Context, in exportInput, pixels bool) (string, *exported, error) {
	if err := within("scale", &in.Scale, 0, 20); err != nil {
		return "", nil, err
	}
	r := port.ImageRequest{File: in.File, Replace: in.Replace, Pixels: pixels}
	r.Options = export.Options{Dark: in.Dark, NoBackground: in.Transparent}
	r.Scale = in.Scale
	file, warnings, err := t.drawings.Export(ctx, in.Drawing, r)
	if err != nil {
		return "", nil, err
	}
	out := &exported{File: t.path(file), Warnings: warnings}
	return withWarnings("The image is in "+out.File, warnings), out, nil
}
