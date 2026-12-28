package editor

import (
	"reflect"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/elbow"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
)

// look is what was copied to give it to other elements: an element as it was,
// and its label if it had one.
type look struct{ of, label *element.Element }

// CopyStyles takes the look of the selected element, the lowest if there are
// more. Without any, it keeps what was copied before. It ports actionCopyStyles.
func (e *Editor) CopyStyles() {
	if selected := e.Selection(); len(selected) > 0 {
		e.look = look{of: selected[0], label: e.byID().BoundText(selected[0])}
	}
}

// PasteStyles gives the selected elements the look that was copied, and their
// labels that of its label. It ports actionPasteStyles.
func (e *Editor) PasteStyles() {
	if e.look.of == nil || e.occupied() {
		return
	}
	m, dressed := e.byID(), map[string]bool{}
	for _, el := range e.Selection() {
		e.dress(el, e.look.of, dressed)
		if label := m.BoundText(el); label != nil && e.look.label != nil {
			e.dress(label, e.look.label, dressed)
		}
	}
	for _, el := range e.Selection() {
		label := e.byID().BoundText(el)
		if el.Type == element.StickyNote && label != nil {
			e.oneInk(m, el.ID, label.ID)
		}
		if dressed[el.ID] && el.IsElbowArrow() && e.look.of.Type == element.Arrow {
			e.route(el.ID, elbow.Change{}, elbow.Options{})
		}
		if el.Type == element.StickyNote && dressed[el.ID] || label != nil && dressed[label.ID] {
			e.refit(el.ID)
		}
	}
	e.follow(dressed)
	e.capture()
}

// dress gives an element the look of another, and notes that in dressed if that
// is a change. Texts that stand alone are measured again.
func (e *Editor) dress(el, from *element.Element, dressed map[string]bool) {
	next := *el
	next.BackgroundColor, next.StrokeColor = from.BackgroundColor, from.StrokeColor
	next.StrokeWidth, next.StrokeStyle, next.FillStyle = from.StrokeWidth, from.StrokeStyle, from.FillStyle
	next.Opacity, next.Roughness = from.Opacity, from.Roughness
	next.Roundness = roundnessFrom(from.Roundness, el)
	switch {
	case el.Type == element.Text:
		e.dressText(&next, from)
	case el.Type == element.Arrow && from.Type == element.Arrow:
		next.StartArrowhead, next.EndArrowhead = from.StartArrowhead, from.EndArrowhead
	case el.IsFrameLike():
		next.Roundness, next.BackgroundColor = nil, transparent
	case el.Type == element.StickyNote: // always filled, with ink that can be seen
		next.FillStyle = "solid"
		if color.IsTransparent(next.BackgroundColor) {
			next.BackgroundColor = stickyColor
		}
		if color.IsTransparent(next.StrokeColor) {
			next.StrokeColor = defaultStyle().Stroke
		}
	}
	if reflect.DeepEqual(&next, el) {
		return
	}
	dressed[el.ID] = true
	e.changeOne(el.ID, func(c *element.Element) { *c = next })
}

// dressText gives a text the font of another one, or that of new texts if the
// look is that of a shape.
func (e *Editor) dressText(el, from *element.Element) {
	size := 0.0
	el.FontFamily, el.TextAlign, el.LineHeight = font.Default, "left", font.Default.LineHeight()
	if from.Type == element.Text {
		size = baseSize(from)
		el.FontFamily, el.TextAlign, el.LineHeight = from.FontFamily, from.TextAlign, from.LineHeight
	}
	if size == 0 {
		size = defaultStyle().FontSize
	}
	if el.BaseFontSize != nil { // of a sticky note, which makes it fit
		el.BaseFontSize = &size
		return
	}
	el.FontSize = size
	if el.ContainerID != nil {
		return
	}
	if el.AutoResize {
		el.Width, el.Height = e.measure(el.Text, el)
	} else {
		el.Text = e.wrap(el.OriginalText, el, el.Width)
		_, el.Height = e.measure(el.Text, el)
	}
}

// oneInk gives a sticky note and its label the same color: that of the one that
// got another, or else of the label, but never none. It ports syncStickyNoteInk.
func (e *Editor) oneInk(before element.Map, note, label string) {
	n, l := e.find(note), e.find(label)
	if n.StrokeColor == l.StrokeColor {
		return
	}
	to, ink := note, l.StrokeColor
	changed := func(el *element.Element) bool { return before[el.ID].StrokeColor != el.StrokeColor }
	if color.IsTransparent(l.StrokeColor) || changed(n) && !changed(l) {
		to, ink = label, n.StrokeColor
	}
	e.changeOne(to, func(el *element.Element) { el.StrokeColor = ink })
}

// roundnessFrom is how an element is rounded with the roundness of another: the
// same if its type can be, or else as its type is.
func roundnessFrom(r *element.Roundness, el *element.Element) *element.Roundness {
	if r == nil {
		return nil
	}
	var own *element.Roundness
	switch el.Type {
	case element.Rect, element.Embeddable, element.Iframe, element.Image:
		own = &element.Roundness{Type: element.RoundAdaptive}
	case element.Line, element.Arrow, element.Diamond, element.StickyNote:
		own = &element.Roundness{Type: element.RoundProportional}
	default:
		return nil
	}
	if own.Type == r.Type {
		return r
	}
	return own
}
