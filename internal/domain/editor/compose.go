package editor

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// This file is for programs: it changes a drawing without a pointer and keys,
// by the same rules. Places are on the canvas here, not in pixels.

// ErrBusy is returned while someone draws or types.
var ErrBusy = errors.New("something is being drawn or typed")

// Look is what an element looks like. What is nil stays as it is, or is as in
// new elements.
type Look struct {
	Stroke, Background, Fill, Dash *string
	Thickness, Opacity             *float64 // the thickness is of the stroke
	Round                          *bool
	// of a text, or the label of a shape
	TextColor *string
	FontSize  *float64
	// of an arrow; an arrowhead of "" is none
	Arrow      *ArrowType
	Start, End *element.Arrowhead
}

// Draft is an element to add.
type Draft struct {
	ID            string // "" to have one made up
	Type          element.Type
	At            geom.Point // the top left
	Width, Height float64    // a text without a width isn't wrapped
	Text          string     // what it says, its label, or the name of a frame
	// Points are the way of a line or arrow, instead of At. An arrow between
	// two shapes needs none, and one from or to a shape only its other end.
	Points []geom.Point
	// From and To are the ids of what an arrow is attached to. FromAt and ToAt
	// are the places there, in sizes of the shape; nil is the middle.
	From, To     string
	FromAt, ToAt *geom.Point
	Look
}

// Change is what becomes different about an element. What is nil stays.
type Change struct {
	Text                *string
	X, Y, Width, Height *float64
	Look
}

// Step makes the changes of edit one step, which is undone at once. After an
// error the drawing is as it was before. The selection stays.
func (e *Editor) Step(edit func() error) error {
	if e.busy() || e.writing != nil || e.stepping {
		return ErrBusy
	}
	before := e.now
	e.stepping = true
	err := edit()
	e.stepping = false
	if err != nil {
		e.now = before
		e.revision++
		return err
	}
	there, selected := setOf(e.now.elements...), map[string]bool{}
	for id := range before.selected {
		if there[id] {
			selected[id] = true
		}
	}
	e.selectOnly(selected)
	e.capture()
	return nil
}

// Select selects elements with the rest of their groups.
func (e *Editor) Select(ids ...string) {
	set := map[string]bool{}
	for _, id := range ids {
		set[id] = true
	}
	e.selectOnly(e.grouped(set))
}

// Put adds an element, in a Step, and returns its id.
func (e *Editor) Put(d Draft) (string, error) {
	if d.ID != "" && e.find(d.ID) != nil {
		return "", fmt.Errorf("there is already an element with the id %q", d.ID)
	}
	switch d.Type {
	case element.Rect, element.Diamond, element.Ellipse, element.StickyNote, element.Frame:
		return e.putShape(d)
	case element.Text:
		return e.putText(d)
	case element.Line, element.Arrow:
		return e.putLine(d)
	default:
		return "", fmt.Errorf("elements of the type %q can't be added", d.Type)
	}
}

func (e *Editor) putShape(d Draft) (string, error) {
	if d.Width < 1 || d.Height < 1 {
		return "", fmt.Errorf("a %s needs a width and height", d.Type)
	}
	el := e.newShape(d.Type, d.At)
	named(el, d.ID)
	el.Width, el.Height = d.Width, d.Height
	if d.Type == element.StickyNote {
		el.BaseHeight = d.Height
	}
	d.dress(el)
	if d.Type == element.Frame && d.Text != "" {
		el.Name = &d.Text
	}
	e.place(el)
	switch {
	case d.Type == element.Frame:
		e.fillFrame(el.ID)
	case strings.TrimSpace(d.Text) != "":
		e.letter(el.ID, d.Text, d.Look)
	}
	e.relabel(el.ID)
	return el.ID, nil
}

func (e *Editor) putText(d Draft) (string, error) {
	if strings.TrimSpace(d.Text) == "" {
		return "", errors.New("a text needs letters")
	}
	el := e.newText(d.At)
	named(el, d.ID)
	el.X, el.Y = d.At[0], d.At[1]
	if d.Width > 0 {
		el.Width, el.AutoResize = d.Width, false
	}
	e.place(el)
	d.dress(el)
	e.letter(el.ID, d.Text, d.Look)
	return el.ID, nil
}

func (e *Editor) putLine(d Draft) (string, error) {
	points, err := e.way(d)
	if err != nil {
		return "", err
	}
	el := e.newElement(d.Type, points[0])
	named(el, d.ID)
	for i, p := range points {
		points[i] = geom.Point{p[0] - el.X, p[1] - el.Y}
	}
	setPoints(el, points)
	if d.Type == element.Arrow {
		el.Elbowed = false // until it is attached
		setHead(el, endEnd, element.HeadArrow)
	}
	d.dress(el)
	e.place(el)
	e.closeLoop(el)
	if d.Type == element.Line {
		return el.ID, nil
	}
	m := e.byID()
	for n, end := range [2]struct {
		to string
		at *geom.Point
	}{{d.From, d.FromAt}, {d.To, d.ToAt}} {
		if end.to == "" {
			continue
		}
		at := geom.Point{0.5, 0.5}
		if end.at != nil {
			at = *end.at
		}
		shape := m[end.to]
		focus := m.Focus(shape, &element.Binding{FixedPoint: at})
		e.bind(el.ID, endOf(n), m.BindingAt(shape, focus, orbit))
	}
	e.fasten(el.ID, false)
	if d.Arrow != nil && *d.Arrow == Elbow {
		e.retype(el.ID, Elbow)
	}
	e.leaveFrame(el.ID)
	if strings.TrimSpace(d.Text) != "" {
		e.letter(el.ID, d.Text, d.Look)
	}
	return el.ID, nil
}

func endOf(n int) end {
	if n == 0 {
		return startEnd
	}
	return endEnd
}

// way are the points of a line to add, on the canvas.
func (e *Editor) way(d Draft) ([]geom.Point, error) {
	points := slices.Clone(d.Points)
	if d.From == "" && d.To == "" {
		if len(points) < 2 {
			return nil, fmt.Errorf("a %s needs at least two points", d.Type)
		}
		return points, distinct(points)
	}
	if d.Type != element.Arrow {
		return nil, errors.New("only arrows can be attached; make it an arrow without arrowheads")
	}
	m := e.byID()
	var centers [2]geom.Point
	for i, id := range [2]string{d.From, d.To} {
		if id == "" {
			continue
		}
		shape := m[id]
		if shape == nil {
			return nil, fmt.Errorf("there is no element with the id %q to attach the arrow to", id)
		}
		if !shape.Attachable() {
			return nil, fmt.Errorf("arrows can't be attached to %q, which is a %s", id, shape.Type)
		}
		centers[i] = m.Center(shape)
	}
	switch {
	case len(points) > 1:
	case d.From == "" || d.To == "":
		if len(points) == 0 {
			return nil, errors.New("an arrow with one end attached needs a point for the other end")
		}
		if d.From != "" {
			points = []geom.Point{centers[0], points[0]}
		} else {
			points = []geom.Point{points[0], centers[1]}
		}
	case d.From == d.To:
		return nil, errors.New("an arrow from a shape to itself needs points to go around")
	default:
		points = slices.Insert(points, 0, centers[0])
		points = append(points, centers[1])
	}
	return points, distinct(points)
}

// distinct wants points that a line can go through.
func distinct(points []geom.Point) error {
	for _, p := range points[1:] {
		if geom.Distance(p, points[0]) >= 1 {
			return nil
		}
	}
	return errors.New("all points of the line are in the same place")
}

func named(el *element.Element, id string) {
	if id != "" {
		el.ID = id
	}
}

// dress gives an element a look, but for what is up to its text and the type of
// an arrow.
func (l Look) dress(el *element.Element) {
	for _, s := range []struct {
		from *string
		to   *string
	}{{l.Stroke, &el.StrokeColor}, {l.Background, &el.BackgroundColor}, {l.Fill, &el.FillStyle}, {l.Dash, &el.StrokeStyle}} {
		if s.from != nil {
			*s.to = *s.from
		}
	}
	if l.Thickness != nil {
		el.StrokeWidth = *l.Thickness
	}
	if l.Opacity != nil {
		el.Opacity = *l.Opacity
	}
	if l.Round != nil && el.Type != element.Arrow {
		el.Roundness = roundness(el.Type, *l.Round)
	}
	if el.Type != element.Arrow {
		return
	}
	if l.Arrow != nil && *l.Arrow != Elbow && !el.Elbowed {
		l.Arrow.apply(el)
	}
	if l.Start != nil {
		setHead(el, startEnd, *l.Start)
	}
	if l.End != nil {
		setHead(el, endEnd, *l.End)
	}
}

// letter writes a text or the label of a shape. The shape grows if it has to.
func (e *Editor) letter(id, s string, l Look) {
	e.writeIn(e.find(id))
	e.changeOne(e.writing.id, func(el *element.Element) {
		if l.TextColor != nil {
			el.StrokeColor = *l.TextColor
		}
		if l.FontSize != nil {
			el.FontSize = *l.FontSize
			if el.BaseFontSize != nil {
				el.BaseFontSize = l.FontSize
			}
		}
	})
	e.Type(s)
	e.writing = nil
}

// Alter changes an element, in a Step. Its label, what is in a frame and the
// arrows attached to it follow.
func (e *Editor) Alter(id string, c Change) error {
	el := e.find(id)
	switch {
	case el == nil:
		return fmt.Errorf("there is no element with the id %q", id)
	case el.Locked:
		return fmt.Errorf("%q is locked; it has to be unlocked in the app first", id)
	}
	if err := e.reword(el, c); err != nil {
		return err
	}
	if err := e.resizeTo(id, c); err != nil {
		return err
	}
	if c.X != nil || c.Y != nil {
		e.moveTo(id, c.X, c.Y)
	}
	before := e.find(id)
	e.changeOne(id, c.dress)
	if c.Arrow != nil && before.Type == element.Arrow && typeOf(before) != *c.Arrow {
		e.retype(id, *c.Arrow)
	} else if before.IsElbowArrow() && (c.Start != nil || c.End != nil) {
		e.reroute(id) // a head needs room
	}
	if c.Thickness != nil {
		e.follow(map[string]bool{id: true})
	}
	return nil
}

// reword changes the text of an element, and what the letters look like.
func (e *Editor) reword(el *element.Element, c Change) error {
	if c.Text == nil && c.TextColor == nil && c.FontSize == nil {
		return nil
	}
	if el.IsFrameLike() {
		if c.Text != nil {
			e.changeOne(el.ID, func(el *element.Element) { el.Name = c.Text })
		}
		return nil
	}
	if el.Type != element.Text && !holdsText(el) {
		return fmt.Errorf("a %s has no text", el.Type)
	}
	label := el
	if el.Type != element.Text {
		label = e.byID().BoundText(el)
	}
	s := ""
	if label != nil {
		s = label.OriginalText
	}
	if c.Text != nil {
		s = *c.Text
	}
	switch {
	case strings.TrimSpace(s) != "":
		e.letter(el.ID, s, c.Look)
	case el.Type == element.Text:
		return errors.New("a text needs letters; delete the element instead")
	case label != nil:
		e.remove(setOf(label))
	}
	return nil
}

func (e *Editor) resizeTo(id string, c Change) error {
	if c.Width == nil && c.Height == nil {
		return nil
	}
	el := e.find(id)
	switch {
	case el.IsLinear() || el.Type == element.FreeDraw:
		return fmt.Errorf("a %s gets its size from its points; delete it and add another one", el.Type)
	case el.Type == element.Text && c.Height != nil:
		return errors.New("a text gets its height from its letters; change its width or fontSize")
	case c.Width != nil && *c.Width < 1 || c.Height != nil && *c.Height < 1:
		return errors.New("a width or height has to be at least 1")
	}
	e.changeOne(id, func(el *element.Element) {
		if c.Width != nil {
			el.Width = *c.Width
		}
		if c.Height != nil {
			el.Height = *c.Height
			if el.Type == element.StickyNote {
				el.BaseHeight = *c.Height
			}
		}
		if el.Type == element.Text {
			el.AutoResize = false
		}
	})
	if el.Type == element.Text {
		e.letter(id, el.OriginalText, Look{})
	}
	e.settle(map[string]bool{id: true})
	return nil
}

// moveTo moves an element, with what belongs to it, so that its top left is at
// a place. It goes into the frame there, or leaves the one it was in.
func (e *Editor) moveTo(id string, x, y *float64) {
	el, m := e.find(id), e.byID()
	box := element.Bounds{el.X, el.Y}
	if el.IsLinear() || el.Type == element.FreeDraw {
		box = m.Box(el)
	}
	by := geom.Vector{}
	if x != nil {
		by[0] = *x - box[0]
	}
	if y != nil {
		by[1] = *y - box[1]
	}
	if math.Abs(by[0]) < geom.Precision && math.Abs(by[1]) < geom.Precision {
		return
	}
	if el.ContainerID != nil {
		return // a label stays in its shape
	}
	e.selectOnly(setOf(el))
	e.shift(e.now.elements, e.moved(e.now.elements), by)
	e.moveToFrame(e.byID().Center(e.find(id)))
}

// Delete removes elements with their labels, in a Step. What is in a frame
// stays.
func (e *Editor) Delete(ids ...string) error {
	gone := map[string]bool{}
	for _, id := range ids {
		el := e.find(id)
		if el == nil {
			return fmt.Errorf("there is no element with the id %q", id)
		}
		if el.Locked {
			return fmt.Errorf("%q is locked; it has to be unlocked in the app first", id)
		}
		gone[id] = true
	}
	e.remove(gone)
	return nil
}

// Room is how large a shape has to be for a label of a size.
func Room(t element.Type, width, height float64) (w, h float64) {
	return roomFor(t, width) + 1, roomFor(t, height) + 1 // as the room of an ellipse is rounded
}

// What the panel and the toolbar cover of the canvas, and what is left free at
// the other sides, in pixels.
const (
	coveredLeft, coveredTop = 240, 100
	freeSide                = 40
)

// Reveal shows the whole drawing, unless it already is shown.
func (e *Editor) Reveal() {
	if len(e.now.elements) == 0 {
		return
	}
	box := e.byID().CommonBounds(e.now.elements)
	lo, hi := geom.Point{coveredLeft, coveredTop}, geom.Point{e.size[0] - freeSide, e.size[1] - freeSide}
	from, to := e.view.Pixel(geom.Point{box[0], box[1]}), e.view.Pixel(geom.Point{box[2], box[3]})
	if from[0] >= lo[0] && from[1] >= lo[1] && to[0] <= hi[0] && to[1] <= hi[1] {
		return
	}
	next := View{Zoom: 1}
	for i := range lo {
		next.Zoom = min(next.Zoom, (hi[i]-lo[i])/math.Max(box[i+2]-box[i], 1))
	}
	next.Zoom = geom.Clamp(math.Floor(next.Zoom*100)/100, minZoom, 1)
	for i, c := range box.Center() {
		next.Scroll[i] = (lo[i]+hi[i])/2/next.Zoom - c
	}
	e.show(next)
}

// CopyTo copies the selected elements, in a Step, and selects the copies. They
// belong to the frame where they end up.
func (e *Editor) CopyTo(by geom.Vector) {
	e.DuplicateBy(by)
	if copies := e.Selection(); len(copies) > 0 {
		e.moveToFrame(e.byID().CommonBounds(copies).Center())
	}
}

// Element returns the element with the id, or nil.
func (e *Editor) Element(id string) *element.Element { return e.find(id) }
