package ui

import (
	"bytes"
	"encoding/base64"
	"image"
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	frameRadius   = 8
	frameNameSize = 14
	labelPadding  = 5

	stickyShadow, stickyEdge = 0.16, 0.08
	stickyFooterSize         = 12
)

// stroke is a path to fill, or to draw along if it has a width.
type stroke struct {
	path  *ui.Path
	width float32
	color string
}

// painter draws elements on a canvas. It keeps the paths of elements, which
// don't change, for as long as they are drawn.
type painter struct {
	fonts   port.Typesetter
	paths   map[*element.Element][]stroke
	images  map[string]*picture // by file
	now     time.Time
	p       *ui.Painter
	m       element.Map
	files   map[string]drawing.File
	zoom    float64
	visible element.Bounds
	dark    bool // the colors are converted, also those in paths
}

func newPainter(fonts port.Typesetter, now time.Time) *painter {
	return &painter{fonts: fonts, now: now, paths: map[*element.Element][]stroke{}, images: map[string]*picture{}}
}

// elements draws a drawing. The painter's plane is the canvas.
func (d *painter) elements(p *ui.Painter, elements []*element.Element, files map[string]drawing.File, zoom float64, visible element.Bounds, faded func(*element.Element) float64) {
	d.p, d.m, d.files, d.zoom, d.visible = p, element.NewMap(elements), files, zoom, visible
	if dark := p.Theme().Dark; dark != d.dark {
		d.dark = dark
		clear(d.paths)
	}
	used := make(map[*element.Element][]stroke, len(elements))
	for _, el := range elements {
		if paths, ok := d.paths[el]; ok {
			used[el] = paths
		}
	}
	d.paths = used
	d.keepImages(elements)
	for _, el := range elements {
		if el.Type == element.Text && d.m.Container(el) != nil {
			continue // drawn with what it belongs to
		}
		draw := func() {
			opacity := faded(el)
			d.element(el, opacity)
			if label := d.m.BoundText(el); label != nil {
				d.element(label, opacity)
			}
		}
		if frame := d.m.ContainingFrame(el); frame != nil && d.m.IsFrameClippable(el) {
			d.p.Clip(rect(frame.X, frame.Y, frame.Width, frame.Height), frameRadius, draw)
			continue
		}
		draw()
	}
}

func rect(x, y, w, h float64) ui.Rect {
	return ui.Rect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)}
}

// paint returns a CSS color.
func paint(css string, opacity float64) s.Color {
	r, g, b, a, ok := color.RGBA(css)
	if !ok {
		return s.RGBA(0, 0, 0, 0)
	}
	return s.RGBA(r, g, b, float32(a*opacity))
}

// themed converts a color of the drawing for the dark theme.
func (d *painter) themed(css string) string { return color.Themed(css, d.dark) }

func (d *painter) element(el *element.Element, opacity float64) {
	if b := d.m.VisibleBounds(el); el.Type != element.Frame && (b[0] > d.visible[2] || b[2] < d.visible[0] || b[1] > d.visible[3] || b[3] < d.visible[1]) {
		return
	}
	opacity *= el.Opacity / 100
	if frame := d.m.ContainingFrame(el); frame != nil {
		opacity *= frame.Opacity / 100
	}
	at := geom.Point{el.X, el.Y}
	center := d.m.Center(el)
	angle := el.Angle
	if c := d.m.Container(el); el.Type == element.Text && c != nil && c.Type == element.Arrow {
		at = d.m.LabelPosition(c, el)
		center, angle = geom.Point{at[0] + el.Width/2, at[1] + el.Height/2}, 0
	}
	place := ui.Translation(float32(at[0]), float32(at[1]))
	if angle != 0 {
		turn := ui.Rotation(float32(angle*180/math.Pi)).Around(float32(center[0]-at[0]), float32(center[1]-at[1]))
		place = turn.Then(place)
	}
	d.p.Transform(place, func() {
		switch el.Type {
		case element.Image:
			d.image(el, opacity)
		case element.Frame, element.MagicFrame:
			d.frame(el)
		case element.StickyNote:
			d.sticky(el, opacity)
		default:
			d.strokes(el, opacity)
		}
	})
}

func (d *painter) strokes(el *element.Element, opacity float64) {
	paths, ok := d.paths[el]
	if !ok {
		paths = d.outline(el)
		d.paths[el] = paths
	}
	draw := func() {
		for _, k := range paths {
			c := paint(k.color, opacity)
			if k.width > 0 {
				d.p.StrokePath(k.path, k.width, c)
			} else {
				d.p.FillPath(k.path, c)
			}
		}
	}
	label := d.m.BoundText(el)
	if el.Type != element.Arrow || label == nil {
		draw()
		return
	}
	// the label has a gap in the line
	at := d.m.LabelPosition(el, label)
	b := d.m.Box(el)
	const far = 1000
	hole := new(ui.Path).FillRule(ui.EvenOdd)
	box(hole, b[0]-el.X-far, b[1]-el.Y-far, b[2]-el.X+far, b[3]-el.Y+far)
	box(hole, at[0]-el.X-labelPadding, at[1]-el.Y-labelPadding, at[0]-el.X+label.Width+labelPadding, at[1]-el.Y+label.Height+labelPadding)
	d.p.ClipPath(hole, draw)
}

func box(p *ui.Path, x1, y1, x2, y2 float64) {
	p.MoveTo(float32(x1), float32(y1)).LineTo(float32(x2), float32(y1)).
		LineTo(float32(x2), float32(y2)).LineTo(float32(x1), float32(y2)).Close()
}

// outline turns the sketch of an element into paths.
func (d *painter) outline(el *element.Element) []stroke {
	if el.Type == element.Text {
		return d.letters(el)
	}
	look := element.DefaultLook()
	look.Dark = d.dark
	shape, err := el.Shape(look)
	if err != nil {
		return nil // an element with numbers that can't be drawn, as in the exports
	}
	var out []stroke
	for _, sketch := range shape.Drawables {
		out = append(out, sketched(sketch, el)...)
	}
	if shape.Stroke != "" {
		if path, err := ui.ParsePath(shape.Stroke); err == nil {
			out = append(out, stroke{path: path, color: d.themed(el.StrokeColor)})
		}
	}
	return out
}

func sketched(sketch rough.Drawable, el *element.Element) []stroke {
	var out []stroke
	o := sketch.Options
	for _, set := range sketch.Sets {
		k := stroke{path: pathOf(set.Ops)}
		switch set.Kind {
		case rough.Path:
			k.width, k.color = float32(o.StrokeWidth), o.Stroke
			if len(o.StrokeLineDash) > 0 {
				lengths := make([]float32, len(o.StrokeLineDash))
				for i, l := range o.StrokeLineDash {
					lengths[i] = float32(l)
				}
				k.path.Dash(float32(o.StrokeLineDashOffset), lengths...)
			}
		case rough.FillPath:
			k.color = o.Fill
			if sketch.Shape == "curve" || sketch.Shape == "polygon" || el.IsLinear() {
				k.path.FillRule(ui.EvenOdd)
			}
		case rough.FillSketch:
			k.width, k.color = float32(o.FillStrokeWidth()), o.Fill
		}
		if k.color != "" && k.color != "none" && !color.IsTransparent(k.color) {
			out = append(out, k)
		}
	}
	return out
}

func pathOf(ops []rough.Op) *ui.Path {
	p := new(ui.Path)
	for _, o := range ops {
		if slices.ContainsFunc(o.Data[:], func(x float64) bool { return !geom.IsFinite(x) }) {
			continue // the head of an arrow without a length; a browser skips it too
		}
		v := make([]float32, len(o.Data))
		for i, x := range o.Data {
			v[i] = float32(x)
		}
		switch o.Kind {
		case rough.Move:
			p.MoveTo(v[0], v[1])
		case rough.LineTo:
			p.LineTo(v[0], v[1])
		case rough.CurveTo:
			p.CubeTo(v[0], v[1], v[2], v[3], v[4], v[5])
		}
	}
	return p
}

// pen draws letters into a path.
type pen struct {
	path *ui.Path
	x, y float64
}

func (p pen) MoveTo(x, y float64) { p.path.MoveTo(float32(p.x+x), float32(p.y+y)) }
func (p pen) LineTo(x, y float64) { p.path.LineTo(float32(p.x+x), float32(p.y+y)) }
func (p pen) QuadTo(cx, cy, x, y float64) {
	p.path.QuadTo(float32(p.x+cx), float32(p.y+cy), float32(p.x+x), float32(p.y+y))
}

func (p pen) CubeTo(ax, ay, bx, by, x, y float64) {
	p.path.CubeTo(float32(p.x+ax), float32(p.y+ay), float32(p.x+bx), float32(p.y+by), float32(p.x+x), float32(p.y+y))
}

func (d *painter) letters(el *element.Element) []stroke {
	path, f := new(ui.Path), font.Font{Family: el.FontFamily, Size: el.FontSize}
	height := el.FontSize * el.LineHeight
	baseline := el.FontFamily.Baseline(el.FontSize, height)
	i := 0
	for line := range strings.SplitSeq(text.NormalizeLines(el.Text), "\n") {
		x := 0.0
		if align := el.TextAlign; align == "center" || align == "right" || text.IsRTL(el.Text) {
			x = el.Width - d.fonts.LineWidth(line, f)
			if align == "center" {
				x /= 2
			}
		}
		d.fonts.Draw(line, f, pen{path: path, x: x, y: float64(i)*height + baseline})
		i++
	}
	return []stroke{{path: path, color: d.themed(el.StrokeColor)}}
}

func (d *painter) sticky(el *element.Element, opacity float64) {
	outline := func(shadow bool) *ui.Path {
		start, steps := el.StickyOutline(shadow)
		p := new(ui.Path).MoveTo(float32(start[0]), float32(start[1]))
		for _, step := range steps {
			if step.Curved {
				p.QuadTo(float32(step.Control[0]), float32(step.Control[1]), float32(step.Point[0]), float32(step.Point[1]))
			} else {
				p.LineTo(float32(step.Point[0]), float32(step.Point[1]))
			}
		}
		return p.Close()
	}
	note := outline(false)
	d.p.FillPath(outline(true), paint("#000", stickyShadow*opacity))
	d.p.FillPath(note, paint(d.themed(el.BackgroundColor), opacity))
	d.p.ClipPath(note, func() { d.p.StrokePath(note, 1, paint("#000", stickyEdge*opacity)) })
	if footer, ok := el.StickyFooter(d.now); ok {
		f := font.Font{Family: font.LiberationSans, Size: stickyFooterSize}
		path := new(ui.Path)
		d.fonts.Draw(footer.Text, f, pen{path: path, x: footer.At[0] - d.fonts.LineWidth(footer.Text, f), y: footer.At[1]})
		d.p.FillPath(path, paint(d.themed(el.StrokeColor), opacity))
	}
}

func (d *painter) frame(el *element.Element) {
	width := 2 / d.zoom
	d.p.Border(rect(0, 0, el.Width, el.Height), frameColor, float32(width), float32(frameRadius))
	size := frameNameSize / d.zoom
	path := new(ui.Path)
	d.fonts.Draw(el.FrameTitle(), font.Font{Family: font.Assistant, Size: size}, pen{path: path, y: -3/d.zoom - size*0.35})
	d.p.FillPath(path, frameNameColor)
}

func (d *painter) image(el *element.Element, opacity float64) {
	if el.FileID == nil {
		return
	}
	kept, ok := d.images[*el.FileID]
	if !ok {
		kept = &picture{}
		if file, there := d.files[*el.FileID]; there {
			kept = decode(file.DataURL)
		}
		d.images[*el.FileID] = kept
	}
	kept.shown = true
	bitmap := kept.bitmap
	if bitmap == nil {
		d.p.Fill(rect(0, 0, el.Width, el.Height), missingPicture.Alpha(float32(opacity)), 0) // as while it loads
		return
	}
	w, h := bitmap.Size()
	from := ui.Rect{W: float32(w), H: float32(h)}
	if c := el.Crop; c != nil && c.NaturalWidth > 0 && c.NaturalHeight > 0 {
		sx, sy := float64(w)/c.NaturalWidth, float64(h)/c.NaturalHeight
		from = rect(c.X*sx, c.Y*sy, c.Width*sx, c.Height*sy)
	}
	draw := func() {
		d.p.ImageRegion(bitmap, from, rect(0, 0, el.Width, el.Height), ui.ImageOptions{
			FlipX: el.Scale[0] < 0, FlipY: el.Scale[1] < 0, Tint: s.RGBA(255, 255, 255, float32(opacity)),
		})
	}
	if el.Roundness == nil {
		draw()
		return
	}
	d.p.Clip(rect(0, 0, el.Width, el.Height), float32(el.CornerRadius(min(el.Width, el.Height))), draw)
}

// maxPicture is how large the longer side of a decoded picture may be.
const maxPicture = 4096

// largePicture is how many pixels one has whose memory is worth the time to
// decode it again: 4 MB of them.
const largePicture = 1 << 20

// picture is the image of a file.
type picture struct {
	bitmap *ui.Bitmap // nil if it can't be read
	shown  bool       // it was drawn
	frees  bool       // only the graphics card needs its pixels then
}

// keepImages lets go of the images that no element shows any more, and of the
// pixels of large ones, which the graphics card has once they were drawn.
func (d *painter) keepImages(elements []*element.Element) {
	used := make(map[string]*picture, len(d.images))
	for _, el := range elements {
		if el.FileID == nil {
			continue
		}
		if kept, ok := d.images[*el.FileID]; ok {
			used[*el.FileID] = kept
		}
	}
	d.images = used
	for _, kept := range used {
		if kept.shown && kept.frees {
			kept.frees = false
			kept.bitmap.ReleasePixels()
		}
	}
}

func decode(dataURL string) *picture {
	_, encoded, ok := strings.Cut(dataURL, ";base64,")
	if !ok {
		return &picture{}
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return &picture{}
	}
	// only a bitmap that isn't scaled can make its pixels again
	size, _, err := image.DecodeConfig(bytes.NewReader(data))
	frees := err == nil && size.Width*size.Height >= largePicture && max(size.Width, size.Height) <= maxPicture
	var bitmap *ui.Bitmap
	if frees {
		bitmap, err = ui.DecodeBitmap(data)
	} else {
		bitmap, err = ui.DecodeBitmapScaled(data, maxPicture)
	}
	if err != nil {
		return &picture{}
	}
	return &picture{bitmap: bitmap, frees: frees}
}
