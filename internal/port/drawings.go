package port

import (
	"context"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/diagram"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// Drawings is the incoming port for programs that draw, such as an AI. A
// drawing is an .xdraw file, given by its name. Each change is saved, and is
// one step to undo. Elements are given by their id or the text on them. Errors
// say in plain words what to correct.
type Drawings interface {
	// Create makes an empty drawing. The background is "" for a white one.
	Create(ctx context.Context, name, background string) (Drawing, error)
	// Open reads a drawing. One of another program, .excalidraw, is copied to an
	// .xdraw file first.
	Open(ctx context.Context, name string) (Drawing, error)
	Add(ctx context.Context, name string, elements []NewElement) (Drawing, error)
	Update(ctx context.Context, name string, changes []ElementChange) (Drawing, error)
	Delete(ctx context.Context, name string, elements []string) (Drawing, error)
	Organize(ctx context.Context, name string, elements []string, o Organizing) (Drawing, error)
	Undo(ctx context.Context, name string) (Drawing, error)
	Redo(ctx context.Context, name string) (Drawing, error)
	// Graph and Mermaid draw a diagram, below what is in the drawing. They make
	// the drawing if it doesn't exist.
	Graph(ctx context.Context, name string, g *diagram.Graph) (Drawing, error)
	Mermaid(ctx context.Context, name, source string) (Drawing, error)
	// Export writes an image next to the drawing, and returns its name.
	Export(ctx context.Context, name string, r ImageRequest) (file string, warnings []string, err error)
}

// Drawing is a drawing after what was done to it.
type Drawing struct {
	Name             string // of the file
	Items            []diagram.Item
	New              []string // ids of what was added
	Warnings         []string
	CanUndo, CanRedo bool
}

// NewElement is an element to add. From and To may also be the texts of what an
// arrow is attached to, or ids of elements before it.
type NewElement struct {
	editor.Draft
	// Color is a word or a CSS color, for a shape as a whole or for a line or
	// text. What Draft has of its own wins.
	Color string
	// Placed tells whether At is set. Otherwise the element goes next to the one
	// before it, below what is in the drawing.
	Placed bool
}

// ElementChange is what is to be different about an element.
type ElementChange struct {
	Element string
	editor.Change
	Color string // as in NewElement
}

// Organizing is something to do with several elements.
type Organizing struct {
	Action Action
	By     geom.Vector // how far away copies go
}

// Action is what to do with elements.
type Action string

// The actions.
const (
	ActionGroup     Action = "group"
	ActionUngroup   Action = "ungroup"
	ActionDuplicate Action = "duplicate"
	ActionToFront   Action = "bring_to_front"
	ActionForward   Action = "bring_forward"
	ActionBackward  Action = "send_backward"
	ActionToBack    Action = "send_to_back"
)

// ImageRequest says how to export a drawing.
type ImageRequest struct {
	ExportRequest
	File    string // "" for the name of the drawing
	Pixels  bool   // a PNG instead of an SVG
	Replace bool   // an image that exists
}
