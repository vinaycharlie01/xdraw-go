package editor

import (
	"math"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

const (
	// a pointer has to move this many pixels to drag, less when it is held
	quickDrag, heldDrag, copyDrag = 2, 1, 10
	heldAfter                     = 100 * time.Millisecond
	// shorter lines are drawn click by click
	minLine = 20
	// confirm is how close to the last point a click ends a line.
	confirm = 8
	// lockAngle is what Shift turns lines by: 15 degrees, as numbers of 64 bits
	// have it. The exact one makes 45 degrees a bit less than three of it.
	lockAngle = 0.2617993877991494
	// dot is the length of a stroke that didn't move.
	dot = 0.0001
)

// Down presses the pointer. Middle is for the middle button, which pans.
func (e *Editor) Down(at geom.Point, m Modifiers, middle bool) {
	if e.Pressed() {
		return
	}
	e.at, e.held, e.stirred = at, m, false
	e.Written(false)
	e.guide(nil)
	p := e.view.Scene(at)
	e.pressedSelected = (e.tools.Active.Type == tool.Selection || e.tools.Active.Type == tool.Lasso) && e.selectedAt(p)
	switch {
	case middle || e.Panning():
		e.gesture = e.pan(at)
	case e.line != nil:
		e.gesture = e.clickLine(p, m)
	default:
		switch t := e.tools.Active.Type; t {
		case tool.Selection:
			e.gesture = e.selecting(at, p, m)
		case tool.Lasso:
			if e.selectedAt(p) && !m.Shift {
				e.gesture = e.selecting(at, p, m)
			} else {
				e.gesture = e.lassoing(p, m)
			}
		case tool.Rectangle, tool.Diamond, tool.Ellipse, tool.StickyNote, tool.Frame:
			e.gesture = e.shaping(p, element.Type(t), m)
		case tool.Line, tool.Arrow:
			e.gesture = e.lining(p, element.Type(t), m)
		case tool.Freedraw:
			e.gesture = e.sketching(p)
		case tool.Eraser:
			e.gesture = e.erase(at, m)
		case tool.Text:
			if t, ok := e.tipAt(p, m); ok {
				e.gesture = e.labelling(t)
				return
			}
			e.gesture = gesture{move: func(geom.Point, Modifiers) {}, up: func(geom.Point, Modifiers) { e.clickText(p, m) }}
		default:
		}
	}
}

// Move moves the pointer, pressed or not.
func (e *Editor) Move(at geom.Point, m Modifiers) {
	e.at, e.held, e.stirred = at, m, true
	if e.Pressed() {
		e.forgetLocked()
	}
	if !e.busy() {
		var frame *element.Element
		if fillsFrames(e.tools.Active.Type) && !e.Panning() {
			frame = e.frameAt(e.view.Scene(at))
		}
		e.aimAt(frame)
	}
	switch {
	case e.gesture.move != nil:
		e.gesture.move(at, m)
	case e.line != nil:
		e.aim(e.view.Scene(at), m)
	case e.tools.Active.Type == tool.Arrow:
		e.hover(e.view.Scene(at))
	case startsOnGuides(e.tools.Active.Type) && e.writing == nil:
		e.aimNew(e.view.Scene(at), m)
	case e.Edited() != nil:
		e.aimLoose(e.view.Scene(at), m)
	case e.near != nil:
		e.suggest(nil, at, false)
	}
}

// Hold tells which modifiers are held now. They change what is being drawn or
// dragged at once, though the pointer rests. It ports what keydown and keyup do
// in App.tsx, and maybeHandleArrowPointlikeDrag.
func (e *Editor) Hold(m Modifiers) {
	if m == e.held {
		return
	}
	e.held = m
	switch {
	case e.Pressed() && !e.stirred: // what is only pressed isn't dragged yet
	case e.line != nil:
		if e.line.loose {
			e.aim(e.view.Scene(e.at), m)
		}
	case e.Pressed():
		if e.gesture.heeds {
			e.gesture.move(e.at, m)
		}
	default:
		e.revision++ // what can be attached or dragged now looks another way
	}
}

// Up releases the pointer.
func (e *Editor) Up(at geom.Point, m Modifiers) {
	e.at, e.held = at, m
	g, bent := e.gesture, e.bent
	if e.Pressed() && !e.Panning() {
		e.clickLocked(at)
	}
	e.target = ""
	e.gesture, e.bent, e.dragging = gesture{}, false, false
	if g.up != nil {
		g.up(at, m)
		e.unguide()
	}
	if e.line != nil && len(e.find(e.line.id).Points) == 1 {
		e.line.bent = bent
	}
}

func (e *Editor) pan(from geom.Point) gesture {
	move := func(at geom.Point, _ Modifiers) {
		e.scroll(geom.VectorFrom(at, from))
		from = at
	}
	return gesture{move: move, up: move}
}

// newElement returns an element with the look of new ones.
func (e *Editor) newElement(t element.Type, p geom.Point) *element.Element {
	created := float64(e.source.Now().UnixMilli())
	el := &element.Element{
		ID: e.source.ID(), Type: t, X: p[0], Y: p[1], Seed: e.source.Random(), Created: &created,
		StrokeColor: e.style.Stroke, BackgroundColor: e.style.Background, FillStyle: e.style.Fill,
		StrokeWidth: e.style.Width, StrokeStyle: e.style.Dash, Roughness: e.style.Roughness, Opacity: e.style.Opacity,
		GroupIDs: []string{},
	}
	el.Roundness = roundness(t, e.style.Round)
	if t == element.Arrow {
		e.arrowType.apply(el)
	}
	return el
}

// place puts a new element on top, or below the frame it is drawn in.
func (e *Editor) place(el *element.Element) {
	frame := e.frameAt(geom.Point{el.X, el.Y})
	if frame == nil || el.IsFrameLike() {
		e.add(el)
		return
	}
	el.FrameID = &frame.ID
	e.insertBelow(frame.ID, el)
}

// newShape is newElement for a shape. Notes and frames have colors of their own.
func (e *Editor) newShape(t element.Type, p geom.Point) *element.Element {
	el := e.newElement(t, p)
	switch t {
	case element.StickyNote:
		el.BackgroundColor = stickyColor
		if e.style.Background != transparent {
			el.BackgroundColor = e.style.Background
		}
	case element.Frame:
		el.StrokeColor, el.BackgroundColor, el.Roughness, el.StrokeWidth, el.Opacity = frameColor, transparent, 0, 2, 100
		el.StrokeStyle, el.FillStyle = element.StrokeSolid, "solid"
	default:
	}
	return el
}

func (e *Editor) shaping(pressed geom.Point, t element.Type, m Modifiers) gesture {
	from := e.onGrid(pressed, m)
	el := e.newShape(t, from)
	e.place(el)
	start, dragged := e.guiding.origin, setOf(el)
	move := func(at geom.Point, m Modifiers) {
		p := e.onGrid(e.view.Scene(at), m)
		if e.snaps(m) {
			p = p.Translate(e.references(dragged).Pull([]geom.Point{p.Translate(start)}, e.snapDistance()))
		}
		w, h := math.Abs(p[0]-from[0]), math.Abs(p[1]-from[1])
		if m.Shift != (t == element.StickyNote) { // Shift frees those
			w = max(w, h)
			h = w
		}
		x, y := from[0], from[1]
		switch {
		case m.Alt:
			x, y, w, h = x-w, y-h, w*2, h*2
		default:
			if p[0] < x {
				x -= w
			}
			if p[1] < y {
				y -= h
			}
		}
		if w == 0 || h == 0 {
			return
		}
		x, y = x+start[0], y+start[1]
		if t == element.Frame {
			e.framing = el.ID
		}
		e.changeOne(el.ID, func(el *element.Element) { el.X, el.Y, el.Width, el.Height = x, y, w, h })
		e.guideBox(element.Bounds{x, y, x + w, y + h}, dragged, e.snaps(m))
	}
	return gesture{heeds: true, move: move, up: func(_ geom.Point, m Modifiers) {
		drawn := e.find(el.ID)
		if drawn == nil {
			return
		}
		e.framing = ""
		if drawn.Width == 0 && drawn.Height == 0 {
			if t != element.StickyNote {
				e.remove(setOf(drawn))
				return
			}
			corner := e.onGrid(geom.Point{pressed[0] - stickySize/2, pressed[1] - stickySize/2}, m)
			e.changeOne(el.ID, func(el *element.Element) {
				el.X, el.Y, el.Width, el.Height = corner[0], corner[1], stickySize, stickySize
			})
		}
		if t == element.StickyNote {
			e.changeOne(el.ID, func(el *element.Element) { el.BaseHeight = el.Height })
		}
		if t == element.Frame {
			e.fillFrame(el.ID)
		}
		e.done(e.find(el.ID))
		if t == element.StickyNote {
			e.writeIn(e.find(el.ID))
			return
		}
		e.capture()
	}}
}

func (e *Editor) sketching(from geom.Point) gesture {
	e.selectOnly(nil)
	el := e.newElement(element.FreeDraw, from)
	simulate, streamline := true, 0.5
	el.Points, el.Pressures, el.SimulatePressure = []geom.Point{{}}, []float64{}, &simulate
	el.StrokeWidth = e.style.Width / 2
	el.StrokeOptions = &element.StrokeOptions{Variability: element.VariabilityConstant, Streamline: &streamline}
	e.place(el)
	id := el.ID
	add := func(p geom.Point, always bool) {
		next := geom.Point{p[0] - from[0], p[1] - from[1]}
		e.changeOne(id, func(el *element.Element) {
			last := el.Points[len(el.Points)-1]
			if next == last && !always {
				return
			}
			if always && next == el.Points[0] {
				next[0] += dot
				next[1] += dot
			}
			setPoints(el, append(el.Points[:len(el.Points):len(el.Points)], next))
		})
	}
	return gesture{
		move: func(at geom.Point, _ Modifiers) { add(e.view.Scene(at), false) },
		up: func(at geom.Point, _ Modifiers) {
			add(e.view.Scene(at), true)
			e.changeOne(id, func(el *element.Element) {
				if element.IsLoop(el.Points, e.view.Zoom) {
					points := append([]geom.Point{}, el.Points...)
					points[len(points)-1] = points[0]
					setPoints(el, points)
				}
			})
			e.capture()
		},
	}
}

// setPoints gives a line or stroke other points, and its size with them.
func setPoints(el *element.Element, points []geom.Point) {
	el.Points = points
	lo, hi := points[0], points[0]
	for _, p := range points[1:] {
		for i := range p {
			lo[i], hi[i] = min(lo[i], p[i]), max(hi[i], p[i])
		}
	}
	el.Width, el.Height = hi[0]-lo[0], hi[1]-lo[1]
}

// line is a line that is drawn click by click. Its last point follows the
// pointer, unless that was just clicked.
type line struct {
	id    string
	loose bool // the last point follows the pointer
	pull  *pull
	bent  bool       // it was dragged at first, but not far enough
	at    geom.Point // where the pointer was last
}

// committed is the last point that was clicked.
func (l *line) committed(el *element.Element) geom.Point {
	last := len(el.Points) - 1
	if l.loose {
		last--
	}
	return el.Points[last]
}

func (e *Editor) lining(pressed geom.Point, t element.Type, m Modifiers) gesture {
	from := e.onGrid(pressed, m)
	el := e.newElement(t, from)
	el.Points = []geom.Point{{}, {}}
	if t == element.Arrow {
		for n, head := range e.heads {
			setHead(el, end(n), head)
		}
	}
	e.place(el)
	e.selectOnly(setOf(el))
	id, start := el.ID, e.view.Pixel(pressed)
	drawn := &pull{drawn: true, inside: m.Alt, from: &from}
	if t == element.Arrow {
		drawn.enclosing = e.enclosing(from, nil)
		e.attach(id, startEnd, from, pressed, e.keysOf(m), &pull{drawn: true, enclosing: drawn.enclosing})
		e.hover(pressed)
		if b := e.find(id).StartBinding; b != nil && b.Mode == inside && el.Elbowed {
			e.suggest(e.find(b.ElementID), from, false)
		}
	}
	move := func(at geom.Point, m Modifiers) {
		to := e.onGrid(e.view.Scene(at), m)
		pointer := to
		if m.Shift && !e.find(id).IsElbowArrow() {
			pivot := from
			if el := e.find(id); el != nil {
				pivot = geom.Point{el.X, el.Y} // an arrow's start isn't where it was pressed
			}
			to = locked(pivot, to)
		}
		if t == element.Arrow {
			e.pullEnd(id, endEnd, to, pointer, e.keysOf(m), drawn)
			return
		}
		e.changeOne(id, func(el *element.Element) {
			setPoints(el, []geom.Point{{}, {to[0] - from[0], to[1] - from[1]}})
		})
	}
	return gesture{heeds: true, move: move, up: func(at geom.Point, m Modifiers) {
		if geom.Distance(at, start) < minLine {
			e.changeOne(id, func(el *element.Element) { setPoints(el, el.Points[:1:1]) })
			e.line = &line{id: id, pull: drawn}
			return
		}
		if t == element.Arrow {
			e.dropEnd(id, e.view.Scene(at), m, drawn)
		}
		if e.tools.Active.Locked { // the next one is drawn right away
			e.selectOnly(nil)
		}
		e.finish(id)
	}}
}

// locked turns a line to the closest angle it is allowed to have.
func locked(from, to geom.Point) geom.Point {
	return along(from, to, math.Round(math.Atan2(to[1]-from[1], to[0]-from[0])/lockAngle)*lockAngle)
}

// along is the place closest to a point on a line that has an angle.
func along(from, to geom.Point, angle float64) geom.Point {
	switch angle {
	case 0:
		return geom.Point{to[0], from[1]}
	case math.Pi / 2:
		return geom.Point{from[0], to[1]}
	}
	// where the line of the angle and the one across it through the pointer meet
	a1 := math.Tan(angle)
	c1 := from[1] - a1*from[0]
	a2 := -1 / a1
	c2 := to[1] - a2*to[0]
	return geom.Point{(-c2 + c1) / (-a1 + a2), (c1*a2 - c2*a1) / (-a1 + a2)}
}

// lockedNear is locked for a line that had an angle, which it can keep too.
func lockedNear(from, to geom.Point, had float64) geom.Point {
	low := math.Floor(had/lockAngle) * lockAngle
	angle := math.Atan2(to[1]-from[1], to[0]-from[0])
	if had == 0 || !geom.RadiansBetween(angle, low, low+lockAngle) {
		return locked(from, to)
	}
	switch {
	case geom.RadiansDifference(angle, had) < lockAngle/6:
		return along(from, to, had)
	case geom.NormalizeRadians(angle) > geom.NormalizeRadians(had):
		return along(from, to, low+lockAngle)
	default:
		return along(from, to, low)
	}
}

// aim moves the loose end of the line.
func (e *Editor) aim(p geom.Point, m Modifiers) {
	l := e.line
	l.at = p
	if e.find(l.id).Type == element.Arrow {
		e.aimArrow(p, m)
		return
	}
	e.changeOne(l.id, func(el *element.Element) {
		points := el.Points[:len(el.Points):len(el.Points)]
		fixed := points
		if l.loose {
			fixed = points[:len(points)-1]
		}
		next := geom.Point{p[0] - el.X, p[1] - el.Y}
		if geom.Distance(next, l.committed(el)) < confirm {
			if l.loose && len(points) > 2 || !l.loose {
				l.loose = false
				setPoints(el, fixed)
				return
			}
		}
		if l.loose || len(fixed) == 1 { // it gets on the grid when it moves on
			q := e.onGrid(p, m)
			next = geom.Point{q[0] - el.X, q[1] - el.Y}
		}
		if m.Shift {
			next = locked(fixed[len(fixed)-1], next)
		}
		l.loose = true
		setPoints(el, append(fixed[:len(fixed):len(fixed)], next))
	})
}

// aimArrow is aim for an arrow, of which both ends may be bound.
func (e *Editor) aimArrow(p geom.Point, m Modifiers) {
	l, all := e.line, e.byID()
	el, raw := all[l.id], p
	if l.loose || len(el.Points) == 1 || el.Elbowed { // it gets on the grid when it moves on
		p = e.onGrid(p, m)
	}
	if el.Elbowed && len(el.Points) > 1 {
		if m.Shift {
			i := len(el.Points) - 1
			p = onCanvas(all, el, locked(el.Points[i-1], onLine(all, el, p)))
		}
		e.pullEnd(l.id, endEnd, p, p, e.keysOf(m), l.pull)
		return
	}
	fixed := len(el.Points)
	if l.loose {
		fixed--
	}
	pivot := el.Points[fixed-1]
	next := onLine(all, el, p)
	if geom.Distance(onLine(all, el, raw), pivot) < confirm && (!l.loose || fixed > 1) {
		l.loose = false
		e.changeOne(l.id, func(el *element.Element) { setPoints(el, el.Points[:fixed:fixed]) })
		return
	}
	to := p
	if m.Shift {
		to = onCanvas(all, el, locked(pivot, next))
	}
	if !l.loose { // but for the first point, it is only attached when it moves on
		l.loose = true
		e.changeOne(l.id, func(el *element.Element) { setPoints(el, append(el.Points[:fixed:fixed], onLine(all, el, to))) })
		if !el.Elbowed && fixed > 1 {
			return
		}
	}
	e.pullEnd(l.id, endEnd, to, p, e.keysOf(m), l.pull)
}

// ends reports whether a click ends the arrow being drawn, because of what it
// is attached to there.
func (l *line) ends(e *Editor, p geom.Point, m Modifiers) bool {
	all := e.byID()
	el := all[l.id]
	if el.Elbowed {
		return len(el.Points) > 1
	}
	if !e.attaches(m) || el.Type != element.Arrow || len(el.Points) < 2 {
		return false
	}
	holds := e.holds(all, el, endEnd, onCanvas(all, el, el.Points[len(el.Points)-1]), p, keys{anywhere: !e.midpoints || e.grid.On}, l.pull)
	from, to := holds[startEnd], holds[endEnd]
	if to.to == nil {
		return false
	}
	if from.to == to.to && !all.Surrounds(to.to, to.focus) {
		return true
	}
	return to.mode == orbit && (el.StartBinding == nil || el.StartBinding.ElementID != to.to.ID)
}

// dropEnd ends an arrow being drawn at a place.
func (e *Editor) dropEnd(id string, p geom.Point, m Modifiers, d *pull) {
	to := e.onGrid(p, m)
	if all := e.byID(); m.Shift && !all[id].Elbowed {
		el := all[id]
		to = onCanvas(all, el, el.Points[len(el.Points)-1])
	}
	e.attach(id, endEnd, to, p, e.keysOf(m), d)
}

func (e *Editor) clickLine(p geom.Point, m Modifiers) gesture {
	if !e.grid.On || !e.line.loose || e.line.at != p { // else it would get on the grid without moving on
		e.aim(p, m)
	}
	l, el := e.line, e.find(e.line.id)
	if el.Type == element.Line && len(el.Points) > 2 && element.IsLoop(el.Points, e.view.Zoom) {
		e.finishLine(true)
		return gesture{}
	}
	if l.ends(e, p, m) || len(el.Points) > 1 && geom.Distance(geom.Point{p[0] - el.X, p[1] - el.Y}, l.committed(el)) < confirm {
		if el.Type == element.Arrow {
			e.dropEnd(l.id, p, m, l.pull)
			l.loose = false
		}
		e.finishLine(false)
		return gesture{}
	}
	return gesture{
		move: func(at geom.Point, m Modifiers) {
			e.aim(e.view.Scene(at), m)
			e.bent = false
		},
		up: func(geom.Point, Modifiers) {
			if el := e.find(l.id); el != nil {
				l.loose = false
				if len(el.Points) > 1 {
					e.capture()
				}
			}
		},
	}
}

// finishLine ends the line being drawn click by click, if any, without its
// loose end unless that is wanted.
func (e *Editor) finishLine(keepEnd bool) {
	l := e.line
	if l == nil {
		return
	}
	e.line = nil
	if el := e.find(l.id); el.IsElbowArrow() && l.loose {
		e.release(setOf(el))
		e.changeOne(l.id, func(el *element.Element) { setPoints(el, el.Points[:1:1]) })
	} else if l.loose && !keepEnd {
		e.changeOne(l.id, func(el *element.Element) { setPoints(el, el.Points[:len(el.Points)-1:len(el.Points)-1]) })
		all := e.byID()
		if el := all[l.id]; el.EndBinding != nil && len(el.Points) > 1 {
			at := onCanvas(all, el, el.Points[len(el.Points)-1])
			e.attach(l.id, endEnd, at, at, keys{anywhere: !e.midpoints || e.grid.On}, l.pull)
		}
	}
	e.finish(l.id)
}

// finish ends a line: it is closed if its ends meet, and gone without a length.
func (e *Editor) finish(id string) {
	e.near = nil
	e.leaveFrame(id)
	el := e.find(id)
	if el == nil {
		return
	}
	if len(el.Points) < 2 {
		e.remove(setOf(el))
		e.done(nil)
		return
	}
	e.closeLoop(el)
	e.done(e.find(id))
	e.capture()
}

// closeLoop makes a line a polygon if its ends meet.
func (e *Editor) closeLoop(el *element.Element) {
	if el.Type != element.Line || len(el.Points) < 3 || !element.IsLoop(el.Points, e.view.Zoom) {
		return
	}
	e.changeOne(el.ID, func(el *element.Element) {
		points := append([]geom.Point{}, el.Points...)
		points[len(points)-1] = points[0]
		setPoints(el, points)
		el.Polygon = true
	})
}

// together are an element, its label or what it is the label of, and the rest
// of its group.
func (e *Editor) together(el *element.Element) map[string]bool {
	out := map[string]bool{el.ID: true}
	if el.ContainerID != nil {
		out[*el.ContainerID] = true
	}
	for _, other := range e.now.elements {
		if other.ContainerID != nil && *other.ContainerID == el.ID || e.sameGroup(el, other) {
			out[other.ID] = true
		}
	}
	return out
}

// sameGroup tells whether a click on an element selects another one with it.
func (e *Editor) sameGroup(el, other *element.Element) bool { return in(other, e.groupOf(el)) }
