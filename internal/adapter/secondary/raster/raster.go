// Package raster draws the SVG images of package export as pixels, in Go alone:
// it needs no window, browser or graphics card. It knows what export writes,
// not all of SVG.
package raster

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	imagecolor "image/color"
	_ "image/gif" // for pictures in drawings
	_ "image/jpeg"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
	_ "golang.org/x/image/webp"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	// maxPicture is how many pixels a picture in a drawing may have. It takes
	// four bytes for each.
	maxPicture = 64_000_000
	// firstSymbol is where characters start that the fonts may not have.
	firstSymbol = 0x2000
)

// Rasterizer implements port.Rasterizer.
type Rasterizer struct {
	fonts  port.Typesetter
	stripe int // how many pixels are drawn at once
}

var _ port.Rasterizer = (*Rasterizer)(nil)

// New returns a rasterizer that writes with the fonts.
func New(fonts port.Typesetter) *Rasterizer { return &Rasterizer{fonts: fonts, stripe: stripePixels} }

// node is a tag of the SVG.
type node struct {
	tag      string
	attrs    map[string]string
	text     string
	children []*node
}

func (n *node) num(name string) float64 {
	x, err := strconv.ParseFloat(strings.TrimSuffix(n.attrs[name], "px"), 64)
	if err != nil {
		return 0
	}
	return x
}

func parse(svg string) (*node, map[string]*node, error) {
	ids := map[string]*node{}
	root := &node{}
	open := []*node{root}
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read the SVG: %w", err)
		}
		parent := open[len(open)-1]
		switch t := t.(type) {
		case xml.StartElement:
			n := &node{tag: t.Name.Local, attrs: map[string]string{}}
			for _, a := range t.Attr {
				n.attrs[a.Name.Local] = a.Value
			}
			if id := n.attrs["id"]; id != "" {
				ids[id] = n
			}
			parent.children = append(parent.children, n)
			open = append(open, n)
		case xml.EndElement:
			open = open[:len(open)-1]
		case xml.CharData:
			parent.text += string(t)
		}
	}
	if len(root.children) != 1 || root.children[0].tag != "svg" {
		return nil, nil, errors.New("read the SVG: it isn't one")
	}
	return root.children[0], ids, nil
}

// PNG draws an SVG.
func (r *Rasterizer) PNG(ctx context.Context, svg string, large bool) ([]byte, error) {
	root, ids, err := parse(svg)
	if err != nil {
		return nil, err
	}
	width, height := max(math.Round(root.num("width")), 1), max(math.Round(root.num("height")), 1)
	if possible := max(width, height) <= maxEdge && width*height <= maxPixels; !possible || !large && width*height > largePixels {
		return nil, &port.TooLarge{Width: int(min(width, math.MaxInt32)), Height: int(min(height, math.MaxInt32)), Possible: possible}
	}
	view, _, err := numbers(root.attrs["viewBox"])
	if err != nil || len(view) != 4 || !(view[2] > 0) {
		return nil, errors.New("read the SVG: it has no size")
	}
	scale := root.num("width") / view[2]
	c := canvas{ctx: ctx, fonts: r.fonts, ids: ids, missing: &notes{}, pictures: &album{}}
	out, err := r.encode(ctx, int(width), int(height), func(part *image.RGBA) error {
		c := c
		c.img = part
		return c.children(root, state{to: f64.Aff3{scale, 0, 0, 0, scale, 0}, inherited: map[string]string{}, opacity: 1})
	})
	if err != nil {
		return nil, err
	}
	var all []string
	for _, what := range []string{noFont, noPicture} {
		if c.missing.has(what) {
			all = append(all, what)
		}
	}
	if len(all) > 0 {
		return out, &port.Incomplete{Err: errors.New("it lacks " + strings.Join(all, ", and "))}
	}
	return out, nil
}

// What can be missing from an image.
const (
	noFont    = "emojis or other characters that the fonts of Xdraw don't have, which an SVG shows"
	noPicture = "pictures of a kind that only an SVG can hold"
)

type canvas struct {
	ctx      context.Context
	fonts    port.Typesetter
	ids      map[string]*node
	img      *image.RGBA // the part of the image that is drawn
	missing  *notes
	pictures *album
}

// state is what a tag gets from those around it.
type state struct {
	to        f64.Aff3
	inherited map[string]string
	opacity   float64
	clips     []clip
}

// clip is an area to draw in or, if it is a hole, around.
type clip struct {
	hole bool
	mask *image.Alpha
}

// inherits are the attributes that count for what is inside of a tag.
var inherits = []string{"fill", "stroke", "stroke-width", "stroke-opacity", "fill-opacity", "fill-rule", "stroke-dasharray", "stroke-dashoffset"}

func (c *canvas) children(n *node, s state) error {
	for _, child := range n.children {
		if err := c.ctx.Err(); err != nil {
			return err
		}
		if err := c.draw(child, s); err != nil {
			return err
		}
	}
	return nil
}

func (c *canvas) draw(n *node, s state) error {
	switch n.tag {
	case "defs", "metadata", "clipPath", "mask", "symbol", "style":
		return nil // used by others, or for other programs
	}
	s, err := c.enter(n, s)
	if err != nil {
		return err
	}
	switch n.tag {
	case "g", "a":
		return c.children(n, s)
	case "path", "rect":
		o := &outline{to: s.to}
		if err := o.shape(n); err != nil {
			return err
		}
		c.paint(o, s)
	case "text":
		c.text(n, s)
	case "use":
		c.use(n, s)
	default:
		return fmt.Errorf("draw the SVG: unexpected %q", n.tag)
	}
	return nil
}

// enter adds what a tag has to the state.
func (c *canvas) enter(n *node, s state) (state, error) {
	if t := n.attrs["transform"]; t != "" {
		m, err := turning(t)
		if err != nil {
			return s, err
		}
		s.to = then(m, s.to)
	}
	s.inherited = maps.Clone(s.inherited)
	for _, name := range inherits {
		if v, ok := n.attrs[name]; ok {
			s.inherited[name] = v
		}
	}
	if _, ok := n.attrs["opacity"]; ok {
		s.opacity *= n.num("opacity")
	}
	for _, name := range []string{"clip-path", "mask"} {
		id, ok := strings.CutPrefix(n.attrs[name], "url(#")
		if !ok {
			continue
		}
		area := c.ids[strings.TrimSuffix(id, ")")]
		if area == nil {
			continue // a browser ignores it too
		}
		clips, err := c.area(area, s)
		if err != nil {
			return s, err
		}
		s.clips = append(s.clips[:len(s.clips):len(s.clips)], clips...)
	}
	return s, nil
}

// area is what a clipPath or mask leaves. A black part of a mask is a hole, and
// then the white around it is there for everything.
func (c *canvas) area(n *node, s state) ([]clip, error) {
	var clips []clip
	hasHole := n.tag == "mask" && slices.ContainsFunc(n.children, isHole)
	for _, child := range n.children {
		if hasHole && !isHole(child) {
			continue
		}
		to := s.to
		if t := child.attrs["transform"]; t != "" {
			m, err := turning(t)
			if err != nil {
				return nil, err
			}
			to = then(m, to)
		}
		o := &outline{to: to}
		if err := o.shape(child); err != nil {
			return nil, err
		}
		clips = append(clips, clip{hole: hasHole, mask: c.mask(o.contours)})
	}
	return clips, nil
}

func isHole(n *node) bool { return n.attrs["fill"] == "#000" }

func (c *canvas) mask(contours []contour) *image.Alpha {
	bounds := box(contours).Intersect(c.img.Bounds())
	mask := image.NewAlpha(bounds)
	coverage(contours, false, bounds, func(y, left int, covered []float32) {
		i := mask.PixOffset(left, y)
		for k, v := range covered {
			mask.Pix[i+k] = uint8(min(v, 1)*255 + 0.5)
		}
	})
	return mask
}

func box(contours []contour) image.Rectangle {
	const far = 1 << 30
	x1, y1, x2, y2 := float64(far), float64(far), float64(-far), float64(-far)
	for _, c := range contours {
		for _, p := range c.points {
			x1, y1, x2, y2 = min(x1, p.x), min(y1, p.y), max(x2, p.x), max(y2, p.y)
		}
	}
	if !(x1 <= x2 && y1 <= y2) {
		return image.Rectangle{}
	}
	return image.Rect(int(math.Floor(max(x1, -far))), int(math.Floor(max(y1, -far))), int(math.Ceil(min(x2, far))), int(math.Ceil(min(y2, far))))
}

// left is how much of a pixel the clips leave, from 0 to 1.
func (s state) left(x, y int) float32 {
	share := float32(1)
	for _, k := range s.clips {
		v := float32(0)
		if (image.Point{X: x, Y: y}).In(k.mask.Rect) {
			v = float32(k.mask.Pix[k.mask.PixOffset(x, y)]) / 255
		}
		if k.hole {
			v = 1 - v
		}
		share *= v
	}
	return share
}

func (o *outline) shape(n *node) error {
	switch n.tag {
	case "rect":
		o.rect(n.num("x"), n.num("y"), n.num("width"), n.num("height"), n.num("rx"))
		return nil
	case "path":
		return o.draw(n.attrs["d"])
	}
	return fmt.Errorf("draw the SVG: unexpected %q", n.tag)
}

func share(s string) float64 {
	x, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 1
	}
	return min(max(x, 0), 1)
}

// paint fills an outline, and draws along it.
func (c *canvas) paint(o *outline, s state) {
	fill, there := s.inherited["fill"]
	if !there {
		fill = "#000"
	}
	c.fill(o.contours, s.inherited["fill-rule"] == "evenodd", fill, share(s.inherited["fill-opacity"]), s)
	stroke := s.inherited["stroke"]
	if stroke == "" || stroke == "none" {
		return
	}
	scale, width := scaleOf(s.to), 1.0
	if w, err := strconv.ParseFloat(s.inherited["stroke-width"], 64); err == nil {
		width = w
	}
	if !(width > 0) {
		return
	}
	if box(o.contours).Inset(-int(width*scale/2) - 2).Intersect(c.img.Bounds()).Empty() {
		return // it is in another part of the image
	}
	contours := o.contours
	if lengths, _, err := numbers(s.inherited["stroke-dasharray"]); err == nil && len(lengths) > 0 {
		for i := range lengths {
			lengths[i] *= scale
		}
		offset, _, _ := numbers(s.inherited["stroke-dashoffset"])
		offset = append(offset, 0)
		contours = dashed(contours, lengths, offset[0]*scale)
	}
	c.fill(stroked(contours, width*scale), false, stroke, share(s.inherited["stroke-opacity"]), s)
}

func (c *canvas) fill(contours []contour, evenOdd bool, css string, opacity float64, s state) {
	if css == "none" {
		return
	}
	r, g, b, a, ok := color.RGBA(css)
	a *= opacity * s.opacity
	if !ok || !(a > 0) {
		return
	}
	bounds := box(contours).Intersect(c.img.Bounds())
	for _, k := range s.clips {
		if !k.hole {
			bounds = bounds.Intersect(k.mask.Rect)
		}
	}
	if bounds.Empty() {
		return
	}
	from := [4]float32{float32(r), float32(g), float32(b), 255}
	coverage(contours, evenOdd, bounds, func(y, left int, covered []float32) {
		i := c.img.PixOffset(left, y)
		for k, v := range covered {
			v = min(v, 1) * float32(a)
			if v > 0 && len(s.clips) > 0 {
				v *= s.left(left+k, y)
			}
			if v <= 0 {
				continue
			}
			pix := c.img.Pix[i+4*k:][:4]
			for n := range pix {
				pix[n] = uint8(from[n]*v + float32(pix[n])*(1-v) + 0.5)
			}
		}
	})
}

func (c *canvas) text(n *node, s state) {
	line := n.text
	f := font.Font{Family: familyOf(n.attrs["font-family"]), Size: n.num("font-size")}
	x := n.num("x")
	switch n.attrs["text-anchor"] {
	case "middle":
		x -= c.fonts.LineWidth(line, f) / 2
	case "end":
		// from right to left the start is on the right, and that is where 0 is
		// the end
		if n.attrs["direction"] != "rtl" || x != 0 {
			x -= c.fonts.LineWidth(line, f)
		}
	}
	o := &outline{to: then(f64.Aff3{1, 0, x, 0, 1, n.num("y")}, s.to)}
	c.fonts.Draw(line, f, o)
	c.paint(o, s)
	for _, r := range line {
		if r < firstSymbol || strings.TrimSpace(string(r)) == "" || c.missing.has(noFont) {
			continue
		}
		var one outline
		c.fonts.Draw(string(r), f, &one)
		invisible := r >= 0x200b && r <= 0x200f || r >= 0x2028 && r <= 0x202e || r >= 0xfe00 && r <= 0xfe0f
		if len(one.contours) == 0 && !invisible {
			c.missing.add(noFont)
		}
	}
}

// familyOf is the font that a font-family means. Fonts that Xdraw doesn't come
// with are drawn as others with the same width.
func familyOf(css string) font.Family {
	name, _, _ := strings.Cut(css, ",")
	name = strings.Trim(name, `"' `)
	if f := font.Named(name); f.Name() == name {
		return f
	}
	return font.LiberationSans
}

// use draws a picture.
func (c *canvas) use(n *node, s state) {
	symbol := c.ids[strings.TrimPrefix(n.attrs["href"], "#")]
	if symbol == nil || len(symbol.children) != 1 {
		return
	}
	from := symbol.children[0]
	picture := c.pictures.of(from)
	if picture == nil {
		c.missing.add(noPicture)
		return
	}
	w, h := n.num("width"), n.num("height")
	if from.attrs["width"] != "100%" {
		o := &outline{to: s.to}
		o.rect(0, 0, w, h, 0) // it doesn't show what is outside
		s.clips = append(s.clips[:len(s.clips):len(s.clips)], clip{mask: c.mask(o.contours)})
		w, h = from.num("width"), from.num("height")
	}
	size := picture.Bounds()
	if !(w > 0 && h > 0) || size.Empty() {
		return
	}
	bounds := c.img.Bounds()
	for _, k := range s.clips {
		if !k.hole {
			bounds = bounds.Intersect(k.mask.Rect)
		}
	}
	mask := image.NewAlpha(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			mask.SetAlpha(x, y, imagecolor.Alpha{A: uint8(s.left(x, y)*float32(s.opacity)*255 + 0.5)})
		}
	}
	to := then(f64.Aff3{w / float64(size.Dx()), 0, 0, 0, h / float64(size.Dy()), 0}, s.to)
	draw.BiLinear.Transform(c.img, to, picture, size, draw.Over, &draw.Options{DstMask: mask})
}

// decode reads the picture in a data URL. It returns nil if it can't.
func decode(url string) image.Image {
	_, encoded, ok := strings.Cut(url, ";base64,")
	if !ok {
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil
	}
	size, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || size.Width <= 0 || size.Height <= 0 || size.Width > maxPicture/size.Height {
		return nil
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return picture
}

func rotation(degrees float64, around point) f64.Aff3 {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return f64.Aff3{cos, -sin, around.x - cos*around.x + sin*around.y, sin, cos, around.y - sin*around.x - cos*around.y}
}
