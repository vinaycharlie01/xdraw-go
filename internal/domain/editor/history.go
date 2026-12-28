package editor

import (
	"maps"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// history holds the changes that can be undone, and the undone ones.
type history struct {
	// known is what the last step led to. Changes since then, such as with the
	// arrow keys, belong to the next step.
	known      content
	undo, redo []change
}

// change is a step from one content to another.
type change struct {
	elements map[string][2]*element.Element // before and after; nil if there is none
	selected map[string]bool                // whether it became selected, or stopped being so
	edited   [2]string                      // the line whose points are edited, before and after
	entered  [2]string                      // the group that is entered, before and after
	locked   [2]string                      // the locked element or group that was clicked
	together [2]map[string]bool             // the groups of what was locked together
}

func (c change) reversed() change {
	r := change{elements: make(map[string][2]*element.Element, len(c.elements)), selected: make(map[string]bool, len(c.selected)), edited: [2]string{c.edited[1], c.edited[0]}, entered: [2]string{c.entered[1], c.entered[0]},
		locked: [2]string{c.locked[1], c.locked[0]}, together: [2]map[string]bool{c.together[1], c.together[0]}}
	for id, pair := range c.elements {
		r.elements[id] = [2]*element.Element{pair[1], pair[0]}
	}
	for id, on := range c.selected {
		r.selected[id] = !on
	}
	return r
}

func between(a, b content) change {
	c := change{elements: map[string][2]*element.Element{}, selected: map[string]bool{}, edited: [2]string{a.edited, b.edited}, entered: [2]string{a.entered, b.entered},
		locked: [2]string{a.locked, b.locked}, together: [2]map[string]bool{a.together, b.together}}
	old := element.NewMap(a.elements)
	for _, el := range b.elements {
		if before := old[el.ID]; before != el {
			c.elements[el.ID] = [2]*element.Element{before, el}
		}
		delete(old, el.ID)
	}
	for id, el := range old {
		c.elements[id] = [2]*element.Element{el, nil}
	}
	for id := range b.selected {
		if !a.selected[id] {
			c.selected[id] = true
		}
	}
	for id := range a.selected {
		if !b.selected[id] {
			c.selected[id] = false
		}
	}
	return c
}

// capture ends a step.
func (e *Editor) capture() {
	if e.stepping {
		return
	}
	c := between(e.history.known, e.now)
	e.history.known = e.now
	if len(c.elements) == 0 && len(c.selected) == 0 && c.edited[0] == c.edited[1] && c.entered[0] == c.entered[1] &&
		c.locked[0] == c.locked[1] && maps.Equal(c.together[0], c.together[1]) {
		return
	}
	e.history.undo = append(e.history.undo, c)
	if len(c.elements) > 0 { // selecting something keeps what was undone
		e.history.redo = nil
	}
}

// Undo takes the last step back, and Redo makes it again.
func (e *Editor) Undo() { e.undo() }

// Redo makes the step again that was undone last.
func (e *Editor) Redo() { e.redo() }

func (e *Editor) undo() { e.travel(&e.history.undo, &e.history.redo, true) }
func (e *Editor) redo() { e.travel(&e.history.redo, &e.history.undo, false) }

// travel takes steps from one stack to the other, until one can be seen.
func (e *Editor) travel(from, to *[]change, back bool) {
	if e.busy() || e.writing != nil {
		return
	}
	e.dropLoose()
	for seen := false; !seen && len(*from) > 0; {
		last := len(*from) - 1
		c := (*from)[last]
		*from, *to = (*from)[:last], append(*to, c)
		if back {
			c = c.reversed()
		}
		seen = e.apply(c)
	}
	e.history.known = e.now
	if len(e.now.selected) > 0 && e.tools.Active.Type == tool.Eraser {
		next := e.tools
		next.Active = tool.Active{Type: tool.Selection, Locked: next.Active.Locked}
		e.use(next)
	}
}

// apply makes a change, and tells whether it can be seen.
func (e *Editor) apply(c change) bool {
	seen := false
	next := make([]*element.Element, 0, len(e.now.elements)+len(c.elements))
	for _, el := range e.now.elements {
		pair, ok := c.elements[el.ID]
		if !ok {
			next = append(next, el)
			continue
		}
		seen = true
		if pair[1] != nil {
			next = append(next, e.touch(restored(el, pair[1])))
		}
	}
	there := setOf(e.now.elements...)
	for id, pair := range c.elements {
		if pair[1] != nil && !there[id] {
			el := *pair[1]
			next, seen = append(next, e.touch(&el)), true
		}
	}
	slices.SortStableFunc(next, func(a, b *element.Element) int {
		if a.Index == nil || b.Index == nil {
			return 0
		}
		return strings.Compare(*a.Index, *b.Index)
	})
	e.now.elements = next

	there = setOf(next...)
	selected := map[string]bool{}
	for id := range e.now.selected {
		selected[id] = there[id]
	}
	for id, on := range c.selected {
		seen = seen || there[id] && selected[id] != on
		selected[id] = on && there[id]
	}
	for id, on := range selected {
		if !on {
			delete(selected, id)
		}
	}
	e.selectOnly(selected)
	if to := c.edited[1]; to != c.edited[0] {
		seen = true
		e.now.edited, e.picking = "", picking{}
		if selected[to] {
			e.now.edited = to
		}
	}
	if to := c.entered[1]; to != c.entered[0] {
		seen, e.now.entered = true, ""
		if len(members(next, to)) > 0 {
			e.now.entered = to
		}
	}
	if c.locked[0] != c.locked[1] {
		seen = seen || e.now.locked != c.locked[1]
		e.now.locked = c.locked[1]
	}
	if !maps.Equal(c.together[0], c.together[1]) {
		seen, e.now.together = true, c.together[1]
	}
	e.revision++
	return seen
}

// restored returns an element as it was, in a version after the current one.
func restored(current, was *element.Element) *element.Element {
	c := *was
	c.Version = current.Version
	return &c
}

// CanUndo tells whether there is a step to undo.
func (e *Editor) CanUndo() bool { return len(e.history.undo) > 0 }

// CanRedo tells whether there is a step to redo.
func (e *Editor) CanRedo() bool { return len(e.history.redo) > 0 }
