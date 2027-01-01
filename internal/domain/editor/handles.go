package editor

import (
	"math"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/elbow"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// Side is the handle a selection is resized or turned by: "n", "ne", …, or
// Rotation.
type Side string

// Rotation is the handle that turns.
const Rotation Side = "rotation"

func (s Side) has(direction string) bool {
	return s != Rotation && strings.Contains(string(s), direction)
}

const (
	// HandleSize is how large a handle is, in pixels.
	HandleSize  = 8
	rotationGap = 16
	// lineMargin is how much further from a line its handles are.
	lineMargin = 8
	// commonMargin is the gap between several elements and their border.
	commonMargin = 4
	// PointSize is how close to a point of a line one can drag it.
	PointSize = 10
)

// Handle is a square to drag. Its center is on the canvas.
type Handle struct {
	Side   Side
	Center geom.Point
	Angle  geom.Radians
}

// frame is the border around the selected elements.
type border struct {
	box    element.Bounds // before it is turned
	angle  geom.Radians
	margin float64 // in pixels
	sides  bool    // can be resized by the sides
	turns  bool
}

// border returns the border that has the handles, if the selection has any.
func (e *Editor) border() (border, bool) {
	selected := e.Selection()
	m := e.byID()
	switch len(selected) {
	case 0:
		return border{}, false
	case 1:
		el := selected[0]
		if el.Locked || el.ID == e.now.edited || el.IsElbowArrow() || el.IsLinear() && len(el.Points) < 3 {
			return border{}, false
		}
		margin := float64(handleSpacing)
		if el.IsLinear() {
			margin += lineMargin
		}
		return border{box: m.Box(el), angle: el.Angle, margin: margin, sides: true, turns: !el.IsFrameLike()}, true
	}
	for _, el := range selected {
		if el.Locked {
			return border{}, false
		}
	}
	return border{box: m.CommonBounds(selected), margin: commonMargin, sides: true, turns: !slices.ContainsFunc(selected, (*element.Element).IsFrameLike)}, true
}

// Handles are the squares the selection is resized and turned by.
func (e *Editor) Handles() []Handle {
	b, ok := e.border()
	if !ok {
		return nil
	}
	// the middle of a handle is this far from the box
	gap := (b.margin - (HandleSize-2*handleSpacing)/2 + HandleSize/2) / e.view.Zoom
	x1, y1, x2, y2 := b.box[0]-gap, b.box[1]-gap, b.box[2]+gap, b.box[3]+gap
	out := []Handle{
		{Side: "nw", Center: geom.Point{x1, y1}}, {Side: "ne", Center: geom.Point{x2, y1}},
		{Side: "sw", Center: geom.Point{x1, y2}}, {Side: "se", Center: geom.Point{x2, y2}},
	}
	if b.turns {
		out = append(out, Handle{Side: Rotation, Center: geom.Point{(x1 + x2) / 2, y1 - rotationGap/e.view.Zoom}})
	}
	for i := range out {
		out[i].Center, out[i].Angle = out[i].Center.Rotate(b.box.Center(), b.angle), b.angle
	}
	return out
}

// HandleAt returns the handle at a place, or "".
func (e *Editor) HandleAt(at geom.Point) Side {
	p := e.view.Scene(at)
	if e.tools.Active.Type != "selection" || e.line != nil {
		return ""
	}
	half := HandleSize / 2 / e.view.Zoom
	for _, h := range e.Handles() {
		if math.Abs(p[0]-h.Center[0]) <= half && math.Abs(p[1]-h.Center[1]) <= half {
			return h.Side
		}
	}
	b, ok := e.border()
	if !ok || !b.sides {
		return ""
	}
	near := 2 * handleSpacing / e.view.Zoom
	p = p.Rotate(b.box.Center(), -b.angle)
	x1, y1, x2, y2 := b.box[0]-near, b.box[1]-near, b.box[2]+near, b.box[3]+near
	for _, side := range []struct {
		name Side
		line geom.Segment
	}{
		{"n", geom.Segment{{x1, y1}, {x2, y1}}}, {"e", geom.Segment{{x2, y1}, {x2, y2}}},
		{"s", geom.Segment{{x1, y2}, {x2, y2}}}, {"w", geom.Segment{{x1, y1}, {x1, y2}}},
	} {
		if side.line.Distance(p) < near {
			return side.name
		}
	}
	return ""
}

// Points are the points of the selected line and the middles between them, on
// the canvas, if one line is selected.
func (e *Editor) Points() (points, middles []geom.Point) {
	selected := e.Selection()
	if len(selected) != 1 || !selected[0].IsLinear() || selected[0].Locked {
		return nil, nil
	}
	el := selected[0]
	m := e.byID()
	center := m.Center(el)
	for _, p := range el.Points {
		points = append(points, geom.Point{el.X + p[0], el.Y + p[1]}.Rotate(center, el.Angle))
	}
	if el.Elbowed {
		return []geom.Point{points[0], points[len(points)-1]}, nil
	}
	for _, k := range e.middles(m, el) {
		middles = append(middles, k.at)
	}
	return points, middles
}

// handling starts dragging a point or handle, if there is one at a place.
func (e *Editor) handling(p geom.Point, m Modifiers) (gesture, bool) {
	if g, ok := e.focusing(p); ok {
		return g, true
	}
	if k, ok := e.knobAt(p); ok {
		if k.segment {
			return e.moving(p, k.index), true
		}
		return e.bending(p, k.index, k.middle), true
	}
	switch side := e.HandleAt(e.view.Pixel(p)); side {
	case "":
		return e.sliding(p, m)
	case Rotation:
		return e.turning(), true
	default:
		return e.resizing(p, side), true
	}
}

// knob is a dot on the selected line that can be dragged.
type knob struct {
	at              geom.Point
	index           int
	middle, segment bool // the middle between two points, or of a part of an elbow arrow
}

// knobAt returns the knob at a place on the canvas, if there is one.
func (e *Editor) knobAt(p geom.Point) (knob, bool) {
	near := (PointSize + 1) / e.view.Zoom
	points, _ := e.Points()
	for i, at := range slices.Backward(points) {
		if geom.Distance(at, p) < near {
			return knob{at: at, index: i}, true
		}
	}
	if s, ok := e.segmentAt(p); ok {
		return knob{at: s.Middle, index: s.Index, segment: true}, true
	}
	if len(points) > 0 {
		for _, k := range e.middles(e.byID(), e.Selection()[0]) {
			if geom.Distance(k.at, p) <= near {
				return k, true
			}
		}
	}
	return knob{}, false
}

// KnobAt returns the point of the selected line under the pointer, on the
// canvas, that pressing would drag.
func (e *Editor) KnobAt(at geom.Point) (geom.Point, bool) {
	if e.tools.Active.Type != tool.Selection || e.Pressed() {
		return geom.Point{}, false
	}
	k, ok := e.knobAt(e.view.Scene(at))
	return k.at, ok
}

// MovesAt tells whether dragging from a place moves elements. It ports what
// App.tsx shows the cursor for moving over.
func (e *Editor) MovesAt(at geom.Point) bool {
	if e.tools.Active.Type != tool.Selection {
		return false
	}
	p := e.view.Scene(at)
	if len(e.now.selected) > 1 && e.inSelection(p) {
		return true
	}
	el := e.top(p)
	if el == nil {
		return e.inSelection(p)
	}
	return !el.IsElbowArrow() || el.StartBinding == nil && el.EndBinding == nil
}

// bending drags the i-th point of the selected line, or a new one there.
func (e *Editor) bending(from geom.Point, i int, insert bool) gesture {
	was := e.Selection()[0]
	before := e.byID()
	center := before.Center(was)
	moved := false
	// an end of an arrow is dragged by the point it had, as it may be bound
	var ending *end
	var pulling pull
	var off geom.Vector
	if n := startEnd; was.Type == element.Arrow && !insert && (i == 0 || i == len(was.Points)-1 || was.Elbowed) {
		if i > 0 {
			i = len(was.Points) - 1
			n = endEnd
		}
		ending = &n
		off = geom.VectorFrom(from, onCanvas(before, was, was.Points[i]))
		pulling.other = *n.other().binding(was)
		if was.Elbowed {
			pulling.enclosing = e.enclosing(onCanvas(before, was, was.Points[i]), *n.binding(was))
		}
	}
	aim := func(p geom.Point, m Modifiers) geom.Point {
		now := e.byID()
		el := now[was.ID]
		if !m.Shift || was.Elbowed {
			return e.onGrid(p.Translate(off.Scale(-1)), m)
		}
		pivot := el.Points[ending.neighbour(el)]
		first := geom.VectorFrom(was.Points[i], was.Points[ending.neighbour(was)])
		return onCanvas(now, el, lockedNear(pivot, onLine(now, el, e.onGrid(p, m)), math.Atan2(first[1], first[0])))
	}
	return gesture{
		heeds: true,
		move: func(at geom.Point, m Modifiers) {
			p := e.view.Scene(at)
			if !moved && geom.Distance(p, from)*e.view.Zoom < quickDrag {
				return
			}
			moved = true
			if ending != nil {
				e.pullEnd(was.ID, *ending, aim(p, m), p, e.keysOf(m), &pulling)
				return
			}
			points := slices.Clone(was.Points)
			if insert {
				points = slices.Insert(points, i, geom.Point{})
			}
			p = e.onGrid(p, m).Rotate(center, -was.Angle)
			points[i] = geom.Point{p[0] - was.X, p[1] - was.Y}
			if m.Shift && len(points) > 1 {
				points[i] = locked(points[max(i-1, 1-min(i, 1))], points[i])
			}
			if was.Polygon && (i == 0 || i == len(points)-1) {
				points[0], points[len(points)-1] = points[i], points[i]
			}
			e.changeOne(was.ID, func(el *element.Element) {
				el.X, el.Y, el.Points = was.X, was.Y, was.Points
				reshape(el, points)
			})
			if was.Type == element.Arrow {
				e.bent = true
				e.fasten(was.ID, false)
			}
			e.relabel(was.ID)
		},
		up: func(at geom.Point, m Modifiers) {
			switch {
			case !moved:
				e.clicked(from, m)
			case ending != nil:
				e.drop(was.ID, *ending, aim(e.view.Scene(at), m), e.view.Scene(at), e.keysOf(m), &pulling)
			}
			e.near = nil
			e.capture()
		},
	}
}

// turning turns the selected elements around their middle.
func (e *Editor) turning() gesture {
	b, _ := e.border()
	center, before, ids := b.box.Center(), e.byID(), e.moved(e.now.elements)
	single := len(e.now.selected) == 1
	return gesture{
		heeds: true,
		move: func(at geom.Point, m Modifiers) {
			e.dragging = true
			p := e.onGrid(e.view.Scene(at), m)
			angle := 5*math.Pi/2 + math.Atan2(p[1]-center[1], p[0]-center[0])
			if m.Shift {
				angle += lockAngle / 2
				angle -= math.Mod(angle, lockAngle)
			}
			e.change(func(el *element.Element) bool {
				was := before[el.ID]
				if !ids[el.ID] || was == nil || el.ContainerID != nil || el.Elbowed {
					return false
				}
				if single {
					el.Angle = normalized(angle)
					return true
				}
				c := before.Center(was)
				to := c.Rotate(center, angle)
				el.X, el.Y = was.X+to[0]-c[0], was.Y+to[1]-c[1]
				el.Angle = normalized(was.Angle + angle)
				return true
			})
			if single {
				e.release(ids)
			}
			for id := range ids {
				if el := e.find(id); el.IsElbowArrow() {
					e.reroute(id)
					e.part(id, ids)
				}
			}
			e.settle(ids)
		},
		up: func(geom.Point, Modifiers) { e.capture() },
	}
}

func normalized(angle float64) float64 {
	angle = math.Mod(angle, 2*math.Pi)
	if angle < 0 {
		angle += 2 * math.Pi
	}
	return angle
}

// settle puts labels back in place and lets the arrows follow after elements
// changed their shape.
func (e *Editor) settle(ids map[string]bool) {
	for id := range ids {
		e.relabel(id)
	}
	e.follow(ids)
}

func (e *Editor) resizing(from geom.Point, side Side) gesture {
	b, _ := e.border()
	before, selected := e.byID(), e.Selection()
	center := b.box.Center()
	// the corner stays as far from the pointer as it is when pressed
	corner := from.Rotate(center, -b.angle)
	var off geom.Vector
	for i, names := range [2][2]string{{"w", "e"}, {"n", "s"}} {
		if side.has(names[0]) {
			off[i] = corner[i] - b.box[i]
		} else if side.has(names[1]) {
			off[i] = corner[i] - b.box[i+2]
		}
	}
	turnedOff := geom.Vector(geom.Point(off).Rotate(geom.Point{}, b.angle))
	return gesture{
		heeds: true,
		move: func(at geom.Point, m Modifiers) {
			e.dragging = true
			p := e.view.Scene(at)
			by := geom.VectorFrom(e.onGrid(p, m), e.onGrid(from, m))
			p = e.onGrid(p.Translate(turnedOff.Scale(-1)), m)
			p = p.Translate(e.snapSide(selected, side, by, m)).Rotate(center, -b.angle)
			if len(selected) == 1 {
				e.resizeOne(before, selected[0], b.box, p, side, m)
			} else {
				e.resizeAll(before, selected, b.box, p, side, m)
			}
			now := e.Selection()
			e.guideBox(element.NewMap(now).CommonBounds(now), e.now.selected, e.canSnapSide(selected, m))
		},
		up: func(geom.Point, Modifiers) { e.capture() },
	}
}

func signOr(x, fallback float64) float64 {
	switch {
	case x < 0:
		return -1
	case x > 0:
		return 1
	}
	return fallback
}

// resizeOne ports resizeSingleElement. The pointer is turned back by the angle
// of the element.
func (e *Editor) resizeOne(before element.Map, was *element.Element, box element.Bounds, p geom.Point, side Side, m Modifiers) {
	if was.Width == 0 && was.Height == 0 {
		return
	}
	keep := m.Shift || was.Type == element.Image && !m.Shift && len(side) == 2
	if was.Type == element.Image && m.Shift {
		keep = false
	}
	if was.Type == element.StickyNote && len(side) == 2 {
		keep = !m.Shift
	}
	scale := func(i int, low, high string) float64 {
		size := box[i+2] - box[i]
		switch {
		case size == 0:
			return 1
		case side.has(high):
			return (p[i] - box[i]) / size
		case side.has(low):
			return (box[i+2] - p[i]) / size
		}
		return 1
	}
	w, h := was.Width*scale(0, "w", "e"), was.Height*scale(1, "n", "s")
	if m.Alt {
		w, h = 2*w-was.Width, 2*h-was.Height
	}
	if keep && was.Width != 0 && was.Height != 0 {
		rw, rh := math.Abs(w)/was.Width, math.Abs(h)/was.Height
		if len(side) == 1 {
			w, h = w*rh, h*rw
		} else {
			r := math.Max(rw, rh)
			w, h = was.Width*r*signOr(w, 0), was.Height*r*signOr(h, 0)
		}
	}
	if was.Type == element.Text {
		e.resizeText(was, w, h, side, m)
		return
	}
	flipX, flipY := signOr(w, 1), signOr(h, 1)
	w, h = math.Abs(w), math.Abs(h)
	label := before.BoundText(was)
	if least, ok := e.leastSize(was, label, keep); ok {
		w, h = math.Max(w, least[0]), math.Max(h, least[1])
		if keep {
			r := math.Max(w/was.Width, h/was.Height)
			w, h = was.Width*r, was.Height*r
		}
	}
	if w == 0 && was.Width != 0 || h == 0 && was.Height != 0 {
		return
	}
	size := 0.0
	if label != nil {
		size = label.FontSize
		if keep && was.Type != element.StickyNote {
			next := *was
			next.Width, next.Height = w, h
			size *= maxLabelWidth(&next, label) / maxLabelWidth(was, label)
			if was.Type == element.Arrow && was.Width != 0 {
				size = label.FontSize * w / was.Width
			}
		}
		if size < 1 {
			return
		}
	}
	w, h = w*flipX, h*flipY
	origin, points := geom.Point{was.X, was.Y}, was.Points
	if was.IsLinear() {
		b := before.Bounds(was)
		origin = geom.Point{b[0], b[1]}
	}
	next := resizedOrigin(origin, geom.Point{was.Width, was.Height}, geom.Point{w, h}, was.Angle, side, keep, m.Alt)
	if was.IsLinear() || was.Type == element.FreeDraw {
		points = rescale(0, w, rescale(1, h, was.Points, true), true)
	}
	if was.IsLinear() {
		first := points[0]
		next = geom.Point{next[0] + was.X - origin[0] + first[0], next[1] + was.Y - origin[1] + first[1]}
		for i := range points {
			points[i] = geom.Point{points[i][0] - first[0], points[i][1] - first[1]}
		}
	}
	next = geom.Point{next[0] + math.Min(w, 0), next[1] + math.Min(h, 0)}
	e.changeOne(was.ID, func(el *element.Element) {
		el.X, el.Y, el.Width, el.Height, el.Points = next[0], next[1], math.Abs(w), math.Abs(h), points
		if was.Type == element.Image {
			el.Scale = [2]float64{flipX * was.Scale[0], flipY * was.Scale[1]}
		}
	})
	if was.Type == element.Arrow {
		// the shape at the end keeps the arrow in its list, as in the React app
		e.bind(was.ID, startEnd, nil)
		e.changeOne(was.ID, func(el *element.Element) { el.EndBinding = nil })
	}
	fit := fitting{size: size, bottom: side.has("n") != (flipY < 0), center: m.Alt}
	if was.Type == element.StickyNote {
		fit.base = was.BaseHeight
		if keep || side.has("n") || side.has("s") {
			fit.base = math.Abs(h)
		}
		if label != nil {
			fit.size = baseSize(label)
			if keep {
				fit.size *= math.Abs(w) / was.Width
			}
		}
		fit.center = fit.center || keep && (side == "e" || side == "w")
	}
	e.fit(was.ID, fit)
	e.follow(setOf(was))
}

// rescale stretches the points along an axis to a size.
func rescale(axis int, size float64, points []geom.Point, stay bool) []geom.Point {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, p := range points {
		lo, hi = math.Min(lo, p[axis]), math.Max(hi, p[axis])
	}
	scale := 1.0
	if hi > lo {
		scale = size / (hi - lo)
	}
	out, low := slices.Clone(points), math.Inf(1)
	for i := range out {
		out[i][axis] *= scale
		low = math.Min(low, out[i][axis])
	}
	if stay && len(out) != 2 { // lines of two points aren't moved back
		for i := range out {
			out[i][axis] += lo - low
		}
	}
	return out
}

// resizedOrigin is where the top left goes when the side across from the
// handle stays in place.
func resizedOrigin(at, old, size geom.Point, angle geom.Radians, side Side, keep, fromCenter bool) geom.Point {
	if fromCenter {
		return geom.Point{at[0] - (size[0]-old[0])/2, at[1] - (size[1]-old[1])/2}
	}
	// where the fixed point is: 0 at the left or top, 1 at the right or bottom
	fixed := geom.Point{0, 0}
	for i, names := range [2][2]string{{"w", "e"}, {"n", "s"}} {
		switch {
		case side.has(names[0]):
			fixed[i] = 1
		case !side.has(names[1]) && keep:
			fixed[i] = 0.5
		case !side.has(names[1]) && (side == "n" || side == "w"):
			fixed[i] = 1
		}
	}
	center := geom.Point{at[0] + old[0]/2, at[1] + old[1]/2}
	pinned := geom.Point{at[0] + fixed[0]*old[0], at[1] + fixed[1]*old[1]}.Rotate(center, angle)
	// the new center is as far from the pinned point as the turned size says
	arm := geom.Point{(0.5 - fixed[0]) * size[0], (0.5 - fixed[1]) * size[1]}.Rotate(geom.Point{}, angle)
	return geom.Point{pinned[0] + arm[0] - size[0]/2, pinned[1] + arm[1] - size[1]/2}
}

func (e *Editor) resizeText(was *element.Element, w, h float64, side Side, m Modifiers) {
	old := geom.Point{was.Width, was.Height}
	if len(side) == 1 && (side == "e" || side == "w") {
		w = math.Max(w, 2*labelPadding)
		e.changeOne(was.ID, func(el *element.Element) {
			el.AutoResize = false
			el.Text = e.wrap(was.OriginalText, el, w)
			_, el.Height = e.measure(el.Text, el)
			el.Width = w
			at := resizedOrigin(geom.Point{was.X, was.Y}, old, geom.Point{w, el.Height}, was.Angle, side, false, m.Alt)
			el.X, el.Y = at[0], at[1]
		})
		return
	}
	if len(side) == 2 {
		h = math.Max(h, w/was.Width*was.Height)
	}
	r := h / was.Height
	if was.FontSize*r < 1 {
		return
	}
	at := resizedOrigin(geom.Point{was.X, was.Y}, old, geom.Point{was.Width * r, h}, was.Angle, side, false, m.Alt)
	e.changeOne(was.ID, func(el *element.Element) {
		el.X, el.Y, el.Width, el.Height, el.FontSize = at[0], at[1], was.Width*r, h, was.FontSize*r
	})
}

// resizeAll ports resizeMultipleElements.
func (e *Editor) resizeAll(before element.Map, selected []*element.Element, box element.Bounds, p geom.Point, side Side, m Modifiers) {
	anchor, scale, flip := geom.Point{}, geom.Point{1, 1}, geom.Point{1, 1}
	most := 0.0
	for i, names := range [2][2]string{{"w", "e"}, {"n", "s"}} {
		size := box[i+2] - box[i]
		low, high := side.has(names[0]), side.has(names[1])
		switch {
		case m.Alt || !low && !high:
			anchor[i] = (box[i] + box[i+2]) / 2
		case low:
			anchor[i] = box[i+2]
		default:
			anchor[i] = box[i]
		}
		if !low && !high || size == 0 {
			continue
		}
		scale[i] = math.Abs(p[i]-anchor[i]) / size
		if m.Alt {
			scale[i] *= 2
		}
		if high == (p[i] < anchor[i]) {
			flip[i] = -1
		}
		most = math.Max(most, scale[i])
	}
	if scale[0] == 0 || scale[1] == 0 {
		return
	}
	keep := m.Shift || slices.ContainsFunc(selected, func(el *element.Element) bool {
		return el.Angle != 0 || el.Type == element.Text || len(el.GroupIDs) > 0
	})
	if keep {
		scale = geom.Point{most, most}
	}
	e.scale(before, selected, scaling{anchor: anchor, scale: scale, flip: flip, most: most, keep: keep, center: m.Alt, side: side})
}

// scaling is what happens to several elements that are resized as one.
type scaling struct {
	anchor      geom.Point // stays where it is
	scale, flip geom.Point // flip is -1 for what is mirrored
	most        float64    // the larger scale
	keep        bool       // the proportions, so that texts are scaled too
	center      bool       // the anchor is in the middle
	side        Side
}

// scale resizes and mirrors elements together.
func (e *Editor) scale(before element.Map, selected []*element.Element, s scaling) {
	anchor, scale, flip, most, keep := s.anchor, s.scale, s.flip, s.most, s.keep
	for _, was := range selected {
		if size := was.FontSize; size > 0 && size*most < 1 {
			return
		}
		if label := before.BoundText(was); keep && label != nil && label.FontSize*most < 1 {
			return
		}
	}
	ids := setOf(selected...)
	e.change(func(el *element.Element) bool {
		if !ids[el.ID] {
			return false
		}
		was := before[el.ID]
		el.Width, el.Height = was.Width*scale[0], was.Height*scale[1]
		el.Angle = normalized(was.Angle * flip[0] * flip[1])
		shift := geom.Point{}
		if el.IsLinear() || el.Type == element.FreeDraw {
			el.Points = rescale(0, el.Width*flip[0], rescale(1, el.Height*flip[1], was.Points, false), false)
		} else {
			if flip[0] < 0 {
				shift[0] = el.Width
			}
			if flip[1] < 0 {
				shift[1] = el.Height
			}
		}
		el.X = anchor[0] + flip[0]*((was.X-anchor[0])*scale[0]+shift[0])
		el.Y = anchor[1] + flip[1]*((was.Y-anchor[1])*scale[1]+shift[1])
		switch el.Type {
		case element.Text:
			el.FontSize = was.FontSize * scale[0]
		case element.Image:
			el.Scale = [2]float64{was.Scale[0] * flip[0], was.Scale[1] * flip[1]}
		case element.Arrow:
			if el.Elbowed {
				mirror(el, was, flip)
				return true // it lets go once it is routed
			}
			for _, n := range [2]end{startEnd, endEnd} {
				if b := n.binding(el); *b != nil && !ids[(*b).ElementID] {
					*b = nil
				}
			}
		default:
		}
		return true
	})
	for _, was := range selected {
		fit := fitting{bottom: s.side.has("n") != (flip[1] < 0), center: s.center, base: was.BaseHeight * scale[1]}
		if label := before.BoundText(was); label != nil {
			fit.size = label.FontSize
			if was.Type == element.StickyNote {
				fit.size = baseSize(label)
			}
			if keep {
				fit.size *= most
			}
		}
		e.fit(was.ID, fit)
	}
	for _, was := range selected {
		if el := e.find(was.ID); el.IsElbowArrow() {
			e.route(el.ID, elbow.Change{Points: el.Points, Segments: el.FixedSegments, Pinned: was.FixedSegments != nil}, elbow.Options{})
			e.part(el.ID, ids)
		}
	}
	e.follow(ids)
}

// mirror flips where an elbow arrow is bound along with what it is bound to,
// and gives the parts that were moved by hand their new places.
func mirror(el, was *element.Element, flip geom.Point) {
	el.Angle = 0
	for _, n := range [2]end{startEnd, endEnd} {
		b := *n.binding(was)
		if b == nil {
			continue
		}
		c := *b
		for axis := range flip {
			if flip[axis] < 0 {
				c.FixedPoint[axis] = 1 - c.FixedPoint[axis]
			}
		}
		*n.binding(el) = &c
	}
	el.FixedSegments = slices.Clone(was.FixedSegments)
	for i, s := range el.FixedSegments {
		el.FixedSegments[i].Start, el.FixedSegments[i].End = el.Points[s.Index-1], el.Points[s.Index]
	}
}

// part lets an arrow go of what isn't one of the elements.
func (e *Editor) part(id string, from map[string]bool) {
	for _, n := range [2]end{startEnd, endEnd} {
		if b := *n.binding(e.find(id)); b != nil && !from[b.ElementID] {
			e.bind(id, n, nil)
		}
	}
}

// follow puts the ends of arrows that are bound to changed elements where they
// belong.
func (e *Editor) follow(ids map[string]bool) {
	for _, el := range e.now.elements {
		if el.Type != element.Arrow || ids[el.ID] {
			continue
		}
		if s, t := el.StartBinding, el.EndBinding; s != nil && ids[s.ElementID] || t != nil && ids[t.ElementID] {
			e.fasten(el.ID, true)
		}
	}
}
