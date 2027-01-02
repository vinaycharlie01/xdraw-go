package editor

import (
	"maps"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

// This ports actionElementLock.ts and UnlockPopup.tsx: locked elements can't be
// selected, but a click on one offers to unlock it.

const (
	// UnlockSize is the width and height of the button to unlock, in pixels.
	UnlockSize = 45.6
	unlockGap  = 12
)

// CanLock tells whether something is selected that ToggleElementLock changes.
func (e *Editor) CanLock() bool { return len(e.now.selected) > 0 }

// Locks tells whether ToggleElementLock locks what is selected. It unlocks that
// if one of the elements is locked.
func (e *Editor) Locks() bool {
	return all(e.Selection(), func(el *element.Element) bool { return !el.Locked })
}

// ToggleElementLock locks what is selected, or unlocks it. Several elements that
// are no group are a group while they are locked.
func (e *Editor) ToggleElementLock() {
	if e.occupied() || !e.CanLock() {
		return
	}
	e.toggleLock(e.moved(e.now.elements))
	e.capture()
}

func (e *Editor) toggleLock(ids map[string]bool) {
	var them []*element.Element
	for _, el := range e.now.elements {
		if ids[el.ID] {
			them = append(them, el)
		}
	}
	first := them[0]
	group := len(them) > 1 && slices.ContainsFunc(first.GroupIDs, func(g string) bool {
		return all(them, func(el *element.Element) bool { return in(el, g) })
	})
	if !all(them, func(el *element.Element) bool { return !el.Locked }) {
		e.unlock(ids)
		return
	}
	name := first.ID
	switch {
	case group:
		name = first.GroupIDs[len(first.GroupIDs)-1]
	case len(them) > 1:
		name = e.source.ID()
		e.now.together = maps.Clone(e.now.together)
		if e.now.together == nil {
			e.now.together = map[string]bool{}
		}
		e.now.together[name] = true
	}
	e.change(func(el *element.Element) bool {
		if !ids[el.ID] {
			return false
		}
		el.Locked = true
		if len(them) > 1 && !group {
			el.GroupIDs = append(slices.Clone(el.GroupIDs), name)
		}
		return true
	})
	e.selectOnly(nil)
	e.now.locked = name
	e.revision++
}

// unlock unlocks elements and selects them. They are no longer kept together.
func (e *Editor) unlock(ids map[string]bool) {
	selected, together := map[string]bool{}, maps.Clone(e.now.together)
	e.change(func(el *element.Element) bool {
		if !ids[el.ID] {
			return false
		}
		el.Locked = false
		el.GroupIDs = slices.DeleteFunc(slices.Clone(el.GroupIDs), func(g string) bool {
			if e.now.together[g] {
				delete(together, g)
			}
			return e.now.together[g]
		})
		if el.ContainerID == nil {
			selected[el.ID] = true
		}
		return true
	})
	e.now.together, e.now.locked = together, ""
	e.selectOnly(selected)
	e.revision++
}

// CanUnlockAll tells whether to offer that: there is something locked, and
// nothing selected.
func (e *Editor) CanUnlockAll() bool {
	return len(e.now.selected) == 0 && slices.ContainsFunc(e.now.elements, func(el *element.Element) bool { return el.Locked })
}

// UnlockAll unlocks all elements and selects them.
func (e *Editor) UnlockAll() {
	if e.occupied() || !e.CanUnlockAll() {
		return
	}
	ids := map[string]bool{}
	for _, el := range e.now.elements {
		if el.Locked {
			ids[el.ID] = true
		}
	}
	e.unlock(ids)
	e.now.together = nil
	e.capture()
}

// Clicked is the box around the locked element or group that was clicked, which
// Unlock unlocks.
func (e *Editor) Clicked() (element.Bounds, bool) {
	them := e.clickedLocked()
	if len(them) == 0 {
		return element.Bounds{}, false
	}
	return e.byID().CommonBounds(them), true
}

// UnlockButton is where the button that unlocks what was clicked has its top left
// corner, in pixels. It is above the left end of the box.
func (e *Editor) UnlockButton() (geom.Point, bool) {
	box, ok := e.Clicked()
	if !ok {
		return geom.Point{}, false
	}
	p := e.view.Pixel(geom.Point{box[0], box[1]})
	return geom.Point{p[0], p[1] - unlockGap - UnlockSize}, true
}

// UnlockButtonAt tells whether that button is at a place.
func (e *Editor) UnlockButtonAt(at geom.Point) bool {
	p, ok := e.UnlockButton()
	return ok && geom.IsWithinBounds(p, at, geom.Point{p[0] + UnlockSize, p[1] + UnlockSize})
}

func (e *Editor) clickedLocked() []*element.Element {
	if e.now.locked == "" {
		return nil
	}
	if el := e.find(e.now.locked); el != nil {
		return []*element.Element{el}
	}
	return members(e.now.elements, e.now.locked)
}

// Unlock unlocks what was clicked.
func (e *Editor) Unlock() {
	them := e.clickedLocked()
	if e.occupied() || len(them) == 0 {
		return
	}
	was := e.now.selected
	e.now.selected = setOf(them...)
	ids := e.moved(e.now.elements)
	e.now.selected = was
	e.toggleLock(ids)
	e.capture()
}

// lockedAt is the locked element that a click at a place is on, or nil if
// something else is there.
func (e *Editor) lockedAt(p geom.Point) *element.Element {
	m := e.byID()
	i := e.foremost(m, p, func(el *element.Element) bool { return el.Type != element.Text || m.Container(el) == nil })
	if i < 0 || !e.now.elements[i].Locked {
		return nil
	}
	return e.now.elements[i]
}

// selectedAt tells whether an element at a place is selected.
func (e *Editor) selectedAt(p geom.Point) bool {
	return len(e.now.selected) > 0 && slices.ContainsFunc(e.under(p), func(el *element.Element) bool { return e.now.selected[el.ID] })
}

func (e *Editor) forgetLocked() {
	if e.now.locked != "" {
		e.now.locked = ""
		e.revision++
	}
}

// clickLocked remembers the locked element that the pointer is released on.
func (e *Editor) clickLocked(at geom.Point) {
	p := e.view.Scene(at)
	if e.tools.Active.Type != tool.Selection && e.tools.Active.Type != tool.Lasso || e.box != nil || e.lasso != nil || e.dragging || e.pressedSelected {
		e.forgetLocked()
		return
	}
	el := e.lockedAt(p)
	if el == nil {
		e.forgetLocked()
		return
	}
	name := el.ID
	if n := len(el.GroupIDs); n > 0 {
		name = el.GroupIDs[n-1]
	}
	if e.now.locked != name {
		e.now.locked = name
		e.revision++
	}
}
