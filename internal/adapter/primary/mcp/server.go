// Package mcp lets an AI draw: it offers port.Drawings as tools of the Model
// Context Protocol.
package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/diagram"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const instructions = "Draws in .xdraw files, the hand-drawn style drawings of the Xdraw app. " +
	"For flowcharts, architectures and processes use create_graph or create_from_mermaid: they place everything themselves. " +
	"For anything else use create_drawing and add_elements. " +
	"All tools take the name of a drawing, and save each change in its file right away; the user opens that in Xdraw. " +
	"Elements are given by their id or by the text on them. The user may have changed the drawing meanwhile, so call describe_drawing before editing one from earlier. " +
	"Tell the user what the picture shows and which file it is in, not ids, coordinates or JSON."

// Options is what the server tells about itself.
type Options struct {
	Version string
	// Folder is where the drawings are, to tell the user.
	Folder string
}

type tools struct {
	drawings port.Drawings
	folder   string
}

// NewServer returns a server that offers the tools.
func NewServer(d port.Drawings, o Options) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "xdraw", Title: "Xdraw", Version: o.Version}, &mcp.ServerOptions{Instructions: instructions})
	t := &tools{drawings: d, folder: o.Folder}
	t.registerDrawings(s)
	t.registerElements(s)
	t.registerDiagrams(s)
	return s
}

// What tools do, for clients that ask the user first.
var (
	reads    = mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}
	adds     = mcp.ToolAnnotations{DestructiveHint: new(false), OpenWorldHint: new(false)}
	replaces = mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)}
)

// offer registers a tool whose result is a message and data.
func offer[In, Out any](s *mcp.Server, name, title, description string, a mcp.ToolAnnotations, do func(context.Context, In) (string, Out, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Title: title, Description: description, Annotations: &a},
		func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
			start := time.Now()
			message, out, err := do(ctx, in)
			if err != nil {
				slog.Warn("tool failed", "tool", name, "error", err)
				return nil, out, plainError(sentence(err.Error()))
			}
			slog.Debug("tool done", "tool", name, "took", time.Since(start))
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: message}}}, out, nil
		})
}

// plainError is an error for a person to read.
type plainError string

func (e plainError) Error() string { return string(e) }

// sentence starts with a capital letter and ends with a period.
func sentence(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	s = string(unicode.ToUpper(first)) + s[size:]
	if !strings.ContainsAny(s[len(s)-1:], ".!?") {
		s += "."
	}
	return s
}

// changed is the result of all tools that change a drawing.
type changed struct {
	Drawing  string   `json:"drawing" jsonschema:"Name of the drawing, for the other tools."`
	File     string   `json:"file" jsonschema:"Where the file is, for the user."`
	New      []string `json:"new,omitempty" jsonschema:"Ids of what was added."`
	Warnings []string `json:"warnings,omitempty"`
	CanUndo  bool     `json:"canUndo"`
	CanRedo  bool     `json:"canRedo"`
}

func (t *tools) changed(did string, d port.Drawing, err error) (string, *changed, error) {
	if err != nil {
		return "", nil, err
	}
	out := &changed{Drawing: d.Name, File: t.path(d.Name), New: d.New, Warnings: d.Warnings, CanUndo: d.CanUndo, CanRedo: d.CanRedo}
	message := fmt.Sprintf("%s The drawing has %s. It is saved in %s", did, diagram.Contents(d.Items), out.File)
	if len(d.New) > 0 {
		message += "\nNew ids: " + strings.Join(d.New, ", ")
	}
	return withWarnings(message, d.Warnings), out, nil
}

func withWarnings(message string, warnings []string) string {
	if len(warnings) == 0 {
		return message
	}
	return message + "\nWorth telling the user:\n- " + strings.Join(warnings, "\n- ")
}

func (t *tools) path(name string) string { return filepath.Join(t.folder, filepath.FromSlash(name)) }
