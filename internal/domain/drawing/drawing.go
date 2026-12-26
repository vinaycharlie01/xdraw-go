// Package drawing reads .xdraw files and repairs what older versions and
// other programs wrote. It ports the parts of packages/xdraw/data/restore.ts
// that decide what a drawing looks like.
package drawing

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
)

// ErrNotDrawing is returned for data that isn't an Xdraw drawing.
var ErrNotDrawing = errors.New("not an Xdraw drawing")

// Drawing is the content of a file.
type Drawing struct {
	// Elements are in drawing order, bottom to top. Deleted ones and ones too
	// small to see are left out.
	Elements []*element.Element
	// Background is the color of the canvas.
	Background string
	// Files are the images, by id.
	Files map[string]File
}

// File is an image on the canvas.
type File struct {
	ID       string `json:"id"`
	MimeType string `json:"mimeType"`
	DataURL  string `json:"dataURL"`
}

// DefaultBackground is the color of a new canvas.
const DefaultBackground = "#ffffff"

// isDrawing knows the types of drawings. "excalidraw" is from before the
// rename to xdraw, and from the editor it was forked from: it is read, never
// written.
func isDrawing(kind string) bool { return kind == "xdraw" || kind == "excalidraw" }

// Read decodes a drawing. newID names the elements that have no id of their
// own, or one that is taken.
func Read(data []byte, newID func() string) (*Drawing, error) {
	var content struct {
		Type     string            `json:"type"`
		Elements []json.RawMessage `json:"elements"`
		AppState fields            `json:"appState"`
		Files    map[string]File   `json:"files"`
	}
	if err := json.Unmarshal(data, &content); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotDrawing, err)
	}
	if !isDrawing(content.Type) {
		return nil, fmt.Errorf("%w: its type is %q", ErrNotDrawing, content.Type)
	}
	d := &Drawing{Background: DefaultBackground, Files: content.Files}
	if background, ok := content.AppState.text("viewBackgroundColor"); ok && background != "" {
		d.Background = background
	}
	taken := map[string]bool{}
	for _, raw := range content.Elements {
		var f fields
		if json.Unmarshal(raw, &f) != nil {
			continue
		}
		e := restore(f)
		if e == nil {
			continue
		}
		if e.ID == "" || taken[e.ID] {
			e.ID = newID()
		}
		taken[e.ID] = true
		if !e.IsDeleted && !invisible(f) {
			d.Elements = append(d.Elements, e)
		}
	}
	return d, nil
}
