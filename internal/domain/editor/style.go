package editor

import (
	"maps"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
)

const (
	transparent = "transparent"
	stickyColor = "#ffdf6b"
	frameColor  = "#bbb"
)

// Style is what new elements look like.
type Style struct {
	Stroke, Background string
	Fill, Dash         string
	Width              float64 // freehand strokes are half as wide
	Roughness, Opacity float64
	Round              bool
	Font               font.Family
	FontSize           float64
	Align              string
}

func defaultStyle() Style {
	return Style{
		Stroke: "#1e1e1e", Background: transparent, Fill: "solid", Dash: element.StrokeSolid,
		Width: 2, Roughness: element.Artist, Opacity: 100, Round: true,
		Font: font.Default, FontSize: 20, Align: "left",
	}
}

func styleOf(el *element.Element, s Style) Style {
	was := s
	s.Stroke, s.Background, s.Fill, s.Dash = el.StrokeColor, el.BackgroundColor, el.FillStyle, el.StrokeStyle
	s.Width, s.Roughness, s.Opacity, s.Round = el.StrokeWidth, el.Roughness, el.Opacity, el.Roundness != nil
	switch el.Type {
	case element.FreeDraw:
		s.Width *= 2
	case element.Arrow: // has a type instead
		s.Round = was.Round
	case element.Text:
		s.Font, s.FontSize, s.Align = el.FontFamily, el.FontSize, el.TextAlign
	default:
	}
	return s
}

// Style is the look of the text being typed, the selected elements, or of new ones.
func (e *Editor) Style() Style {
	if el := e.Writing(); el != nil {
		return styleOf(el, e.style)
	}
	if selected := e.Selection(); len(selected) > 0 {
		s := styleOf(selected[0], e.style)
		if label := e.byID().BoundText(selected[0]); label != nil {
			s.Font, s.FontSize, s.Align = label.FontFamily, label.FontSize, label.TextAlign
		}
		return s
	}
	return e.style
}

// Restyle changes the look of the selected elements, and of new ones: what
// is different in next from the current Style.
func (e *Editor) Restyle(next Style) {
	now := e.Style()
	if next == now {
		return
	}
	merge(&e.style.Stroke, now.Stroke, next.Stroke)
	merge(&e.style.Background, now.Background, next.Background)
	merge(&e.style.Fill, now.Fill, next.Fill)
	merge(&e.style.Dash, now.Dash, next.Dash)
	merge(&e.style.Width, now.Width, next.Width)
	merge(&e.style.Roughness, now.Roughness, next.Roughness)
	merge(&e.style.Opacity, now.Opacity, next.Opacity)
	merge(&e.style.Round, now.Round, next.Round)
	merge(&e.style.Font, now.Font, next.Font)
	merge(&e.style.FontSize, now.FontSize, next.FontSize)
	merge(&e.style.Align, now.Align, next.Align)
	e.revision++

	ids := e.moved(e.now.elements)
	fits := maps.Clone(ids)
	if el := e.Writing(); el != nil {
		ids = setOf(el)
		fits = map[string]bool{el.ID: true}
		if el.ContainerID != nil {
			fits[*el.ContainerID] = true
		}
	}
	freed := map[string]bool{} // texts of another size, that arrows can be attached to
	e.change(func(el *element.Element) bool {
		if !ids[el.ID] || el.IsFrameLike() {
			return false
		}
		merge(&el.StrokeColor, now.Stroke, next.Stroke)
		if el.Type != element.Text && (el.Type != element.StickyNote || next.Background != transparent) {
			merge(&el.BackgroundColor, now.Background, next.Background)
		}
		merge(&el.FillStyle, now.Fill, next.Fill)
		merge(&el.StrokeStyle, now.Dash, next.Dash)
		merge(&el.Roughness, now.Roughness, next.Roughness)
		merge(&el.Opacity, now.Opacity, next.Opacity)
		if next.Width != now.Width {
			el.StrokeWidth = next.Width
			if el.Type == element.FreeDraw {
				el.StrokeWidth /= 2
			}
		}
		if next.Round != now.Round && !el.Elbowed {
			el.Roundness = roundness(el.Type, next.Round)
		}
		if el.Type == element.Text {
			merge(&el.TextAlign, now.Align, next.Align)
			if next.Font != now.Font {
				el.FontFamily, el.LineHeight = next.Font, next.Font.LineHeight()
			}
			if next.FontSize != now.FontSize {
				el.FontSize = next.FontSize
				if el.BaseFontSize != nil {
					size := next.FontSize
					el.BaseFontSize = &size
				}
			}
			if el.ContainerID == nil && (next.Font != now.Font || next.FontSize != now.FontSize) {
				freed[el.ID] = true
				if el.AutoResize {
					width, height := e.measure(el.Text, el)
					if next.FontSize != now.FontSize { // it stays around its middle, or the side it is aligned to
						el.Y += (el.Height - height) / 2
						switch el.TextAlign {
						case "center":
							el.X += (el.Width - width) / 2
						case "right":
							el.X += el.Width - width
						}
					}
					el.Width, el.Height = width, height
				} else {
					el.Text = e.wrap(el.OriginalText, el, el.Width)
					_, el.Height = e.measure(el.Text, el)
				}
			}
		}
		return true
	})
	if next.Background != now.Background && !color.IsTransparent(next.Background) {
		e.closeFilled()
	}
	for id := range fits {
		e.refit(id)
	}
	e.follow(freed)
	if e.writing == nil && !e.busy() {
		e.capture()
	}
}

func merge[T comparable](to *T, old, next T) {
	if next != old {
		*to = next
	}
}

// roundness is how a type of element is rounded, or nil.
func roundness(t element.Type, round bool) *element.Roundness {
	if !round {
		return nil
	}
	switch t {
	case element.Rect:
		return &element.Roundness{Type: element.RoundAdaptive}
	case element.Diamond, element.Ellipse, element.Line, element.Arrow, element.StickyNote:
		return &element.Roundness{Type: element.RoundProportional}
	default:
		return nil
	}
}
