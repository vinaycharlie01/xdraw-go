package editor

import (
	"github.com/vinaycharlie01/xdraw-go/internal/domain/elbow"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// ArrowType is how an arrow goes from one end to the other.
type ArrowType string

// The types of arrows, in the order that pressing the key of the arrow tool
// again goes through them.
const (
	Sharp ArrowType = "sharp"
	Round ArrowType = "round"
	Elbow ArrowType = "elbow"
)

func (t ArrowType) next() ArrowType {
	return map[ArrowType]ArrowType{Sharp: Round, Round: Elbow, Elbow: Sharp}[t]
}

func (t ArrowType) apply(el *element.Element) {
	el.Elbowed = t == Elbow
	el.Roundness = roundness(element.Arrow, t == Round)
}

func typeOf(el *element.Element) ArrowType {
	switch {
	case el.Elbowed:
		return Elbow
	case el.Roundness != nil:
		return Round
	}
	return Sharp
}

// ArrowType is the type of the selected arrows, or of new ones without any. It
// is "" if they are of several types.
func (e *Editor) ArrowType() ArrowType {
	var out ArrowType
	for _, el := range e.Selection() {
		if el.Type != element.Arrow {
			continue
		}
		if t := typeOf(el); out != "" && t != out {
			return ""
		}
		out = typeOf(el)
	}
	if out == "" {
		return e.arrowType
	}
	return out
}

// SetArrowType changes the type of the selected arrows, and of new ones.
func (e *Editor) SetArrowType(t ArrowType) {
	if t == e.ArrowType() {
		return
	}
	e.arrowType = t
	e.stopEditing()
	e.revision++
	ids := e.moved(e.now.elements)
	for _, el := range e.now.elements {
		if ids[el.ID] && el.Type == element.Arrow {
			e.retype(el.ID, t)
		}
	}
	if e.writing == nil && !e.busy() {
		e.capture()
	}
}

func (e *Editor) retype(id string, t ArrowType) {
	m := e.byID()
	was := m[id]
	start := onCanvas(m, was, was.Points[0])
	finish := onCanvas(m, was, was.Points[len(was.Points)-1])
	next := *was
	t.apply(&next)
	if was.Elbowed || next.Elbowed {
		next.X, next.Y, next.Angle = start[0], start[1], 0
		setPoints(&next, []geom.Point{{}, {finish[0] - start[0], finish[1] - start[1]}})
	}
	for i, p := range [2]geom.Point{start, finish} {
		b := end(i).binding(&next)
		switch {
		case *b == nil:
		case m[(*b).ElementID] == nil:
			if next.Elbowed {
				*b = nil
			}
		case !next.Elbowed:
			*b = m.BindingAt(m[(*b).ElementID], p, (*b).Mode)
		case (*b).Mode != inside:
			*b = elbow.Bind(m, &next, m[(*b).ElementID], end(i) == endEnd, e.attachReach(), e.binding)
		}
	}
	if next.Elbowed {
		next.FixedSegments = nil
		elbow.Update(m, &next, elbow.Change{Points: next.Points}, elbow.Options{})
		if elbow.Straight(next.Points) && len(next.Points) == 2 && next.StartBinding == nil && next.EndBinding == nil {
			// the React app keeps the size of the arrow it was in this case
			next.Width, next.Height = was.Width, was.Height
		}
	}
	e.changeOne(id, func(el *element.Element) { *el = next })
	e.relabel(id)
}
