package editor

import "github.com/vinaycharlie01/xdraw-go/internal/domain/element"

// headOf is what an end of an arrow looks like, or "" without an arrowhead.
func headOf(el *element.Element, n end) element.Arrowhead {
	head := [2]*element.Arrowhead{el.StartArrowhead, el.EndArrowhead}[n]
	if head == nil {
		return ""
	}
	return head.Normalized()
}

func setHead(el *element.Element, n end, head element.Arrowhead) {
	var to *element.Arrowhead
	if head != "" {
		to = &head
	}
	if n == startEnd {
		el.StartArrowhead = to
	} else {
		el.EndArrowhead = to
	}
}

// Arrowheads are what the ends of the selected arrows look like, or those of
// new ones without any. One is "" without an arrowhead, and if the selected
// arrows have several.
func (e *Editor) Arrowheads() (start, finish element.Arrowhead) {
	return e.commonHead(startEnd), e.commonHead(endEnd)
}

// commonHead ports what getFormValue does for the arrowheads: what has none
// counts as if it had those of new arrows.
func (e *Editor) commonHead(n end) element.Arrowhead {
	common := e.heads[n]
	for i, el := range e.Selection() {
		head := e.heads[n]
		if el.Type == element.Arrow {
			head = headOf(el, n)
		}
		if i > 0 && head != common {
			return ""
		}
		common = head
	}
	return common
}

// SetArrowhead changes one end of the selected arrows, and of new ones. The
// other end stays as it is. A head of "" is none. It ports
// actionChangeArrowhead, which gives lines a head too that nobody sees.
func (e *Editor) SetArrowhead(atStart bool, head element.Arrowhead) {
	n := endEnd
	if atStart {
		n = startEnd
	}
	e.heads[n] = head
	e.revision++
	for _, el := range e.Selection() {
		if !el.IsLinear() || headOf(el, n) == head {
			continue
		}
		e.changeOne(el.ID, func(el *element.Element) { setHead(el, n, head) })
		if el.IsElbowArrow() {
			e.reroute(el.ID) // a head needs room
		}
	}
	if e.writing == nil && !e.busy() {
		e.capture()
	}
}
