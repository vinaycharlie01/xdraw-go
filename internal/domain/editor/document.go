package editor

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// document is what a file had that the editor has no use for. It is written
// back, so that nothing gets lost.
type document struct {
	state map[string]json.RawMessage            // the appState
	raw   map[string]map[string]json.RawMessage // the elements, by id
	rest  []json.RawMessage                     // elements of unknown types
	files map[string]drawing.File
}

// copied gives a copy the properties of the original.
func (d *document) copied(id, from string) {
	if raw, ok := d.raw[from]; ok {
		d.raw[id] = raw
	}
}

// Files are the images, by id.
func (e *Editor) Files() map[string]drawing.File { return e.document.files }

// Load replaces the drawing by the one in a file. Undoing can't return to the
// drawing before.
func (e *Editor) Load(data []byte) error {
	read, err := drawing.Read(data, e.source.ID)
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	var file struct {
		Elements []json.RawMessage          `json:"elements"`
		State    map[string]json.RawMessage `json:"appState"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("load: %w", err)
	}
	doc := document{state: file.State, raw: map[string]map[string]json.RawMessage{}, files: read.Files}
	there := setOf(read.Elements...)
	for _, raw := range file.Elements {
		var known struct {
			ID      string `json:"id"`
			Type    string `json:"type"`
			Deleted bool   `json:"isDeleted"`
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(raw, &known) != nil || known.Deleted {
			continue
		}
		if there[known.ID] && doc.raw[known.ID] == nil {
			doc.raw[known.ID] = fields
		} else if properties[element.Type(known.Type)] == nil && known.Type != "draw" {
			doc.rest = append(doc.rest, raw)
		}
	}
	was := *e
	*e = *New(e.source, e.measurer)
	e.size, e.document, e.background = was.size, doc, read.Background
	e.snapping, e.binding, e.midpoints, e.touching, e.grid = was.snapping, was.binding, was.midpoints, was.touching, was.grid
	e.now.elements = read.Elements
	for _, el := range read.Elements { // they are sorted by these
		if el.Index == nil {
			e.reindex()
			break
		}
	}
	e.restoreView(file.State)
	e.history.known = e.now
	e.revision++
	return nil
}

func (e *Editor) reindex() {
	all := map[string]bool{}
	next := slices.Clone(e.now.elements)
	for i, el := range next {
		c := *el
		c.Index, next[i], all[c.ID] = nil, &c, true
	}
	e.order(next, all)
}

func (e *Editor) restoreView(state map[string]json.RawMessage) {
	var x, y float64
	var zoom struct {
		Value float64 `json:"value"`
	}
	read := func(name string, into any) bool {
		return state[name] != nil && json.Unmarshal(state[name], into) == nil
	}
	read(snappingState, &e.snapping)
	read(midpointState, &e.midpoints)
	e.readGrid(read)
	var boxes string
	if read(boxState, &boxes) {
		e.touching = boxes == boxTouches
	}
	read(togetherState, &e.now.together)
	var binding string
	if read(bindingState, &binding) && (binding == bindingOn || binding == bindingOff) {
		e.binding = binding == bindingOn
	}
	if read("scrollX", &x) && read("scrollY", &y) {
		e.view.Scroll = geom.Point{x, y}
	}
	if read("zoom", &zoom) && zoom.Value > 0 {
		e.view.Zoom = geom.Clamp(zoom.Value, minZoom, maxZoom)
	}
}

// common are the properties that all elements have in files.
var common = []string{
	"id", "type", "x", "y", "width", "height", "angle", "strokeColor", "backgroundColor", "fillStyle",
	"strokeWidth", "strokeStyle", "roughness", "opacity", "groupIds", "frameId", "index", "roundness", "seed",
	"version", "versionNonce", "isDeleted", "boundElements", "updated", "created", "link", "locked",
}

// properties are those that a type has besides.
var properties = map[element.Type][]string{
	element.Rect: {}, element.Diamond: {}, element.Iframe: {}, element.Embeddable: {},
	element.Ellipse:    {"arc"},
	element.StickyNote: {"baseHeight"},
	element.Frame:      {"name"},
	element.MagicFrame: {"name"},
	element.Image:      {"fileId", "status", "scale", "crop"},
	element.Text: {
		"fontSize", "fontFamily", "baseFontSize", "text", "textAlign", "verticalAlign", "containerId", "originalText",
		"autoResize", "lineHeight", "labelPosition",
	},
	element.Line: {"points", "startBinding", "endBinding", "startArrowhead", "endArrowhead", "polygon"},
	element.Arrow: {
		"points", "startBinding", "endBinding", "startArrowhead", "endArrowhead", "elbowed", "fixedSegments",
		"startIsSpecial", "endIsSpecial",
	},
	element.FreeDraw: {"points", "pressures", "simulatePressure", "strokeOptions"},
}

// optional are left out rather than null.
var optional = map[string]bool{
	"arc": true, "fixedSegments": true, "startIsSpecial": true, "endIsSpecial": true, "simulatePressure": true,
	"strokeOptions": true, "created": true,
}

func (d *document) element(el *element.Element) (map[string]json.RawMessage, error) {
	data, err := json.Marshal(el)
	if err != nil {
		return nil, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, err
	}
	out := map[string]json.RawMessage{}
	for name, value := range d.raw[el.ID] {
		out[name] = value
	}
	for _, names := range [2][]string{common, properties[el.Type]} {
		for _, name := range names {
			if string(all[name]) == "null" && optional[name] {
				delete(out, name)
				continue
			}
			out[name] = all[name]
		}
	}
	if string(out["groupIds"]) == "null" {
		out["groupIds"] = json.RawMessage("[]")
	}
	return out, nil
}

// readGrid takes over the grid of a drawing, as far as one can draw on it.
func (e *Editor) readGrid(read func(name string, into any) bool) {
	read(gridState, &e.grid.On)
	var size, step float64
	if read(gridSizeState, &size) {
		e.grid.Size = geom.Clamp(math.Round(size), 1, mostGrid)
	}
	if read(gridStepState, &step) {
		e.grid.Step = int(geom.Clamp(math.Round(step), 1, mostGrid))
	}
}

// These are the settings in the appState of a drawing that is kept.
const (
	snappingState = "objectsSnapModeEnabled"
	midpointState = "isMidpointSnappingEnabled"
	bindingState  = "bindingPreference"
	boxState      = "boxSelectionMode"

	// these are in files too
	gridState     = "gridModeEnabled"
	gridSizeState = "gridSize"
	gridStepState = "gridStep"
	togetherState = "lockedMultiSelections"

	boxHolds, boxTouches = "contain", "overlap"
	mostGrid             = 100

	bindingOn, bindingOff = "enabled", "disabled"
)

// Save returns the drawing as a file, without the settings of the editor.
func (e *Editor) Save() ([]byte, error) { return e.save(nil) }

// Keep returns the drawing with the settings, to go on with it later.
func (e *Editor) Keep() ([]byte, error) {
	binding := bindingOff
	if e.binding {
		binding = bindingOn
	}
	boxes := boxHolds
	if e.touching {
		boxes = boxTouches
	}
	return e.save(map[string]any{boxState: boxes, snappingState: e.snapping, midpointState: e.midpoints, bindingState: binding})
}

func (e *Editor) save(settings map[string]any) ([]byte, error) {
	elements := make([]any, 0, len(e.now.elements)+len(e.document.rest))
	used := map[string]drawing.File{}
	for _, el := range e.now.elements {
		fields, err := e.document.element(el)
		if err != nil {
			return nil, fmt.Errorf("save %q: %w", el.ID, err)
		}
		elements = append(elements, fields)
		if el.FileID != nil {
			if file, ok := e.document.files[*el.FileID]; ok {
				used[*el.FileID] = file
			}
		}
	}
	for _, raw := range e.document.rest {
		elements = append(elements, raw)
	}
	state := map[string]any{}
	for name, value := range e.document.state {
		state[name] = value
	}
	for _, name := range [4]string{snappingState, midpointState, bindingState, boxState} {
		delete(state, name)
	}
	maps.Copy(state, settings)
	state[gridState], state[gridSizeState], state[gridStepState] = e.grid.On, e.grid.Size, e.grid.Step
	if delete(state, togetherState); len(e.now.together) > 0 {
		state[togetherState] = e.now.together
	}
	state["scrollX"], state["scrollY"] = e.view.Scroll[0], e.view.Scroll[1]
	state["zoom"] = map[string]float64{"value": e.view.Zoom}
	state["viewBackgroundColor"] = e.background
	data, err := json.Marshal(map[string]any{
		"type": "xdraw", "version": 2, "source": "xdraw", "elements": elements, "appState": state, "files": used,
	})
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}
	return data, nil
}

// SetBackground colors the canvas.
func (e *Editor) SetBackground(color string) {
	e.background = color
	e.revision++
}

// Clear removes everything, which can be undone.
func (e *Editor) Clear() {
	if e.busy() {
		return
	}
	e.remove(setOf(e.now.elements...))
	e.capture()
}

// Insert adds an image, in the middle of what is shown.
func (e *Editor) Insert(file drawing.File, width, height float64) {
	if e.busy() || width <= 0 || height <= 0 {
		return
	}
	if e.document.files == nil {
		e.document.files = map[string]drawing.File{}
	}
	e.document.files[file.ID] = file
	// no larger than half of the canvas
	if most := e.size[1] / 2 / e.view.Zoom; height > most && most > 0 {
		width, height = width*most/height, most
	}
	center := e.view.Scene(e.middle())
	el := e.newElement(element.Image, geom.Point{center[0] - width/2, center[1] - height/2})
	el.Width, el.Height, el.FileID, el.Status, el.Scale = width, height, &file.ID, "saved", [2]float64{1, 1}
	el.StrokeColor, el.Roundness = transparent, nil
	e.place(el)
	next := e.tools
	next.Active = tool.Active{Type: tool.Selection}
	e.use(next)
	e.selectOnly(setOf(el))
	e.capture()
}
