package tool

import "strings"

// Active is a tool in use.
type Active struct {
	Type     Type
	Locked   bool    // it stays active after drawing
	Previous *Active // what a toggle tool returns to
}

// State is which tool is active. Its methods return the next state.
type State struct {
	Active Active
	// Preferred is Selection or Lasso, whichever the person selects with.
	Preferred Type
}

// NewState returns the state of a new editor.
func NewState() State {
	return State{Active: Active{Type: Selection}, Preferred: Selection}
}

// Activate switches to a tool. A toggle tool remembers the one before it.
func (s State) Activate(t Type) State {
	next := Active{Type: t, Locked: s.Active.Locked, Previous: s.Active.Previous}
	if Get(t).Toggle && s.Active.Type != t {
		previous := s.Active
		next.Previous = &previous
	}
	s.Active = next
	return s
}

// Click activates the tool whose button was clicked. Clicking the active
// selection tool switches to the lasso, but only with a pointer: pressing the
// button with the keyboard doesn't.
func (s State) Click(t Type, pointer bool) State {
	switch {
	case s.Active.Type != t:
		return s.Activate(t)
	case t == Selection && pointer:
		return s.Activate(Lasso)
	}
	return s
}

// ToggleLock locks the active tool, or unlocks it and returns to selecting.
func (s State) ToggleLock() State {
	if s.Active.Locked {
		s.Active.Type = s.Preferred
	}
	s.Active.Locked = !s.Active.Locked
	return s
}

// back returns to what was active before a toggle tool, its lock included.
func (s State) back() State {
	if s.Active.Previous == nil {
		s.Active = Active{Type: s.Preferred, Locked: s.Active.Locked}
		return s
	}
	s.Active = Active{Type: s.Active.Previous.Type, Locked: s.Active.Previous.Locked}
	return s
}

// Key is a pressed key.
type Key struct {
	Name  string // as KeyboardEvent.key names it
	Shift bool
	Other bool // Ctrl, Alt or Meta is held
}

// Press applies a shortcut. It tells whether the key was one.
func (s State) Press(k Key) (State, bool) {
	if k.Name == "Escape" { // with or without other keys
		switch {
		case s.Active.Type == s.Preferred:
			return s, false
		case Get(s.Active.Type).Toggle:
			return s.back(), true
		}
		return s.Activate(s.Preferred), true
	}
	if k.Other {
		return s, false
	}
	t, ok := ByKey(k.Name, k.Shift)
	switch {
	case !ok && !k.Shift && strings.EqualFold(k.Name, "q"):
		return s.ToggleLock(), true
	case !ok:
		return s, false
	case t == Selection:
		t = s.Preferred
	}
	if t == s.Active.Type && Get(t).Toggle {
		return s.back(), true
	}
	return s.Activate(t), true
}
