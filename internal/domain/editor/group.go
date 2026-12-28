package editor

import (
	"maps"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// The groups of an element are named from the inside out. One of them can be
// entered: then what is directly in it is selected one by one, and not the
// whole group. It ports App.selection.ts and groups.ts.

// in tells whether an element is in a group.
func in(el *element.Element, group string) bool {
	return group != "" && slices.Contains(el.GroupIDs, group)
}

// selectable are the groups of an element that can be selected: those inside
// of the one that is entered.
func (e *Editor) selectable(el *element.Element) []string {
	if i := slices.Index(el.GroupIDs, e.now.entered); i >= 0 && e.now.entered != "" {
		return el.GroupIDs[:i]
	}
	return el.GroupIDs
}

// groupOf is the group that a click on an element selects, or "".
func (e *Editor) groupOf(el *element.Element) string {
	if groups := e.selectable(el); len(groups) > 0 {
		return groups[len(groups)-1]
	}
	return ""
}

// members are the elements of a group.
func members(elements []*element.Element, group string) []*element.Element {
	var out []*element.Element
	for _, el := range elements {
		if in(el, group) {
			out = append(out, el)
		}
	}
	return out
}

// grouped adds the other elements of the groups to a selection.
func (e *Editor) grouped(ids map[string]bool) map[string]bool {
	out, groups := without(ids, nil), map[string]bool{}
	for _, el := range e.now.elements {
		if ids[el.ID] {
			groups[e.groupOf(el)] = true
		}
	}
	delete(groups, "")
	if len(groups) == 0 {
		return out
	}
	for _, el := range e.now.elements {
		if el.ContainerID == nil && slices.ContainsFunc(el.GroupIDs, func(g string) bool { return groups[g] }) {
			out[el.ID] = true
		}
	}
	return out
}

// SelectedGroups are the groups that are selected as a whole, by the element
// that is lowest. One of a single element is none.
func (e *Editor) SelectedGroups() []string {
	var out []string
	for _, el := range e.Selection() {
		if g := e.groupOf(el); g != "" && !slices.Contains(out, g) && len(members(e.now.elements, g)) > 1 {
			out = append(out, g)
		}
	}
	return out
}

// Outline is the border around a group.
type Outline struct {
	Box    element.Bounds
	Locked bool
}

// Outlines are the borders around the selected groups and the entered one, and
// alone are the selected elements that need a border of their own.
func (e *Editor) Outlines() (groups []Outline, alone []*element.Element) {
	m, names := e.byID(), e.SelectedGroups()
	for _, el := range e.Selection() {
		if !slices.Contains(names, e.groupOf(el)) {
			alone = append(alone, el)
		}
	}
	if e.now.entered != "" {
		names = append(names, e.now.entered)
	}
	for _, name := range names {
		if of := members(e.now.elements, name); len(of) > 0 {
			groups = append(groups, Outline{Box: m.CommonBounds(of), Locked: slices.ContainsFunc(of, func(el *element.Element) bool { return el.Locked })})
		}
	}
	return groups, alone
}

// enterGroup selects one element of a group, or one group in it.
func (e *Editor) enterGroup(group string, el *element.Element) {
	e.now.entered = group
	e.selectOnly(e.grouped(setOf(el)))
	e.revision++
}

// single selects an element itself, whatever groups it is in, and enters the
// innermost of them.
func (e *Editor) single(el *element.Element) {
	group := ""
	if len(el.GroupIDs) > 0 {
		group = el.GroupIDs[0]
	}
	e.now.entered = group
	e.selectOnly(setOf(el))
	e.revision++
}

// leave goes from the entered group to the one around it, and selects what has
// been selected in it. It ports actionDeselect.
func (e *Editor) leave() {
	around := ""
	for _, el := range e.Selection() {
		if i := slices.Index(el.GroupIDs, e.now.entered); i >= 0 && i+1 < len(el.GroupIDs) {
			around = el.GroupIDs[i+1]
			break
		}
	}
	e.now.entered = around
	e.selectOnly(e.grouped(e.now.selected))
	e.revision++
}

// boxingOver selects what is in a box that starts with Ctrl on an element, or
// on the selection if hit is nil: the elements themselves, as the innermost
// group is entered. What it starts on is selected only as long as there is
// nothing in the box. It ports handleBoxSelectionOnPointerMove.
func (e *Editor) boxingOver(at, from geom.Point, hit *element.Element, added bool) gesture {
	dragged := false
	move := func(to geom.Point, m Modifiers) {
		if !dragged && geom.Distance(at, to) < quickDrag {
			return
		}
		dragged = true
		ids := map[string]bool{}
		switch {
		case m.Shift || len(e.now.selected) == 0:
			ids = without(e.now.selected, nil)
		case hit != nil:
			ids = e.grouped(setOf(hit))
		}
		found := e.boxed(from, e.view.Scene(to))
		maps.Copy(ids, found)
		if hit != nil {
			if ids[hit.ID] = true; len(found) > 0 {
				delete(ids, hit.ID)
			}
		}
		e.selectOnly(e.grouped(ids))
	}
	return gesture{move: move, up: func(_ geom.Point, m Modifiers) {
		e.box = nil
		switch {
		case dragged || added:
		case hit == nil:
			e.selectOnly(nil)
		case m.Shift:
			e.selectOnly(without(e.now.selected, setOf(hit)))
		}
		e.capture()
	}}
}

// CanGroup tells whether the selected elements can be made a group.
func (e *Editor) CanGroup() bool {
	selected := e.Selection()
	if len(selected) < 2 {
		return false
	}
	for _, el := range selected {
		if el.FrameID != nil && e.now.selected[*el.FrameID] {
			return false
		}
	}
	return !slices.ContainsFunc(e.selectable(selected[0]), func(g string) bool {
		return !slices.ContainsFunc(selected, func(el *element.Element) bool { return !in(el, g) })
	})
}

// Group makes the selected elements one, for selecting them.
func (e *Editor) Group() {
	if e.busy() || !e.CanGroup() {
		return
	}
	id, ids := e.source.ID(), e.moved(e.now.elements)
	frame, mixed := e.Selection()[0].FrameID, false
	for _, el := range e.Selection() {
		mixed = mixed || !sameFrame(el.FrameID, frame)
	}
	e.change(func(el *element.Element) bool {
		if ids[el.ID] {
			if mixed {
				el.FrameID = nil // a group is in one frame or in none
			}
			at := len(e.selectable(el))
			el.GroupIDs = slices.Insert(slices.Clone(el.GroupIDs), at, id)
		}
		return ids[el.ID]
	})
	e.gather(ids)
	e.capture()
}

// gather puts elements right below the topmost of them.
func (e *Editor) gather(ids map[string]bool) {
	var below, together, above []*element.Element
	for _, el := range e.now.elements {
		if ids[el.ID] {
			together, below, above = append(together, el), append(below, above...), nil
		} else {
			above = append(above, el)
		}
	}
	if next := slices.Concat(below, together, above); !slices.Equal(next, e.now.elements) {
		e.order(next, ids)
	}
}

// CanUngroup tells whether a group is selected.
func (e *Editor) CanUngroup() bool { return len(e.SelectedGroups()) > 0 }

// Ungroup undoes the last Group of the selected elements.
func (e *Editor) Ungroup() {
	groups := e.SelectedGroups()
	if e.busy() || len(groups) == 0 {
		return
	}
	e.change(func(el *element.Element) bool {
		left := slices.DeleteFunc(slices.Clone(el.GroupIDs), func(g string) bool { return slices.Contains(groups, g) })
		if len(left) == len(el.GroupIDs) {
			return false
		}
		el.GroupIDs = left
		return true
	})
	e.capture()
}

// afterDeleting selects the lowest of what is left of the group in which
// something was deleted, or of the one around it if that is a single element. It
// ports the end of deleteSelectedElements.
func (e *Editor) afterDeleting(group string) {
	left := members(e.now.elements, group)
	if len(left) == 0 {
		return
	}
	e.now.entered = group
	if len(left) == 1 {
		e.now.entered = ""
		if i := slices.Index(left[0].GroupIDs, group); i+1 < len(left[0].GroupIDs) {
			if around := members(e.now.elements, left[0].GroupIDs[i+1]); len(around) > 1 {
				e.now.entered, left = left[0].GroupIDs[i+1], around
			}
		}
	}
	e.selectOnly(setOf(left[0]))
}

// picks names what a click on an element selects: its group or itself.
func (e *Editor) picks(el *element.Element) string {
	if g := e.groupOf(el); g != "" {
		return g
	}
	return el.ID
}

// cyclable is what is selected if that is one group or element, or "".
func (e *Editor) cyclable() string {
	if e.Edited() != nil {
		return ""
	}
	unit := ""
	for _, el := range e.Selection() {
		if u := e.picks(el); unit == "" || u == unit {
			unit = u
		} else {
			return ""
		}
	}
	return unit
}

// Cycles tells whether a click selects what lies beneath, as Alt is held.
func (e *Editor) Cycles() bool {
	return e.held == Modifiers{Alt: true} && e.tools.Active.Type == tool.Selection && e.writing == nil && !e.dragging && e.cyclable() != ""
}

// beneath is what an Alt+click selects: what lies below the selected element or
// group at a place, or the topmost after the last. It is nil if what is
// selected isn't there. It ports getSelectionCycleTarget.
func (e *Editor) beneath(p geom.Point) *element.Element {
	selected := e.cyclable()
	if selected == "" {
		return nil
	}
	var units []string
	first := map[string]*element.Element{}
	for _, el := range slices.Backward(e.under(p)) {
		if e.now.entered != "" && !in(el, e.now.entered) {
			continue
		}
		if u := e.picks(el); first[u] == nil {
			units, first[u] = append(units, u), el
		}
	}
	i := slices.Index(units, selected)
	if i < 0 {
		return nil
	}
	return first[units[(i+1)%len(units)]]
}

func sameFrame(a, b *string) bool { return a == b || a != nil && b != nil && *a == *b }

// leaveGroups takes elements out of the entered group and of those around it, as
// they go to another frame than the others. A group of one is none any more.
func (e *Editor) leaveGroups(ids map[string]bool) {
	entered := e.now.entered
	e.change(func(el *element.Element) bool {
		i := slices.Index(el.GroupIDs, entered)
		if !ids[el.ID] || i < 0 {
			return false
		}
		el.GroupIDs = slices.Clone(el.GroupIDs[:i])
		return true
	})
	count := map[string]int{}
	for _, el := range e.now.elements {
		if n := len(el.GroupIDs); n > 0 {
			count[el.GroupIDs[n-1]]++
		}
	}
	e.change(func(el *element.Element) bool {
		n := len(el.GroupIDs)
		if n == 0 || count[el.GroupIDs[n-1]] > 1 {
			return false
		}
		el.GroupIDs = []string{}
		return true
	})
	e.now.entered = ""
	e.revision++
}
