// Package export turns drawings into SVG images. It ports
// packages/xdraw/scene/export.ts and renderer/staticSvgScene.ts.
//
// Web pages on the canvas are drawn as a box with their address.
package export

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
)

// Options are how an image looks. The zero value is what the editor exports:
// everything, on the drawing's background, in light colors.
type Options struct {
	Size
	Dark bool
	// Background is the color behind the drawing; empty for the drawing's
	// own.
	Background string
	// NoBackground leaves the background out.
	NoBackground bool
	// Frame is the id of a frame to show alone; empty for everything.
	Frame string
	// NoFrameNames, NoFrameOutlines and NoFrameClip change how frames look.
	NoFrameNames, NoFrameOutlines, NoFrameClip bool
	// CopyImages stores an image that is used twice two times, for programs
	// that can't reuse one.
	CopyImages bool
	// Work is how much all shapes may take together; 0 limits only each one.
	Work int
	// FontFaces are the @font-face rules to include.
	FontFaces []string
	// Now decides whether sticky notes show the year they were written in.
	Now time.Time
}

// ErrNoFrame is returned when the drawing has no frame with the asked id.
var ErrNoFrame = errors.New("the drawing has no such frame")

// How frames look.
const (
	frameStroke      = "#bbb"
	frameStrokeWidth = 2
	frameRadius      = 8
	frameNameOffset  = 3
	frameNameSize    = 14
	frameNameHeight  = 1.25
	frameNameLight   = "#999999"
	frameNameDark    = "#7a7a7a"
)

// SVG draws a drawing. If parts of it can't be drawn, the image has the rest
// and err says which are missing.
func SVG(d *drawing.Drawing, o Options, m text.Measurer) (svg string, err error) {
	elements := d.Elements
	var frame *element.Element
	if o.Frame != "" {
		i := slices.IndexFunc(elements, func(e *element.Element) bool { return e.ID == o.Frame && e.IsFrameLike() })
		if i < 0 {
			return "", ErrNoFrame
		}
		frame = elements[i]
	}
	background := o.Background
	if background == "" {
		background = d.Background
	}

	shown := elements
	var content element.Bounds
	size := o.Size
	switch {
	case frame != nil:
		shown = element.NewMap(elements).OverlappingFrame(elements, frame)
		content = element.NewMap(elements).Bounds(frame)
		size.Padding = new(float64)
	case !o.NoFrameNames:
		shown = withFrameNames(elements, o.Dark, m)
		fallthrough
	default:
		roots := element.Roots(shown)
		content = element.NewMap(roots).CommonBounds(roots)
	}
	v := size.view(content)

	root := tag("svg").
		set("version", "1.1").
		set("xmlns", "http://www.w3.org/2000/svg").
		set("viewBox", "0 0 "+num(v.width/v.scale)+" "+num(v.height/v.scale)).
		num("width", v.width).
		num("height", v.height)
	defs := tag("defs")
	root.add(comment("svg-source:xdraw"), tag("metadata"), defs)

	look := element.Look{Dark: o.Dark, Exporting: true, Background: background}
	if o.Work > 0 {
		look.Work = rough.NewWork(o.Work, nil)
	}
	r := renderer{
		elements: element.NewMap(shown),
		files:    d.Files,
		options:  o,
		look:     look,
		measurer: m,
		x:        -(v.x - v.padding),
		y:        -(v.y - v.padding),
		out:      root,
		defs:     defs,
		images:   map[string]bool{},
		clip:     !o.NoFrameClip && frame == nil,
		outlines: !o.NoFrameOutlines && frame == nil,
	}
	for _, e := range elements {
		if e.IsFrameLike() {
			defs.add(r.frameClip(e, frame == nil))
		}
	}
	const indent = "\n      "
	defs.add(tag("style").set("class", "style-fonts").add(textNode(indent + strings.Join(o.FontFaces, indent))))

	if !o.NoBackground && background != "transparent" {
		root.add(tag("rect").
			set("x", "0").set("y", "0").
			num("width", v.width/v.scale).num("height", v.height/v.scale).
			set("fill", color.Themed(background, o.Dark)))
	}
	if frame != nil {
		r.out = tag("g").set("clip-path", "url(#"+frame.ID+")")
		r.defs = r.out
		root.add(r.out)
	}
	err = r.scene(shown)
	return root.String(), err
}

// withFrameNames puts the name of every frame below it.
func withFrameNames(elements []*element.Element, dark bool, m text.Measurer) []*element.Element {
	out := make([]*element.Element, 0, len(elements))
	for _, e := range elements {
		if e.IsFrameLike() {
			stroke := frameNameLight
			if dark {
				stroke = color.Undark(frameNameDark) // drawing it darkens it again
			}
			name := text.Normalize(e.FrameTitle())
			f := font.Font{Family: font.Helvetica, Size: frameNameSize}
			width, height := text.Size(m, name, f, frameNameHeight)
			if width > e.Width {
				name, width = text.Truncate(m, name, f, e.Width), e.Width
			}
			out = append(out, &element.Element{
				Type: element.Text, X: e.X, Y: e.Y - frameNameOffset - height, Width: width, Height: height,
				StrokeColor: stroke, Opacity: 100, Text: name, FontSize: f.Size, FontFamily: f.Family,
				TextAlign: "left", LineHeight: frameNameHeight,
			})
		}
		out = append(out, e)
	}
	return out
}
