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

// Reorder moves the selected elements up or down.
func (e *Editor) Reorder(d Direction) {
	ids := e.moved(e.now.elements)
	if len(ids) == 0 || e.busy() {
		return
	}
	var moving, rest []*element.Element
	at := 0 // among the rest
	for _, el := range e.now.elements {
		if ids[el.ID] {
			moving = append(moving, el)
			if d == Forward || len(moving) == 1 {
				at = len(rest)
			}
		} else {
			rest = append(rest, el)
		}
	}
	switch d {
	case ToBack:
		at = 0
	case Backward:
		at--
	case Forward:
		at++
	case ToFront:
		at = len(rest)
	}
	next := slices.Insert(slices.Clone(rest), int(geom.Clamp(float64(at), 0, float64(len(rest)))), moving...)
	if slices.Equal(next, e.now.elements) {
		return
	}
	e.order(next, ids)
	e.capture()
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
		for _, g := range el.GroupIDs {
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
		c.GroupIDs = make([]string, len(el.GroupIDs))
		for i, g := range el.GroupIDs {
			c.GroupIDs[i] = groups[g]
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
	for _, block := range blocks(originals) {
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
func blocks(elements []*element.Element) [][]*element.Element {
	m, places := element.NewMap(elements), map[string]int{}
	var out [][]*element.Element
	for _, el := range elements {
		of := el
		if container := m.Container(of); container != nil {
			of = container
		}
		name := of.ID
		switch frame := m.ContainingFrame(of); {
		case len(of.GroupIDs) > 0:
			name = of.GroupIDs[len(of.GroupIDs)-1]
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

// Group makes the selected elements one, for selecting them.
func (e *Editor) Group() {
	if len(e.now.selected) < 2 || e.busy() {
		return
	}
	id, ids := e.source.ID(), e.moved(e.now.elements)
	e.change(func(el *element.Element) bool {
		if ids[el.ID] {
			el.GroupIDs = append(slices.Clip(el.GroupIDs), id)
		}
		return ids[el.ID]
	})
	e.capture()
}

// Ungroup undoes the last Group of the selected elements.
func (e *Editor) Ungroup() {
	if e.busy() {
		return
	}
	ids := e.moved(e.now.elements)
	e.change(func(el *element.Element) bool {
		if !ids[el.ID] || len(el.GroupIDs) == 0 {
			return false
		}
		el.GroupIDs = slices.Clone(el.GroupIDs[:len(el.GroupIDs)-1])
		return true
	})
	e.capture()
}
