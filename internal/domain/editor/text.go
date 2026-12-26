package editor

import (
	"math"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

const (
	labelPadding = 5
	// an arrow's label takes this much of its width, or this many font sizes
	arrowLabel, arrowLabelSizes = 0.7, 11

	stickySize, stickyLeast   = 250, 75
	stickyPadding             = 16
	stickyInset               = 2*stickyPadding + 20 // with the date below
	stickyMinFont, stickyStep = 16, 2
	stickyMaxFont             = 512
)

// writing is a text being typed.
type writing struct {
	id     string
	height float64 // of what it is the label of, before
}

// Writing is the text being typed, or nil.
func (e *Editor) Writing() *element.Element {
	if e.writing == nil {
		return nil
	}
	return e.find(e.writing.id)
}

func (e *Editor) measure(s string, el *element.Element) (width, height float64) {
	return text.Size(e.measurer, s, font.Font{Family: el.FontFamily, Size: el.FontSize}, el.LineHeight)
}

func (e *Editor) wrap(s string, el *element.Element, width float64) string {
	return text.Wrap(e.measurer, s, font.Font{Family: el.FontFamily, Size: el.FontSize}, width)
}

// newText returns an empty text, with the middle of its first line at a place.
func (e *Editor) newText(p geom.Point) *element.Element {
	el := e.newElement(element.Text, p)
	el.Roundness, el.AutoResize = nil, true
	el.FontFamily, el.FontSize, el.LineHeight = e.style.Font, e.style.FontSize, e.style.Font.LineHeight()
	el.TextAlign, el.VerticalAlign = e.style.Align, "top"
	el.BackgroundColor = transparent
	el.Height = el.FontSize * el.LineHeight
	el.Y -= el.Height / 2
	return el
}

// Write starts typing at a place: in the text or shape there, or in a new text.
func (e *Editor) Write(at geom.Point) {
	if e.busy() || e.writing != nil {
		return
	}
	p := e.view.Scene(at)
	hit := e.top(p)
	if hit == nil {
		m := e.byID()
		for _, el := range slices.Backward(e.now.elements) { // the inside of a transparent shape counts
			if holdsText(el) && !el.IsLinear() && !el.Locked && outline(m, el).includes(p) {
				hit = el
				break
			}
		}
	}
	if hit != nil && (hit.Type == element.Text || holdsText(hit)) {
		e.writeIn(hit)
		return
	}
	el := e.newText(p)
	e.place(el)
	e.selectOnly(nil)
	e.writing = &writing{id: el.ID}
}

func holdsText(el *element.Element) bool {
	switch el.Type {
	case element.Rect, element.Diamond, element.Ellipse, element.StickyNote, element.Arrow:
		return true
	default:
		return false
	}
}

// writeIn starts typing in a text, or the label of a shape.
func (e *Editor) writeIn(el *element.Element) {
	if el.Type == element.Text {
		e.writing = &writing{id: el.ID}
		return
	}
	label := e.byID().BoundText(el)
	if label == nil {
		label = e.newText(e.byID().Center(el))
		label.TextAlign, label.VerticalAlign, label.ContainerID = "center", "middle", &el.ID
		label.FrameID, label.GroupIDs = el.FrameID, el.GroupIDs
		if el.Type == element.Arrow {
			middle := 0.5
			label.LabelPosition = &middle
		}
		if el.Type == element.StickyNote {
			size := label.FontSize
			label.BaseFontSize, label.StrokeColor = &size, el.StrokeColor
		}
		next := slices.Clone(e.now.elements)
		i := slices.IndexFunc(next, func(other *element.Element) bool { return other.ID == el.ID })
		e.order(slices.Insert(next, i+1, label), map[string]bool{label.ID: true})
		e.changeOne(el.ID, func(el *element.Element) {
			el.BoundElements = append(slices.Clone(el.BoundElements), element.BoundElement{ID: label.ID, Type: element.Text})
		})
	}
	e.writing = &writing{id: label.ID, height: el.Height}
	e.refit(el.ID)
}

// Type replaces the text being typed.
func (e *Editor) Type(s string) {
	el := e.Writing()
	if el == nil {
		return
	}
	s = text.Normalize(s)
	e.changeOne(el.ID, func(el *element.Element) {
		el.OriginalText, el.Text = s, s
		if el.ContainerID != nil {
			return
		}
		if !el.AutoResize {
			el.Text = e.wrap(s, el, el.Width)
			_, el.Height = e.measure(el.Text, el)
			return
		}
		old := el.Width
		el.Width, el.Height = e.measure(s, el)
		switch el.TextAlign {
		case "center":
			el.X -= (el.Width - old) / 2
		case "right":
			el.X -= el.Width - old
		}
	})
	if el.ContainerID != nil {
		if container := e.find(*el.ContainerID); container != nil && container.Type != element.StickyNote && container.Type != element.Arrow {
			e.changeOne(container.ID, func(el *element.Element) { el.Height = e.writing.height })
		}
		e.relabel(*el.ContainerID)
		e.follow(map[string]bool{*el.ContainerID: true})
	}
}

// Written ends typing. A text without letters is gone. What was written is
// selected if that is wanted.
func (e *Editor) Written(selected bool) {
	el := e.Writing()
	if el == nil {
		return
	}
	e.writing = nil
	what := el
	if el.ContainerID != nil {
		if container := e.find(*el.ContainerID); container != nil {
			what = container
		}
	}
	if strings.TrimSpace(el.OriginalText) == "" {
		e.remove(setOf(el))
	}
	what = e.find(what.ID)
	if !e.tools.Active.Locked {
		e.done(nil)
	}
	if selected && what != nil && !e.tools.Active.Locked {
		e.selectOnly(setOf(what))
	}
	e.capture()
}

// maxLabelWidth is the room for a label across a shape.
func maxLabelWidth(el, label *element.Element) float64 {
	switch el.Type {
	case element.Arrow:
		return math.Max(arrowLabel*el.Width, label.FontSize*arrowLabelSizes)
	case element.Ellipse:
		return math.Round(el.Width/2*math.Sqrt2) - 2*labelPadding
	case element.Diamond:
		return math.Round(el.Width/2) - 2*labelPadding
	case element.StickyNote:
		return el.Width - 2*stickyPadding
	default:
		return el.Width - 2*labelPadding
	}
}

func maxLabelHeight(el, label *element.Element) float64 {
	switch el.Type {
	case element.Arrow:
		return label.Height
	case element.Ellipse:
		return math.Round(el.Height/2*math.Sqrt2) - 2*labelPadding
	case element.Diamond:
		return math.Round(el.Height/2) - 2*labelPadding
	case element.StickyNote:
		return math.Max(0, el.Height-stickyInset)
	default:
		return el.Height - 2*labelPadding
	}
}

// roomFor is how high a shape has to be for a label of a height.
func roomFor(t element.Type, height float64) float64 {
	height = math.Ceil(height) + 2*labelPadding
	switch t {
	case element.Ellipse:
		return math.Round(height / math.Sqrt2 * 2)
	case element.Diamond:
		return 2 * height
	default:
		return height
	}
}

// leastSize is how small a shape can be made with its label.
func (e *Editor) leastSize(el, label *element.Element, keep bool) (geom.Point, bool) {
	if el.Type == element.StickyNote {
		least := geom.Point{stickyLeast, stickyLeast}
		if label != nil {
			line := math.Ceil(math.Min(stickyMaxFont, math.Max(1, baseSize(label))) * label.LineHeight)
			least = geom.Point{math.Max(stickyLeast, line+2*stickyPadding), math.Max(stickyLeast, line+stickyInset)}
		}
		return least, true
	}
	if label == nil || keep {
		return geom.Point{}, false
	}
	widest := 0.0
	for _, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789" {
		w, _ := e.measure(string(r), label)
		widest = math.Max(widest, w)
	}
	return geom.Point{widest + 2*labelPadding, label.FontSize*label.LineHeight + 2*labelPadding}, true
}

func baseSize(label *element.Element) float64 {
	if label.BaseFontSize != nil {
		return *label.BaseFontSize
	}
	return label.FontSize
}

// fitting is how a shape and its label are made to fit.
type fitting struct {
	size           float64 // of the font; 0 keeps it
	base           float64 // height of a sticky note; 0 keeps it
	bottom, center bool    // what stays when the shape has to grow; else the top
}

// refit is relabel for a shape that may grow, with the arrows bound to it.
func (e *Editor) refit(id string) {
	before := e.byID()
	e.relabel(id)
	if was, now := before[id], e.find(id); was != nil && now != nil && !sameBox(was, now) {
		e.follow(map[string]bool{id: true})
	}
}

// relabel lays out the label of a shape, if it has one.
func (e *Editor) relabel(id string) { e.fit(id, fitting{}) }

// fit lays out the label of a shape and lets the shape grow around it. It
// ports redrawTextBoundingBox and getStickyNoteLayout.
func (e *Editor) fit(id string, f fitting) {
	m := e.byID()
	el := m[id]
	if el == nil || el.Type != element.StickyNote && m.BoundText(el) == nil {
		return
	}
	shape, height := *el, el.Height
	var label *element.Element
	if l := m.BoundText(el); l != nil {
		c := *l
		label = &c
	}
	if shape.Type == element.StickyNote {
		if f.base != 0 {
			shape.BaseHeight = f.base
		} else if shape.BaseHeight == 0 {
			shape.BaseHeight = shape.Height
		}
		shape.Width, shape.BaseHeight = math.Max(shape.Width, stickyLeast), math.Max(shape.BaseHeight, stickyLeast)
		height = shape.BaseHeight
	}
	if label != nil {
		if shape.Type == element.StickyNote {
			base := f.size
			if base == 0 {
				base = baseSize(label)
			}
			base = math.Min(stickyMaxFont, math.Max(1, base))
			label.BaseFontSize = &base
			e.fitSticky(&shape, label, base)
			height = math.Max(height, label.Height+stickyInset)
		} else {
			if f.size != 0 {
				label.FontSize = f.size
			}
			label.Text = e.wrap(label.OriginalText, label, maxLabelWidth(&shape, label))
			label.Width, label.Height = e.measure(label.Text, label)
			if shape.Type != element.Arrow && !shape.IsWedge() && label.Height > maxLabelHeight(&shape, label) {
				height = roomFor(shape.Type, label.Height)
			}
		}
	}
	if by := height - shape.Height; by != 0 {
		side := Side("s")
		if f.bottom {
			side = "n"
		}
		at := resizedOrigin(geom.Point{shape.X, shape.Y}, geom.Point{shape.Width, shape.Height},
			geom.Point{shape.Width, height}, shape.Angle, side, true, f.center)
		shape.X, shape.Y, shape.Height = at[0], at[1], height
	}
	if label != nil {
		e.placeLabel(&shape, label)
	}
	e.change(func(c *element.Element) bool {
		switch {
		case c.ID == id && !sameBox(c, &shape):
			c.X, c.Y, c.Width, c.Height, c.BaseHeight = shape.X, shape.Y, shape.Width, shape.Height, shape.BaseHeight
			return true
		case label != nil && c.ID == label.ID:
			*c = *label
			return true
		}
		return false
	})
}

func sameBox(a, b *element.Element) bool {
	return a.X == b.X && a.Y == b.Y && a.Width == b.Width && a.Height == b.Height && a.BaseHeight == b.BaseHeight
}

// fitSticky sets a label in the largest font that fits the note.
func (e *Editor) fitSticky(note, label *element.Element, base float64) {
	width, height := math.Max(note.Width-2*stickyPadding, 1), math.Max(note.BaseHeight-stickyInset, 0)
	least := math.Min(stickyMinFont, base)
	for label.FontSize = base; ; label.FontSize = math.Max(least, label.FontSize-stickyStep) {
		label.Text = e.wrap(label.OriginalText, label, width)
		label.Width, label.Height = e.measure(label.Text, label)
		if label.Width <= width && label.Height <= height || label.FontSize <= least || strings.TrimSpace(label.OriginalText) == "" {
			return
		}
	}
}

func (e *Editor) placeLabel(shape, label *element.Element) {
	m := element.Map{shape.ID: shape, label.ID: label}
	if shape.Type == element.Arrow {
		p := m.LabelPosition(shape, label)
		label.X, label.Y, label.Angle = p[0], p[1], 0
		return
	}
	if shape.IsWedge() {
		return // stays where the file has it
	}
	padding := float64(labelPadding)
	if shape.Type == element.StickyNote {
		padding = stickyPadding
	}
	at := geom.Point{shape.X + padding, shape.Y + padding}
	switch shape.Type {
	case element.Ellipse:
		at[0] += shape.Width / 2 * (1 - math.Sqrt2/2)
		at[1] += shape.Height / 2 * (1 - math.Sqrt2/2)
	case element.Diamond:
		at[0] += shape.Width / 4
		at[1] += shape.Height / 4
	default:
	}
	w, h := maxLabelWidth(shape, label), maxLabelHeight(shape, label)
	p := at
	switch label.VerticalAlign {
	case "top":
	case "bottom":
		p[1] += h - label.Height
	default:
		if shape.Type == element.StickyNote {
			p[1] += math.Min((shape.Height-2*stickyPadding-label.Height)/2, h-label.Height)
		} else {
			p[1] += h/2 - label.Height/2
		}
	}
	switch label.TextAlign {
	case "left":
	case "right":
		p[0] += w - label.Width
	default:
		p[0] += w/2 - label.Width/2
	}
	label.Angle = shape.Angle
	if shape.Angle != 0 {
		center := geom.Point{at[0] + w/2, at[1] + h/2}
		if shape.Type == element.StickyNote {
			center = geom.Point{shape.X + shape.Width/2, shape.Y + shape.Height/2}
		}
		middle := geom.Point{p[0] + label.Width/2, p[1] + label.Height/2}.Rotate(center, shape.Angle)
		p = geom.Point{middle[0] - label.Width/2, middle[1] - label.Height/2}
	}
	label.X, label.Y = p[0], p[1]
}

// DoubleClick starts typing, in the text or shape at a place or in a new text.
// On a selected line it starts editing the points, and on an arrow with Ctrl.
func (e *Editor) DoubleClick(at geom.Point, m Modifiers) {
	if e.startsPoints(m) {
		return
	}
	if e.tools.Active.Type == tool.Selection && !e.releaseSegment(e.view.Scene(at)) {
		e.Write(at)
	}
}
