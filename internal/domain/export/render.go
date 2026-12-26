package export

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/jsnum"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/link"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
)

// decimals is how precise the coordinates of sketched paths are.
const decimals = 2

// defaultFontSize is the size of the caption of a web page without a width.
const defaultFontSize = 20

// labelPadding is the gap around the label of a line.
const labelPadding = 5

func num(x float64) string { return jsnum.String(x) }

type renderer struct {
	elements element.Map
	files    map[string]drawing.File
	options  Options
	look     element.Look
	measurer text.Measurer
	x, y     float64 // what is added to every position
	out      *node
	defs     *node           // where images go
	images   map[string]bool // the ones in the document
	clip     bool            // frames cut off what is in them
	outlines bool            // frames have an outline
}

// placed is where an element is drawn.
type placed struct {
	at, center geom.Point // the center is relative to at
	angle      float64    // in degrees
	opacity    float64
}

func (p placed) transform() string {
	return "translate(" + num(p.at[0]) + " " + num(p.at[1]) + ") " + p.rotate(p.center)
}

func (p placed) rotate(center geom.Point) string {
	return "rotate(" + num(p.angle) + " " + num(center[0]) + " " + num(center[1]) + ")"
}

// fade sets the opacity of a sketched shape.
func (p placed) fade(n *node) *node {
	if p.opacity != 1 {
		n.num("stroke-opacity", p.opacity).num("fill-opacity", p.opacity)
	}
	return n
}

// scene draws the elements, web pages on top.
func (r *renderer) scene(elements []*element.Element) error {
	var errs []error
	for _, web := range [2]bool{false, true} {
		for _, e := range elements {
			if e.IsIframeLike() != web || e.Type == element.Text && r.elements.Container(e) != nil {
				continue // a label is drawn with what it belongs to
			}
			if r.look.Work.TooMuch() {
				return errors.Join(errs...)
			}
			errs = append(errs, r.element(e))
			if label := r.elements.BoundText(e); label != nil && !web {
				errs = append(errs, r.element(label))
			}
		}
	}
	return errors.Join(errs...)
}

func (r *renderer) place(e *element.Element) placed {
	middle := func(e *element.Element, at geom.Point) geom.Point {
		b := r.elements.Box(e)
		return geom.Point{(b[2]-b[0])/2 - (at[0] - b[0]), (b[3]-b[1])/2 - (at[1] - b[1])}
	}
	at := geom.Point{e.X, e.Y}
	p := placed{at: geom.Point{e.X + r.x, e.Y + r.y}, angle: 180 * e.Angle / math.Pi}
	if c := r.elements.Container(e); e.Type == element.Text && c != nil && c.Type == element.Arrow {
		label := r.elements.LabelPosition(c, e)
		p.center = middle(c, label)
		p.at = geom.Point{p.at[0] + label[0] - e.X, p.at[1] + label[1] - e.Y}
	} else {
		p.center = middle(e, at)
	}
	frameOpacity := 100.0
	if frame := r.elements.ContainingFrame(e); frame != nil {
		frameOpacity = frame.Opacity
	}
	p.opacity = frameOpacity * e.Opacity / 10000
	return p
}

func (r *renderer) element(e *element.Element) error {
	to := r.out
	if e.Link != nil && *e.Link != "" {
		anchor := tag("a").set("href", link.Normalize(*e.Link))
		r.out.add(anchor)
		to = anchor
	}
	p := r.place(e)
	switch e.Type {
	case element.StickyNote:
		r.stickyNote(to, e, p)
	case element.Rect, element.Diamond, element.Ellipse:
		shape, err := r.sketch(e, p)
		if err != nil {
			return err
		}
		to.add(r.clipped(e, shape)...)
	case element.Iframe, element.Embeddable:
		return r.webPage(to, e, p)
	case element.Line, element.Arrow:
		return r.linear(to, e, p)
	case element.FreeDraw:
		return r.freeDraw(to, e, p)
	case element.Image:
		r.image(to, e, p)
	case element.Frame, element.MagicFrame:
		if r.outlines {
			to.add(tag("rect").
				set("transform", p.transform()).
				set("width", num(e.Width)+"px").set("height", num(e.Height)+"px").
				num("rx", frameRadius).num("ry", frameRadius).
				set("fill", "none").
				set("stroke", color.Themed(frameStroke, r.look.Dark)).
				num("stroke-width", frameStrokeWidth))
		}
	case element.Text:
		to.add(r.clipped(e, r.text(e, p))...)
	default:
		return fmt.Errorf("draw %q: unknown type %q", e.ID, e.Type)
	}
	return nil
}

// clipped wraps nodes in the shape of the frame they are in, if any.
func (r *renderer) clipped(e *element.Element, nodes ...*node) []*node {
	if !r.clip || !r.elements.IsFrameClippable(e) {
		return nodes
	}
	frame := r.elements.ContainingFrame(e)
	if frame == nil {
		return nodes
	}
	return []*node{tag("g").set("clip-path", "url(#"+frame.ID+")").add(nodes...)}
}

func (r *renderer) frameClip(e *element.Element, rounded bool) *node {
	p := r.place(e)
	p.angle = e.Angle
	rect := tag("rect").set("transform", p.transform()).num("width", e.Width).num("height", e.Height)
	if rounded {
		rect.num("rx", frameRadius).num("ry", frameRadius)
	}
	return tag("clipPath").set("id", e.ID).add(rect)
}

// sketch draws an element of a single sketched shape.
func (r *renderer) sketch(e *element.Element, p placed) (*node, error) {
	shape, err := e.Shape(r.look)
	if err != nil {
		return nil, err
	}
	return p.fade(sketched(shape.Drawables[0])).
		set("stroke-linecap", "round").
		set("transform", p.transform()), nil
}

func dashes(lengths []float64) string {
	parts := make([]string, len(lengths))
	for i, l := range lengths {
		parts[i] = num(l)
	}
	return strings.Join(parts, " ")
}

func sketched(d rough.Drawable) *node {
	g, o := tag("g"), d.Options
	for _, set := range d.Sets {
		path := tag("path").set("d", set.SVGPath(decimals))
		switch set.Kind {
		case rough.Path:
			path.set("stroke", o.Stroke).num("stroke-width", o.StrokeWidth).set("fill", "none")
			if o.StrokeLineDash != nil {
				path.set("stroke-dasharray", dashes(o.StrokeLineDash))
			}
			if o.StrokeLineDashOffset != 0 {
				path.num("stroke-dashoffset", o.StrokeLineDashOffset)
			}
		case rough.FillPath:
			path.set("stroke", "none").set("stroke-width", "0").set("fill", o.Fill)
			if d.Shape == "curve" || d.Shape == "polygon" {
				path.set("fill-rule", "evenodd")
			}
		case rough.FillSketch:
			path.set("stroke", o.Fill).num("stroke-width", o.FillStrokeWidth()).set("fill", "none")
		}
		g.add(path)
	}
	return g
}

const (
	stickyShadowOpacity     = 0.16
	stickyEdgeShadowOpacity = 0.08
	stickyEdgeShadowWidth   = 1
	stickyFooterFont        = "Helvetica, Arial, sans-serif"
	stickyFooterSize        = 12
)

func (r *renderer) stickyNote(to *node, e *element.Element, p placed) {
	path := func(shadow bool, fill string) *node {
		start, steps := e.StickyOutline(shadow)
		var d strings.Builder
		d.WriteString("M " + num(start[0]) + " " + num(start[1]))
		for _, s := range steps {
			if s.Curved {
				d.WriteString(" Q " + num(s.Control[0]) + " " + num(s.Control[1]) + " ")
			} else {
				d.WriteString(" L ")
			}
			d.WriteString(num(s.Point[0]) + " " + num(s.Point[1]))
		}
		return tag("path").set("d", d.String()+" Z").set("fill", fill)
	}
	group := tag("g").set("transform", p.transform())
	if p.opacity != 1 {
		group.num("opacity", p.opacity)
	}
	clipID := "sticky-note-clipPath-" + e.ID
	to.add(tag("clipPath").set("id", clipID).set("clipPathUnits", "userSpaceOnUse").
		add(path(false, "#000").set("stroke", "none")))
	group.add(
		path(true, "#000").num("fill-opacity", stickyShadowOpacity).set("stroke", "none"),
		path(false, color.Themed(e.BackgroundColor, r.look.Dark)).set("stroke", "none"),
		path(false, "none").set("stroke", "#000").
			num("stroke-opacity", stickyEdgeShadowOpacity).
			num("stroke-width", stickyEdgeShadowWidth).
			set("clip-path", "url(#"+clipID+")"),
	)
	if footer, ok := e.StickyFooter(r.options.Now); ok {
		group.add(tag("text").
			num("x", footer.At[0]).num("y", footer.At[1]).
			set("font-family", stickyFooterFont).
			set("font-size", num(stickyFooterSize)+"px").
			set("text-anchor", "end").set("direction", "ltr").
			set("fill", color.Themed(e.StrokeColor, r.look.Dark)).
			set("fill-opacity", "1").
			add(textNode(footer.Text)))
	}
	to.add(r.clipped(e, group)...)
}

// webPage draws the box of a web page with its address, as a link.
func (r *renderer) webPage(to *node, e *element.Element, p placed) error {
	p.opacity = e.Opacity / 100
	box, err := r.sketch(e, p)
	if err != nil {
		return err
	}
	to.add(box)

	caption, address := "IFrame element", ""
	if e.Link != nil {
		address = *e.Link
	}
	if e.Type == element.Embeddable {
		caption = address
		if address == "" {
			caption = "Empty Web-Embed"
		}
	}
	length := float64(len(utf16.Encode([]rune(caption))))
	f := font.Font{Family: font.Helvetica, Size: max(min(e.Width/2, e.Width/length), e.Width/30)}
	caption = text.Wrap(r.measurer, caption, f, e.Width-20)
	if f.Size == 0 {
		f.Size = defaultFontSize
	}
	label := &element.Element{
		Type: element.Text, Angle: e.Angle, Opacity: 100, StrokeColor: e.StrokeColor,
		Text:     caption,
		FontSize: f.Size, FontFamily: f.Family, LineHeight: f.Family.LineHeight(), TextAlign: "center",
	}
	if e.StrokeColor == "transparent" {
		label.StrokeColor = "black"
	}
	label.Width, label.Height = text.Size(r.measurer, label.Text, f, label.LineHeight)
	label.X = e.X + e.Width/2 - label.Width/2
	label.Y = e.Y + e.Height/2 - label.Height/2
	at := r.place(label)
	// the original adds up the positions in this order
	at.at = geom.Point{label.X + (e.X + r.x) - e.X, label.Y + (e.Y + r.y) - e.Y}
	to.add(r.text(label, at))

	to.add(tag("g").
		set("stroke-linecap", "round").
		set("transform", p.transform()).
		add(tag("a").
			set("href", link.Normalize(address)).
			set("target", "_blank").
			set("rel", "noopener noreferrer").
			set("style", "border-radius: "+cssNumber(e.CornerRadius(min(e.Width, e.Height)))+"px;")))
	return nil
}

// cssNumber writes a number the way browsers write computed styles.
func cssNumber(x float64) string {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(x, 'g', 6, 64), 64)
	if err != nil {
		return "0"
	}
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

func (r *renderer) linear(to *node, e *element.Element, p placed) error {
	shape, err := e.Shape(r.look)
	if err != nil {
		return err
	}
	mask, group := tag("mask"), tag("g")
	if label := r.elements.BoundText(e); label != nil {
		width, height := e.Width+100+p.at[0], e.Height+100+p.at[1]
		at := r.elements.LabelPosition(e, label)
		mask.set("id", "mask-"+e.ID).
			set("maskUnits", "userSpaceOnUse").
			set("x", "0").set("y", "0").num("width", width).num("height", height).
			add(
				tag("rect").set("x", "0").set("y", "0").set("fill", "#fff").num("width", width).num("height", height),
				tag("rect").
					num("x", p.at[0]+at[0]-e.X-labelPadding).
					num("y", p.at[1]+at[1]-e.Y-labelPadding).
					set("fill", "#000").
					num("width", label.Width+labelPadding*2).
					num("height", label.Height+labelPadding*2).
					set("opacity", "1"),
			)
		group.set("mask", "url(#mask-"+e.ID+")")
	}
	group.set("stroke-linecap", "round")
	filled := e.Type == element.Line && e.BackgroundColor != "transparent" && element.IsLoop(e.Points, 1)
	for _, d := range shape.Drawables {
		n := p.fade(sketched(d)).set("transform", p.transform())
		if filled {
			n.set("fill-rule", "evenodd")
		}
		group.add(n)
	}
	to.add(r.clipped(e, group, mask)...)
	return nil
}

func (r *renderer) freeDraw(to *node, e *element.Element, p placed) error {
	shape, err := e.Shape(r.look)
	if err != nil {
		return err
	}
	g := tag("g")
	for _, d := range shape.Drawables {
		g.add(sketched(d).children...)
	}
	g.add(tag("path").set("fill", color.Themed(e.StrokeColor, r.look.Dark)).set("d", shape.Stroke))
	p.fade(g).set("transform", p.transform()).set("stroke", "none")
	to.add(r.clipped(e, g)...)
	return nil
}

// hash is djb2 over UTF-16 units.
func hash(s string) uint32 {
	h := uint32(5381)
	for _, unit := range utf16.Encode([]rune(s)) {
		h = h*33 + uint32(unit)
	}
	return h
}

func (r *renderer) image(to *node, e *element.Element, p placed) {
	if e.FileID == nil || *e.FileID == "" {
		return
	}
	file, ok := r.files[*e.FileID]
	if !ok {
		return // still loading when the drawing was saved
	}
	full, tall := e.UncroppedSize()
	id := "image-" + file.ID
	var crop geom.Point
	if e.Crop != nil {
		id = "image-crop-" + file.ID + "-" + strconv.FormatUint(uint64(hash(num(full)+"x"+num(tall))), 10)
		crop = geom.Point{e.Crop.X / (e.Crop.NaturalWidth / full), e.Crop.Y / (e.Crop.NaturalHeight / tall)}
	}
	if r.options.CopyImages {
		id = "image-" + e.ID
	}
	if !r.images[id] {
		r.images[id] = true
		picture := tag("image").set("href", file.DataURL).set("preserveAspectRatio", "none")
		if e.Crop != nil || r.options.CopyImages {
			picture.num("width", full).num("height", tall)
		} else {
			picture.set("width", "100%").set("height", "100%")
		}
		in := to
		if to == r.out {
			in = r.defs
		}
		in.children = append([]*node{tag("symbol").set("id", id).add(picture)}, in.children...)
	}

	width, height := jsnum.Round(e.Width), jsnum.Round(e.Height)
	center := geom.Point{p.center[0] + crop[0], p.center[1] + crop[1]}
	use := tag("use").set("href", "#"+id).
		num("width", width+crop[0]).num("height", height+crop[1]).num("opacity", p.opacity)
	if e.Scale != [2]float64{1, 1} {
		use.set("transform", "translate("+num(center[0])+" "+num(center[1])+") scale("+
			num(e.Scale[0])+" "+num(e.Scale[1])+") translate("+num(-center[0])+" "+num(-center[1])+")")
	}
	g := tag("g")
	if r.look.Dark && file.MimeType == "image/svg+xml" {
		g.set("filter", "invert(93%) hue-rotate(180deg)")
	}
	if e.Crop != nil {
		maskID := "mask-image-crop-" + e.ID
		to.add(tag("mask").set("id", maskID).set("fill", "#fff").add(tag("rect").
			num("x", crop[0]).num("y", crop[1]).num("width", width).num("height", height)))
		g.set("mask", "url(#"+maskID+")")
	}
	g.add(use).set("transform",
		"translate("+num(p.at[0]-crop[0])+" "+num(p.at[1]-crop[1])+") "+p.rotate(center))
	if e.Roundness != nil {
		clipID := "image-clipPath-" + e.ID
		radius := e.CornerRadius(min(e.Width, e.Height))
		to.add(tag("clipPath").set("id", clipID).set("clipPathUnits", "userSpaceOnUse").add(tag("rect").
			num("x", crop[0]).num("y", crop[1]).num("width", e.Width).num("height", e.Height).
			num("rx", radius).num("ry", radius)))
		g.set("clip-path", "url(#"+clipID+")")
	}
	to.add(r.clipped(e, g)...)
}

func (r *renderer) text(e *element.Element, p placed) *node {
	lineHeight := e.FontSize * e.LineHeight
	baseline := e.FontFamily.Baseline(e.FontSize, lineHeight)
	direction, anchor, x := "ltr", "start", 0.0
	if text.IsRTL(e.Text) {
		direction, anchor = "rtl", "end"
	}
	switch e.TextAlign {
	case "center":
		anchor, x = "middle", e.Width/2
	case "right":
		anchor, x = "end", e.Width
	}
	g := p.fade(tag("g")).set("transform", p.transform())
	i := 0
	for line := range strings.SplitSeq(text.NormalizeLines(e.Text), "\n") {
		g.add(tag("text").
			num("x", x).
			num("y", float64(float64(i)*lineHeight)+baseline).
			set("font-family", e.FontFamily.CSS()).
			set("font-size", num(e.FontSize)+"px").
			set("fill", color.Themed(e.StrokeColor, r.look.Dark)).
			set("text-anchor", anchor).
			set("style", "white-space: pre;").
			set("direction", direction).
			set("dominant-baseline", "alphabetic").
			add(textNode(line)))
		i++
	}
	return g
}
