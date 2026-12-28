package editor

import (
	"encoding/json"
	"maps"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
)

// clipboardType marks a text as copied elements.
const clipboardType = "xdraw/clipboard"

// Copy returns the selected elements as a text for the clipboard, or "" if
// nothing is selected.
func (e *Editor) Copy() string {
	ids := e.moved(e.now.elements)
	c := struct {
		Type     string                  `json:"type"`
		Elements []any                   `json:"elements"`
		Files    map[string]drawing.File `json:"files"`
	}{Type: clipboardType, Files: map[string]drawing.File{}}
	for _, el := range e.now.elements {
		if !ids[el.ID] {
			continue
		}
		fields, err := e.document.element(el)
		if err != nil {
			return ""
		}
		c.Elements = append(c.Elements, fields)
		if el.FileID != nil {
			if file, ok := e.document.files[*el.FileID]; ok {
				c.Files[*el.FileID] = file
			}
		}
	}
	if len(c.Elements) == 0 {
		return ""
	}
	data, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return string(data)
}

// Cut copies the selected elements and removes them.
func (e *Editor) Cut() string {
	copied := e.Copy()
	if copied != "" {
		e.Press("Delete", Modifiers{})
	}
	return copied
}

// Paste inserts copied elements, or any other text, around a place.
func (e *Editor) Paste(what string, at geom.Point) {
	if e.busy() || e.writing != nil || strings.TrimSpace(what) == "" {
		return
	}
	p := e.view.Scene(at)
	var copied map[string]json.RawMessage
	if json.Unmarshal([]byte(what), &copied) == nil && strings.HasSuffix(string(copied["type"]), `/clipboard"`) {
		copied["type"] = json.RawMessage(`"xdraw"`) // apart from that it is a drawing
		data, err := json.Marshal(copied)
		if err != nil {
			return
		}
		read, err := drawing.Read(data, e.source.ID)
		if err != nil || len(read.Elements) == 0 {
			return
		}
		if e.document.files == nil {
			e.document.files = map[string]drawing.File{}
		}
		maps.Copy(e.document.files, read.Files)
		box := element.NewMap(read.Elements).CommonBounds(read.Elements)
		corner := e.onGrid(geom.Point{p[0] - (box[2]-box[0])/2, p[1] - (box[3]-box[1])/2}, Modifiers{})
		e.now.entered = ""
		e.insertCopies(read.Elements, geom.Vector{corner[0] - box[0], corner[1] - box[1]})
		e.capture()
		return
	}
	el := e.newText(p)
	el.Text = text.Normalize(what)
	el.OriginalText = el.Text
	el.Width, el.Height = e.measure(el.Text, el)
	el.X, el.Y = p[0]-el.Width/2, p[1]-el.Height/2
	e.place(el)
	e.selectOnly(setOf(el))
	e.capture()
}
