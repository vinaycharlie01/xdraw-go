package drawing

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/color"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/link"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/text"
)

const (
	defaultStroke     = "#1e1e1e"
	defaultFontSize   = 20
	defaultStreamline = 0.5

	stickyBackground = "#ffdf6b"
	stickySize       = 250
	stickyMinSize    = 75

	// maxLinear is where a line or an arrow counts as broken.
	maxLinear = 75_000
	// invisibleSize is how close the ends of an arrow nobody can see are.
	invisibleSize = 0.1
	// samePoint is how close equal points are.
	samePoint = 10e-5
)

// restore builds an element from a file, or returns nil if its type is
// unknown.
func restore(f fields) *element.Element {
	kind, _ := f.text("type")
	e := base(f, element.Type(kind))
	switch e.Type {
	case element.Rect, element.Diamond, element.Iframe, element.Embeddable:
	case element.Ellipse:
		e.Arc = normalizeArc(optional[element.Arc](f, "arc"))
	case element.StickyNote:
		restoreSticky(f, e)
	case element.Text:
		restoreText(f, e)
	case element.FreeDraw:
		restoreFreeDraw(f, e)
	case element.Image:
		e.Status = f.textOr("status", "pending")
		e.FileID = optional[string](f, "fileId")
		if !f.into("scale", &e.Scale) || f.null("scale") {
			e.Scale = [2]float64{1, 1}
		}
		e.Crop = optional[element.Crop](f, "crop")
	case element.Line, element.Arrow, "draw":
		restoreLinear(f, e)
	case element.Frame, element.MagicFrame:
		e.Name = optional[string](f, "name")
	default:
		return nil
	}
	return e
}

// base restores what every element has.
func base(f fields, kind element.Type) *element.Element {
	e := &element.Element{
		ID:              f.textOr("id", ""),
		Type:            kind,
		X:               f.numberOr("x", 0),
		Y:               f.numberOr("y", 0),
		Width:           f.numberOr("width", 0),
		Height:          f.numberOr("height", 0),
		Angle:           f.numberOr("angle", 0),
		StrokeColor:     f.textOr("strokeColor", defaultStroke),
		BackgroundColor: f.textOr("backgroundColor", "transparent"),
		FillStyle:       f.textOr("fillStyle", "solid"),
		StrokeWidth:     f.nonzeroOr("strokeWidth", 2),
		StrokeStyle:     f.textOr("strokeStyle", element.StrokeSolid),
		Roughness:       f.numberOr("roughness", element.Artist),
		Opacity:         f.numberOr("opacity", 100),
		FrameID:         optional[string](f, "frameId"),
		Index:           optional[string](f, "index"),
		Roundness:       optional[element.Roundness](f, "roundness"),
		Seed:            f.numberOr("seed", 1),
		Version:         f.nonzeroOr("version", 1),
		VersionNonce:    f.numberOr("versionNonce", 0),
		IsDeleted:       f.yes("isDeleted"),
		Updated:         f.numberOr("updated", 0),
		Created:         optional[float64](f, "created"),
		Locked:          f.yes("locked"),
		CustomData:      f["customData"],
	}
	f.into("groupIds", &e.GroupIDs)
	if sharpness, _ := f.text("strokeSharpness"); e.Roundness == nil && sharpness == "round" {
		e.Roundness = &element.Roundness{Type: element.RoundProportional}
		switch kind {
		case element.Rect, element.Embeddable, element.Iframe, element.Image:
			e.Roundness.Type = element.RoundLegacy
		default: // lines and diamonds had one kind of roundness only
		}
	}
	var arrows []string
	if f.into("boundElementIds", &arrows) && arrows != nil {
		for _, id := range arrows {
			e.BoundElements = append(e.BoundElements, element.BoundElement{ID: id, Type: element.Arrow})
		}
	} else {
		f.into("boundElements", &e.BoundElements)
	}
	if address, _ := f.text("link"); address != "" {
		address = link.Normalize(address)
		e.Link = &address
	}
	if e.Width < 0 {
		e.X, e.Width = e.X+e.Width, -e.Width
	}
	if e.Height < 0 {
		e.Y, e.Height = e.Y+e.Height, -e.Height
	}
	return e
}

// invisible reports whether there is nothing to see of an element, judged by
// what is in the file.
func invisible(f fields) bool {
	kind, _ := f.text("type")
	switch element.Type(kind) {
	case element.Line, element.Arrow, element.FreeDraw:
		var points []geom.Point
		f.into("points", &points)
		return len(points) < 2 ||
			len(points) == 2 && element.Type(kind) == element.Arrow && near(points[0], points[1], invisibleSize)
	default:
		width, hasWidth := f.number("width")
		height, hasHeight := f.number("height")
		return hasWidth && hasHeight && width == 0 && height == 0
	}
}

func near(a, b geom.Point, tolerance float64) bool {
	return math.Abs(a[0]-b[0]) < tolerance && math.Abs(a[1]-b[1]) < tolerance
}

// normalizeArc brings an arc's start within a turn. It is nil for a whole
// ellipse and for an arc that makes no sense.
func normalizeArc(a *element.Arc) *element.Arc {
	const tolerance = 1e-6
	turn, topmost := math.Pi*2, math.Pi*3/2
	if a == nil || !(a.Sweep > 0) {
		return nil
	}
	start := math.Mod(math.Mod(a.Start, turn)+turn, turn)
	if a.Sweep < turn-tolerance {
		return &element.Arc{Start: start, Sweep: a.Sweep}
	}
	if math.Abs(start-topmost) < tolerance {
		return nil
	}
	return &element.Arc{Start: start, Sweep: turn}
}

func restoreSticky(f fields, e *element.Element) {
	if color.IsTransparent(e.BackgroundColor) {
		e.BackgroundColor = stickyBackground
	}
	if color.IsTransparent(e.StrokeColor) {
		e.StrokeColor = defaultStroke
	}
	e.FillStyle = "solid"
	height := f.numberOr("baseHeight", f.numberOr("maxHeight", f.numberOr("height", 0)))
	if height == 0 {
		height = e.Height
	}
	if height == 0 {
		height = stickySize
	}
	e.BaseHeight = max(height, stickyMinSize)
	e.Width = max(e.Width, stickyMinSize)
	e.Height = max(e.Height, e.BaseHeight)
}

func restoreText(f fields, e *element.Element) {
	e.FontSize = f.numberOr("fontSize", defaultFontSize)
	e.FontFamily = font.Default
	if !f.null("fontFamily") {
		f.into("fontFamily", &e.FontFamily)
	}
	if legacy, ok := f.text("font"); ok {
		size, family, _ := strings.Cut(legacy, " ")
		family, _, _ = strings.Cut(family, " ")
		e.FontFamily = font.Named(family)
		e.FontSize = defaultFontSize
		if px, err := strconv.ParseFloat(strings.TrimSuffix(size, "px"), 64); err == nil {
			e.FontSize = px
		}
	}
	e.Text, _ = f.text("text")
	if e.LineHeight, _ = f.number("lineHeight"); e.LineHeight == 0 {
		if height, _ := f.number("height"); height != 0 {
			e.LineHeight = text.DetectLineHeight(e.Text, height, e.FontSize)
		}
		if !(e.LineHeight > 0) || math.IsInf(e.LineHeight, 0) {
			e.LineHeight = e.FontFamily.LineHeight()
		}
	}
	e.TextAlign = f.textOr("textAlign", "left")
	e.VerticalAlign = f.textOr("verticalAlign", "top")
	e.ContainerID = optional[string](f, "containerId")
	e.OriginalText = f.textOr("originalText", e.Text)
	e.AutoResize = f.null("autoResize") || f.yes("autoResize")
	if at, ok := f.number("labelPosition"); ok {
		at = geom.Clamp(at, 0, 1)
		e.LabelPosition = &at
	}
	if size, ok := f.number("baseFontSize"); ok {
		size = geom.Clamp(size, 1, 512)
		e.BaseFontSize = &size
	}
	if e.Text == "" {
		e.IsDeleted = true
	}
}

// points returns the valid points of a line, and which ones they were.
func points(f fields) (valid []geom.Point, at []int) {
	var all []json.RawMessage
	f.into("points", &all)
	for i, raw := range all {
		var p []*float64
		if json.Unmarshal(raw, &p) == nil && len(p) == 2 && p[0] != nil && p[1] != nil {
			valid, at = append(valid, geom.Point{*p[0], *p[1]}), append(at, i)
		}
	}
	return valid, at
}

func restoreFreeDraw(f fields, e *element.Element) {
	var pressures []json.RawMessage
	f.into("pressures", &pressures)
	var at []int
	e.Points, at = points(f)
	for _, i := range at {
		if i >= len(pressures) {
			break
		}
		pressure := 0.5
		if string(pressures[i]) != "null" {
			_ = json.Unmarshal(pressures[i], &pressure) // 0.5 if it isn't a number
		}
		e.Pressures = append(e.Pressures, pressure)
	}
	if _, ok := f["simulatePressure"]; ok {
		simulate := f.yes("simulatePressure")
		e.SimulatePressure = &simulate
	}

	var options fields
	f.into("strokeOptions", &options)
	streamline := options.numberOr("streamline", defaultStreamline)
	e.StrokeOptions = &element.StrokeOptions{Variability: "variable", Streamline: &streamline}
	if v, _ := options.text("variability"); v == element.VariabilityConstant {
		e.StrokeOptions.Variability = v
	}
}

func restoreLinear(f fields, e *element.Element) {
	wasDraw := e.Type == "draw"
	if wasDraw {
		e.Type = element.Line
	}
	// a line's place doesn't change when its size was negative
	e.X, e.Y = f.numberOr("x", 0), f.numberOr("y", 0)
	e.Points, _ = points(f)
	if len(e.Points) < 2 {
		e.Points = []geom.Point{{}, {f.numberOr("width", 0), f.numberOr("height", 0)}}
	}
	lo, hi := e.Points[0], e.Points[0]
	for _, p := range e.Points {
		for axis := range 2 {
			lo[axis], hi[axis] = min(lo[axis], p[axis]), max(hi[axis], p[axis])
		}
	}
	e.Width, e.Height = hi[0]-lo[0], hi[1]-lo[1]
	first := e.Points[0]
	e.X, e.Y = e.X+first[0], e.Y+first[1]
	for i, p := range e.Points {
		e.Points[i] = geom.Point{p[0] - first[0], p[1] - first[1]}
	}

	e.StartArrowhead = arrowhead(f, "startArrowhead")
	e.EndArrowhead = arrowhead(f, "endArrowhead")
	n := len(e.Points)
	if e.Type == element.Line {
		e.Polygon = !wasDraw && f.yes("polygon") && n > 3 && near(e.Points[0], e.Points[n-1], samePoint)
	} else {
		if _, there := f["endArrowhead"]; !there {
			head := element.HeadArrow
			e.EndArrowhead = &head
		}
		// bindings are kept as they are: attaching the ones of older versions
		// anew needs the port of binding.ts
		e.StartBinding = optional[element.Binding](f, "startBinding")
		e.EndBinding = optional[element.Binding](f, "endBinding")
		if e.Elbowed = f.yes("elbowed"); e.Elbowed {
			if n >= 4 {
				f.into("fixedSegments", &e.FixedSegments)
			}
			e.StartIsSpecial = optional[bool](f, "startIsSpecial")
			e.EndIsSpecial = optional[bool](f, "endIsSpecial")
		}
	}
	if !(e.Width <= maxLinear && e.Height <= maxLinear) {
		e.IsDeleted = true
	}
}

func arrowhead(f fields, name string) *element.Arrowhead {
	head := optional[element.Arrowhead](f, name)
	if head != nil {
		*head = head.Normalized()
	}
	return head
}
