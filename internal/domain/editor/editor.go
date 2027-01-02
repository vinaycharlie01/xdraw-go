// Package editor is what happens to a drawing when someone points, drags and
// types: drawing, selecting, moving, erasing, undoing, panning and zooming. It
// ports the parts of components/App.tsx and packages/history that do so.
//
// It knows nothing of windows. Positions are in pixels from the top left of the
// canvas. The table in adapter/primary/ui/testdata/cases.json holds what the
// React app does.
package editor

import (
	"encoding/json"
	"math"
	"slices"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/fracindex"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// Source is what is different every time.
type Source struct {
	ID     func() string
	Random func() float64 // a whole number below 2^31
	Now    func() time.Time
}

// Modifiers are the keys held down with a pointer or another key.
type Modifiers struct {
	Shift, Alt, Ctrl bool // Ctrl is Cmd on a Mac
}

// Editor is a drawing being edited.
type Editor struct {
	source     Source
	measurer   text.Measurer
	size       geom.Point
	tools      tool.State
	view       View
	background string

	now     content
	history history

	gesture  gesture    // nil unless the button is down
	at       geom.Point // where the pointer is, and
	held     Modifiers  // what is held with it
	stirred  bool       // the pointer moved since it was pressed
	line     *line      // being drawn click by click
	space    bool
	box      *element.Bounds
	lasso    []geom.Point // the path being drawn to select, or nil
	near     *Attachment  // what the arrow being drawn or bent would be attached to
	bent     bool         // an arrow, by the pressed pointer
	dragging bool         // what is selected, by the pressed pointer
	target   string       // the frame that it would go into
	framing  string       // the frame that is being drawn
	// the pointer was pressed on something selected that isn't locked
	pressedSelected bool
	erasing         erasing
	picking         picking
	writing         *writing
	style           Style
	arrowType       ArrowType            // of new arrows
	heads           [2]element.Arrowhead // of new arrows, "" for none
	snapping        bool
	grid            Grid
	touching        bool // a box selects what it touches
	binding         bool // arrows are attached to what they end at
	midpoints       bool // and snap to the middles of its sides
	guiding         guiding
	document        document
	look            look // that was copied, for other elements
	revision        int
	stepping        bool   // several changes are one step
	highest         string // the largest index given so far
}

// content is the part of an editor that can be undone. The elements and the
// maps are replaced rather than changed, so a copy stays as it is.
type content struct {
	elements []*element.Element // bottom to top
	selected map[string]bool
	edited   string          // the line whose points are edited, or ""
	entered  string          // the group whose elements are selected one by one, or ""
	locked   string          // the locked element or group that was clicked, or ""
	together map[string]bool // the groups that only are some while they are locked
}

// gesture is what a pressed pointer does. The first call is for the press.
type gesture struct {
	heeds  bool // the modifiers count at once, and not when the pointer moves on
	slides bool // it is the label of an arrow that is dragged
	move   func(at geom.Point, m Modifiers)
	up     func(at geom.Point, m Modifiers)
}

// New returns an editor with an empty drawing.
func New(source Source, measurer text.Measurer) *Editor {
	return &Editor{
		source: source, measurer: measurer, tools: tool.NewState(), view: View{Zoom: 1},
		background: drawing.DefaultBackground, style: defaultStyle(), arrowType: Round,
		heads:   [2]element.Arrowhead{endEnd: element.HeadArrow},
		binding: true, midpoints: true, grid: defaultGrid(),
		document: document{raw: map[string]map[string]json.RawMessage{}},
	}
}

// Elements are the elements to draw, bottom to top. They must not be changed.
func (e *Editor) Elements() []*element.Element { return e.now.elements }

// Selected tells whether an element is selected.
func (e *Editor) Selected(id string) bool { return e.now.selected[id] }

// Selection are the selected elements, bottom to top.
func (e *Editor) Selection() []*element.Element {
	var out []*element.Element
	if len(e.now.selected) == 0 {
		return nil
	}
	for _, el := range e.now.elements {
		if e.now.selected[el.ID] {
			out = append(out, el)
		}
	}
	return out
}

// Box is the selection box being drawn, or nil.
func (e *Editor) Box() *element.Bounds { return e.box }

// Tools are the tool in use and those to return to.
func (e *Editor) Tools() tool.State { return e.tools }

// View is the part of the canvas that is shown.
func (e *Editor) View() View { return e.view }

// Background is the color of the canvas.
func (e *Editor) Background() string { return e.background }

// DrawingLine tells whether a line is being drawn click by click.
func (e *Editor) DrawingLine() bool { return e.line != nil }

// Panning tells whether dragging moves the canvas.
func (e *Editor) Panning() bool { return e.space || e.tools.Active.Type == tool.Hand }

// Pressed tells whether a pointer is down on the canvas.
func (e *Editor) Pressed() bool { return e.gesture.move != nil }

// Dragging tells whether what is selected is being moved, resized or turned. A
// press alone does none of it.
func (e *Editor) Dragging() bool { return e.Pressed() && e.dragging }

// Bending tells whether a point of an arrow is being dragged.
func (e *Editor) Bending() bool { return e.Pressed() && e.bent || e.line != nil && e.line.bent }

// Drawing tells whether something new is being drawn.
func (e *Editor) Drawing() bool {
	return e.line != nil || e.Pressed() && !e.Panning() && e.tools.Active.Type != tool.Selection && e.tools.Active.Type != tool.Lasso
}

// Revision grows with every change that is worth saving.
func (e *Editor) Revision() int { return e.revision }

// Resize tells the editor how large the canvas is.
func (e *Editor) Resize(width, height float64) { e.size = geom.Point{width, height} }

func (e *Editor) find(id string) *element.Element {
	for _, el := range e.now.elements {
		if el.ID == id {
			return el
		}
	}
	return nil
}

func (e *Editor) byID() element.Map { return element.NewMap(e.now.elements) }

// change replaces the elements that edit returns true for. It gets a copy.
func (e *Editor) change(edit func(el *element.Element) bool) {
	next := slices.Clone(e.now.elements)
	changed := false
	for i, el := range next {
		c := *el
		if edit(&c) {
			next[i], changed = e.touch(&c), true
		}
	}
	if changed {
		e.now.elements = next
		e.revision++
	}
}

func (e *Editor) changeOne(id string, edit func(el *element.Element)) {
	e.change(func(el *element.Element) bool {
		if el.ID != id {
			return false
		}
		edit(el)
		return true
	})
}

// touch marks a new version of an element.
func (e *Editor) touch(el *element.Element) *element.Element {
	el.Version++
	el.VersionNonce = e.source.Random()
	el.Updated = float64(e.source.Now().UnixMilli())
	return el
}

// add puts an element on top.
func (e *Editor) add(el *element.Element) {
	// also above what is gone, as undoing can bring that back
	last := e.highest
	if n := len(e.now.elements); n > 0 {
		if top := e.now.elements[n-1].Index; top != nil && *top > last {
			last = *top
		}
	}
	if index, err := fracindex.Between(last, ""); err == nil {
		el.Index, e.highest = &index, index
	}
	e.now.elements = append(slices.Clip(e.now.elements), e.touch(el))
	e.revision++
}

// remove deletes elements with their labels, and unties what is bound to them.
func (e *Editor) remove(ids map[string]bool) {
	gone := func(id *string) bool { return id != nil && ids[*id] }
	kept := make([]*element.Element, 0, len(e.now.elements))
	all := map[string]bool{}
	for _, el := range e.now.elements {
		if ids[el.ID] || el.Type == element.Text && gone(el.ContainerID) {
			all[el.ID] = true
			continue
		}
		kept = append(kept, el)
	}
	if len(all) == 0 {
		return
	}
	e.now.elements = kept
	e.revision++
	e.change(func(el *element.Element) bool {
		changed := false
		for _, end := range []**element.Binding{&el.StartBinding, &el.EndBinding} {
			if *end != nil && all[(*end).ElementID] {
				*end, changed = nil, true
			}
		}
		bound := slices.DeleteFunc(slices.Clone(el.BoundElements), func(b element.BoundElement) bool { return all[b.ID] })
		if len(bound) != len(el.BoundElements) {
			el.BoundElements, changed = bound, true
		}
		if gone(el.FrameID) {
			el.FrameID, changed = nil, true
		}
		return changed
	})
	e.selectOnly(without(e.now.selected, all))
}

func without(set, gone map[string]bool) map[string]bool {
	out := map[string]bool{}
	for id := range set {
		if !gone[id] {
			out[id] = true
		}
	}
	return out
}

func setOf(elements ...*element.Element) map[string]bool {
	out := map[string]bool{}
	for _, el := range elements {
		out[el.ID] = true
	}
	return out
}

func (e *Editor) selectOnly(ids map[string]bool) {
	if len(ids) == 0 && e.now.entered != "" {
		e.now.entered = ""
		e.revision++
	}
	if len(ids) == len(e.now.selected) {
		same := true
		for id := range ids {
			same = same && e.now.selected[id]
		}
		if same {
			return
		}
	}
	e.now.selected = ids
	if e.now.edited != "" && (len(ids) != 1 || !ids[e.now.edited]) {
		e.stopEditing()
	}
	e.revision++
}

// use switches tools. Every tool but the selection starts with nothing selected.
func (e *Editor) use(next tool.State) {
	before := e.tools
	e.tools = next
	e.unguide()
	e.target, e.framing = "", ""
	if before.Active.Type != next.Active.Type {
		if next.Active.Type != tool.Selection {
			e.forgetLocked()
			e.leavePoints()
			e.selectOnly(nil)
		}
		if next.Active.Type == tool.Freedraw {
			e.capture()
		}
	}
	if !sameTool(before, next) {
		e.revision++
	}
}

func sameTool(a, b tool.State) bool {
	return a.Active.Type == b.Active.Type && a.Active.Locked == b.Active.Locked && a.Preferred == b.Preferred
}

// ClickTool activates the tool whose button was clicked.
func (e *Editor) ClickTool(t tool.Type) {
	e.finishLine(false)
	e.use(e.tools.Click(t, true))
}

// ToggleLock keeps the tool after drawing, or doesn't any more.
func (e *Editor) ToggleLock() {
	e.finishLine(false)
	e.use(e.tools.ToggleLock())
}

// done returns to selecting after an element was drawn, with it selected.
func (e *Editor) done(drawn *element.Element) {
	if e.tools.Active.Locked {
		return
	}
	next := e.tools
	next.Active = tool.Active{Type: next.Preferred}
	e.use(next)
	if drawn != nil {
		e.selectOnly(setOf(drawn))
	}
}

const (
	step      = 1 // of an arrow key
	shiftStep = 5
)

// Press handles a key, named as KeyboardEvent.key names it. It tells whether
// the key did something, so that the browser has to leave it alone.
func (e *Editor) Press(key string, m Modifiers) bool {
	if len(key) == 1 && 'A' <= key[0] && key[0] <= 'Z' {
		key = string(key[0] - 'A' + 'a') // Caps Lock doesn't matter
	}
	if m.Ctrl {
		return e.pressCtrl(key, m)
	}
	switch key {
	case " ":
		e.space = true
		return true
	case "Escape", "Enter":
		if e.line != nil {
			e.finishLine(false)
			return true
		}
		if key == "Enter" {
			return e.enter()
		}
		if e.Edited() != nil && !e.busy() && e.writing == nil {
			e.leavePoints()
			e.capture()
			return true
		}
	case "Delete", "Backspace":
		e.deleteSelected()
		return true
	case "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown":
		return e.nudge(key, m)
	}
	if e.writing == nil && m.Alt && key == "s" {
		e.ToggleSnapping()
		return true
	}
	if e.line != nil || e.Pressed() {
		return false
	}
	if e.writing != nil {
		return false
	}
	if m.Alt && (key == "h" || key == "v") && len(e.units()) > 2 {
		e.Distribute(map[string]Axis{"h": Across, "v": Down}[key])
		return true
	}
	if axis, ok := map[string]Axis{"h": Across, "v": Down}[key]; ok && m.Shift && e.CanFlip() {
		e.Flip(axis)
		return true
	}
	was := e.tools.Active.Type
	next, ok := e.tools.Press(tool.Key{Name: key, Shift: m.Shift, Other: m.Alt})
	if ok && was == tool.Arrow && next.Active.Type == tool.Arrow && next.Active.Locked == e.tools.Active.Locked {
		e.SetArrowType(e.arrowType.next())
	}
	e.use(next)
	if key == "Escape" {
		e.forgetLocked()
		if e.now.entered != "" {
			e.leave()
		} else {
			e.selectOnly(nil)
		}
		e.capture()
	}
	return ok || key == "Escape"
}

func (e *Editor) pressCtrl(key string, m Modifiers) bool {
	if m.Alt && (key == "c" || key == "v") {
		if key == "c" {
			e.CopyStyles()
		} else {
			e.PasteStyles()
		}
		return true
	}
	if edge, ok := edges[key]; ok && m.Shift && len(e.units()) > 1 {
		e.Align(edge.axis, edge.to)
		return true
	}
	switch key {
	case "Enter":
		if !e.CanEditPoints() {
			return false
		}
		e.EditPoints()
	case "z":
		if m.Shift {
			e.redo()
		} else {
			e.undo()
		}
	case "y":
		e.redo()
	case "a":
		e.selectAll()
	case "'", "\"":
		e.ToggleGrid()
	case "l":
		if !m.Shift || !e.CanLock() {
			return false
		}
		e.ToggleElementLock()
	case "=", "+":
		e.zoomTo(e.view.Zoom+zoomStep, e.middle())
	case "-", "_":
		e.zoomTo(e.view.Zoom-zoomStep, e.middle())
	case "0", ")":
		e.zoomTo(1, e.middle())
	case "d":
		e.Duplicate()
	case "g":
		if m.Shift {
			e.Ungroup()
		} else {
			e.Group()
		}
	case "[", "{":
		e.Reorder(map[bool]Direction{false: Backward, true: ToBack}[m.Shift])
	case "]", "}":
		e.Reorder(map[bool]Direction{false: Forward, true: ToFront}[m.Shift])
	default:
		return false
	}
	return true
}

// enter starts typing in the selected shape or text, or editing the points of
// the selected line.
func (e *Editor) enter() bool {
	selected := e.Selection()
	if len(selected) == 1 && selected[0].Type == element.Line && e.CanEditPoints() && !e.busy() && e.writing == nil {
		e.EditPoints()
		return true
	}
	if len(selected) != 1 || e.busy() || selected[0].Type != element.Text && !holdsText(selected[0]) {
		return false
	}
	e.writeIn(selected[0])
	e.rewrite()
	return true
}

// Release handles the end of a key.
func (e *Editor) Release(key string) {
	if key == " " {
		e.space = false
	}
}

func (e *Editor) nudge(key string, m Modifiers) bool {
	if len(e.now.selected) == 0 || e.line != nil || e.Pressed() {
		return false
	}
	by := float64(step)
	switch {
	case e.grid.On && !m.Shift:
		by = e.grid.Size
	case m.Shift && !e.grid.On:
		by = shiftStep
	}
	// arrows stay with what they are bound to, unless that moves too
	all, ids, kept := e.byID(), e.moved(e.now.elements), map[string]bool{}
	for id := range ids {
		for _, n := range [2]end{startEnd, endEnd} {
			if shape, _ := n.bound(all, all[id]); shape != nil && !ids[shape.ID] {
				kept[id] = true
			}
		}
	}
	e.shift(e.now.elements, without(ids, kept), map[string]geom.Vector{
		"ArrowLeft": {-by, 0}, "ArrowRight": {by, 0}, "ArrowUp": {0, -by}, "ArrowDown": {0, by},
	}[key])
	e.refocus(e.now.selected)
	return true
}

func (e *Editor) deleteSelected() {
	if e.line != nil || e.Pressed() || len(e.now.selected) == 0 {
		return
	}
	if e.Edited() != nil {
		e.removePoints()
		return
	}
	// a frame alone is deleted without what is in it, which gets selected
	frames, others := map[string]bool{}, false
	for _, el := range e.Selection() {
		if el.IsFrameLike() {
			frames[el.ID] = true
		} else {
			others = true
		}
	}
	ids, freed := without(e.now.selected, nil), map[string]bool{}
	for _, el := range e.now.elements {
		if el.FrameID == nil || !frames[*el.FrameID] {
			continue
		}
		if others {
			ids[el.ID] = true
		} else if el.ContainerID == nil {
			freed[el.ID] = true
		}
	}
	group := e.now.entered
	e.remove(ids)
	e.selectOnly(freed)
	if group != "" && len(freed) == 0 {
		e.afterDeleting(group)
	}
	e.capture()
}

func (e *Editor) selectAll() {
	if e.line != nil || e.Pressed() || e.Edited() != nil {
		return
	}
	ids := map[string]bool{}
	for _, el := range e.now.elements {
		if !el.Locked && el.ContainerID == nil {
			ids[el.ID] = true
		}
	}
	e.now.entered = ""
	e.selectOnly(ids)
	e.capture()
}

func (e *Editor) middle() geom.Point { return geom.Point{e.size[0] / 2, e.size[1] / 2} }

func sign(x float64) float64 {
	if x < 0 {
		return -1
	}
	return 1
}

func roundTo(x float64, digits int) float64 {
	p := math.Pow10(digits)
	return math.Round(x*p) / p
}
