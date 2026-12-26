// Package diagram places boxes and arrows by itself: graphs in layers, and
// sequence diagrams from top to bottom. It also knows the everyday words for
// shapes and colors, and describes in words what a drawing shows.
//
// The layout is from github.com/vinaycharlie01/excalidraw-mcp-go.
package diagram

import (
	"math"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
)

const (
	dark, light = "#1e1e1e", "#ffffff"

	// arrowLabelShare is how much of the width of an arrow its label can take.
	arrowLabelShare = 0.7
	zoneOpacity     = 40
)

// ruler measures text in the font of new elements.
type ruler struct{ text.Measurer }

func (r ruler) size(s string, fontSize float64) (w, h float64) {
	return text.Size(r, s, font.Font{Family: font.Default, Size: fontSize}, font.Default.LineHeight())
}

func (r ruler) wrap(s string, fontSize, width float64) string {
	return text.Wrap(r, text.Normalize(s), font.Font{Family: font.Default, Size: fontSize}, width)
}

// boxOf is the box around drafts.
func (r ruler) boxOf(drafts ...editor.Draft) box {
	var out box
	for i, d := range drafts {
		b := box{X: d.At[0], Y: d.At[1], Width: d.Width, Height: d.Height}
		switch {
		case len(d.Points) > 0:
			points := make([]point, len(d.Points))
			for i, p := range d.Points {
				points[i] = point{X: p[0], Y: p[1]}
			}
			b = boundsOf(points)
		case d.Type == element.Text:
			b.Width, b.Height = r.size(d.Text, *d.FontSize)
		}
		if i == 0 {
			out = b
		} else {
			out = out.union(b)
		}
	}
	return out
}

// ShapeSize is how large to draw a shape with a label.
func ShapeSize(m text.Measurer, t element.Type, label string) (width, height float64) {
	r := ruler{m}
	b := r.nodeSize(t, r.wrap(label, nodeFont, maxLabelWidth))
	return b.Width, b.Height
}

// Letters is the color for a label: dark or light, whichever is easier to read
// on a color.
func Letters(on string) string {
	if !color.IsTransparent(on) && color.MostReadable(on, []string{dark, light}) == light {
		return light
	}
	return dark
}

func textDraft(id, s string, fontSize, x, y float64) editor.Draft {
	return editor.Draft{ID: id, Type: element.Text, At: geom.Point{x, y}, Text: s, Look: editor.Look{FontSize: &fontSize}}
}

// shapeDraft is a filled shape.
func shapeDraft(id string, t element.Type, b box, c paint, label string, fontSize float64) editor.Draft {
	letters := Letters(c.fill)
	d := editor.Draft{ID: id, Type: t, At: geom.Point{b.X, b.Y}, Width: b.Width, Height: b.Height, Text: strings.TrimSpace(label)}
	d.Look = editor.Look{Background: &c.fill, Stroke: &c.stroke, Round: new(t == element.Rect), TextColor: &letters, FontSize: &fontSize}
	return d
}

// zoneDraft is the pale box behind a part of a diagram.
func zoneDraft(id string, b box, nth int) editor.Draft {
	d := shapeDraft(id, element.Rect, b, zonePaints[nth%len(zonePaints)], "", groupFont)
	d.Thickness, d.Opacity = new(1.0), new(float64(zoneOpacity))
	return d
}

// lineDraft is a sharp arrow.
func lineDraft(id string, points []point) editor.Draft {
	d := editor.Draft{ID: id, Type: element.Arrow, Look: editor.Look{Arrow: new(editor.Sharp), Round: new(false)}}
	for _, p := range points {
		d.Points = append(d.Points, geom.Point{math.Round(p.X), math.Round(p.Y)})
	}
	return d
}
