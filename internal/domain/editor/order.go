package editor

import (
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/fracindex"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// duplicateBy is how far a copy is from the original.
const duplicateBy = 10

// insertBelow puts an element, new or not, right below another one.
func (e *Editor) insertBelow(id string, el *element.Element) {
	rest := slices.DeleteFunc(slices.Clone(e.now.elements), func(other *element.Element) bool { return other.ID == el.ID })
	i := slices.IndexFunc(rest, func(other *element.Element) bool { return other.ID == id })
	e.order(slices.Insert(rest, max(i, 0), el), map[string]bool{el.ID: true})
}

// order sets the elements in a new order, in which some have moved.
func (e *Editor) order(next []*element.Element, moved map[string]bool) {
	index := func(i int) string {
		if i < 0 || i >= len(next) || next[i].Index == nil {
			return ""
		}
		return *next[i].Index
	}
	for i := 0; i < len(next); {
		if !moved[next[i].ID] {
			i++
			continue
		}
		end := i
		for end < len(next) && moved[next[end].ID] {
			end++
		}
		if keys, err := fracindex.NBetween(index(i-1), index(end), end-i); err == nil {
			for j, key := range keys {
				el := *next[i+j]
				el.Index = &key
				next[i+j] = e.touch(&el)
			}
		}
		i = end
	}
	e.now.elements = next
	e.highest = max(e.highest, index(len(next)-1))
	e.revision++
}

// Direction is where elements go among the others.
type Direction int

// The directions.
const (
	ToBack Direction = iota
	Backward
	Forward
	ToFront
)

// Reorder moves the selected elements up or down, within the entered group if
// there is one. It ports zindex.ts.
func (e *Editor) Reorder(d Direction) {
	ids := e.moved(e.now.elements)
	if len(ids) == 0 || e.busy() {
		return
	}
	next := e.now.elements
	if d == Backward || d == Forward {
		next = e.byOne(next, ids, d)
	} else {
		var frames []string // whose elements move, but not the frames themselves
		inFrame, rest := map[string]map[string]bool{}, map[string]bool{}
		for _, el := range next {
			switch {
			case !ids[el.ID]:
			case el.FrameID == nil || ids[*el.FrameID]:
				rest[el.ID] = true
			default:
				if inFrame[*el.FrameID] == nil {
					frames, inFrame[*el.FrameID] = append(frames, *el.FrameID), map[string]bool{}
				}
				inFrame[*el.FrameID][el.ID] = true
			}
		}
		for _, frame := range frames {
			next = e.toEnd(next, inFrame[frame], d, frame)
		}
		next = e.toEnd(next, rest, d, "")
	}
	if slices.Equal(next, e.now.elements) {
		return
	}
	e.order(next, ids)
	e.capture()
}

// toEnd moves elements below or above all others of their frame or of the
// entered group. It ports shiftElementsToEnd.
func (e *Editor) toEnd(elements []*element.Element, ids map[string]bool, d Direction, frame string) []*element.Element {
	low, high := 0, len(elements)
	within := func(el *element.Element) bool { return true }
	switch {
	case frame != "":
		within = func(el *element.Element) bool { return el.ID == frame || el.FrameID != nil && *el.FrameID == frame }
	case e.now.entered != "":
		within = func(el *element.Element) bool { return in(el, e.now.entered) }
	}
	for low < high && !within(elements[low]) {
		low++
	}
	for low < high && !within(elements[high-1]) {
		high--
	}
	var moving, rest []*element.Element
	for _, el := range elements[low:high] {
		if ids[el.ID] {
			moving = append(moving, el)
		} else {
			rest = append(rest, el)
		}
	}
	if len(moving) != len(ids) {
		return elements // some are elsewhere
	}
	if d == ToBack {
		return slices.Concat(elements[:low], moving, rest, elements[high:])
	}
	return slices.Concat(elements[:low], rest, moving, elements[high:])
}

// byOne moves each run of elements past what is next to it. It ports
// shiftElementsByOne.
func (e *Editor) byOne(elements []*element.Element, ids map[string]bool, d Direction) []*element.Element {
	var runs [][2]int // from the first up to the one after the last
	for i, el := range elements {
		switch n := len(runs); {
		case !ids[el.ID]:
		case n > 0 && runs[n-1][1] == i:
			runs[n-1][1]++
		default:
			runs = append(runs, [2]int{i, i + 1})
		}
	}
	if d == Forward {
		slices.Reverse(runs)
	}
	for _, run := range runs {
		from, to := run[0], run[1]
		edge := from
		if d == Forward {
			edge = to - 1
		}
		frame := ""
		if el := elements[edge]; el.FrameID != nil && !slices.ContainsFunc(elements[from:to], func(el *element.Element) bool {
			return el.FrameID != nil && ids[*el.FrameID]
		}) {
			frame = *el.FrameID
		}
		switch past := e.neighbor(elements, edge, d, frame); {
		case past < 0:
		case past < from:
			elements = slices.Concat(elements[:past], elements[from:to], elements[past:from], elements[to:])
		case past >= to:
			elements = slices.Concat(elements[:from], elements[to:past+1], elements[from:to], elements[past+1:])
		}
	}
	return elements
}

// neighbor is the place of the last element to go past when the one at a place
// moves by one, or -1. A label, a group and a frame are gone past as a whole. It
// ports getTargetIndex.
func (e *Editor) neighbor(elements []*element.Element, at int, d Direction, frame string) int {
	step := map[Direction]int{Backward: -1, Forward: 1}[d]
	i := at + step
	for ; i >= 0 && i < len(elements); i += step {
		el := elements[i]
		if frame != "" && (el.FrameID == nil || *el.FrameID != frame) || frame == "" && e.now.entered != "" && !in(el, e.now.entered) {
			continue
		}
		break
	}
	if i < 0 || i >= len(elements) {
		return -1
	}
	next := elements[i]
	// farthest is the last in the direction of those that belong together
	farthest := func(belongs func(el *element.Element) bool) int {
		if d == Backward {
			return slices.IndexFunc(elements, belongs)
		}
		for j, el := range slices.Backward(elements) {
			if belongs(el) {
				return j
			}
		}
		return i
	}
	labelled := func(el *element.Element) bool {
		return el == next || el.ContainerID != nil && *el.ContainerID == next.ID || next.ContainerID != nil && *next.ContainerID == el.ID
	}
	if e.now.entered != "" {
		if slices.Equal(elements[at].GroupIDs, next.GroupIDs) {
			return farthest(labelled)
		}
		if !in(next, e.now.entered) {
			return -1
		}
	}
	if of := next.FrameID; frame == "" && (of != nil || next.IsFrameLike()) {
		id := next.ID
		if of != nil {
			id = *of
		}
		return farthest(func(el *element.Element) bool { return el.ID == id || el.FrameID != nil && *el.FrameID == id })
	}
	if group := e.groupOf(next); group != "" {
		return farthest(func(el *element.Element) bool { return in(el, group) })
	}
	return farthest(labelled)
}

func (e *Editor) busy() bool { return e.line != nil || e.Pressed() }

// Duplicate copies the selected elements next to them.
func (e *Editor) Duplicate() { e.DuplicateBy(geom.Vector{duplicateBy, duplicateBy}) }

// DuplicateBy copies the selected elements, and says how far away to.
func (e *Editor) DuplicateBy(by geom.Vector) {
	if len(e.now.selected) == 0 || e.busy() {
		return
	}
	if e.Edited() != nil {
		e.doublePoints()
		return
	}
	e.duplicate(by)
	e.capture()
}

func (e *Editor) duplicate(by geom.Vector) {
	ids := e.moved(e.now.elements)
	var copies []*element.Element
	for _, el := range e.now.elements {
		if ids[el.ID] {
			copies = append(copies, el)
		}
	}
	e.insertCopies(copies, by)
}

// insertCopies adds copies of elements above the originals, or on top, and
// selects them.
func (e *Editor) insertCopies(originals []*element.Element, by geom.Vector) {
	names, groups := map[string]string{}, map[string]string{}
	for _, el := range originals {
		names[el.ID] = e.source.ID()
		for _, g := range e.selectable(el) {
			if groups[g] == "" {
				groups[g] = e.source.ID()
			}
		}
	}
	rename := func(id *string) *string {
		if id == nil {
			return nil
		}
		if name, ok := names[*id]; ok {
			return &name
		}
		if e.find(*id) != nil { // such as the frame it stays in
			return id
		}
		return nil
	}
	bind := func(b *element.Binding) *element.Binding {
		if b == nil || names[b.ElementID] == "" {
			return nil
		}
		c := *b
		c.ElementID = names[b.ElementID]
		return &c
	}
	copies := map[string]*element.Element{}
	added, selected := map[string]bool{}, map[string]bool{}
	for _, el := range originals {
		c := *el
		c.ID, c.Seed, c.X, c.Y = names[el.ID], e.source.Random(), el.X+by[0], el.Y+by[1]
		c.FrameID, c.ContainerID = rename(el.FrameID), rename(el.ContainerID)
		c.StartBinding, c.EndBinding = bind(el.StartBinding), bind(el.EndBinding)
		c.GroupIDs = slices.Clone(el.GroupIDs) // those around it stay
		for i := range e.selectable(el) {
			c.GroupIDs[i] = groups[el.GroupIDs[i]]
		}
		if el.BoundElements != nil {
			c.BoundElements = []element.BoundElement{}
			for _, b := range el.BoundElements {
				if name := names[b.ID]; name != "" {
					c.BoundElements = append(c.BoundElements, element.BoundElement{ID: name, Type: b.Type})
				}
			}
		}
		e.document.copied(c.ID, el.ID)
		copies[el.ID] = &c
		added[c.ID] = true
		selected[c.ID] = c.ContainerID == nil && (c.FrameID == nil || !added[*c.FrameID])
	}
	next := slices.Clone(e.now.elements)
	for _, block := range e.blocks(originals) {
		last, above := block[len(block)-1].ID, make([]*element.Element, 0, len(block))
		for _, el := range block {
			above = append(above, copies[el.ID])
		}
		at := slices.IndexFunc(next, func(el *element.Element) bool { return el.ID == last })
		if at < 0 {
			at = len(next) - 1
		}
		next = slices.Insert(next, at+1, above...)
	}
	e.order(next, added)
	for id := range added {
		if el := e.find(id); el.IsElbowArrow() {
			e.reroute(id)
		}
	}
	for id, on := range selected {
		if !on {
			delete(selected, id)
		}
	}
	e.selectOnly(selected)
}

// blocks are the elements that stay together when they are copied: a group, a
// frame with what is in it, and a shape with its label.
func (e *Editor) blocks(elements []*element.Element) [][]*element.Element {
	m, places := element.NewMap(elements), map[string]int{}
	var out [][]*element.Element
	for _, el := range elements {
		of := el
		if container := m.Container(of); container != nil {
			of = container
		}
		name := of.ID
		switch frame := m.ContainingFrame(of); {
		case e.groupOf(of) != "":
			name = e.groupOf(of)
		case frame != nil:
			name = frame.ID
		}
		at, ok := places[name]
		if !ok {
			at = len(out)
			places[name] = at
			out = append(out, nil)
		}
		out[at] = append(out[at], el)
	}
	return out
}
