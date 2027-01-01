package ui

import "github.com/egoist/mygo/ui"

// special are the keys that don't type a letter, as KeyboardEvent.key names
// them, which is how package editor knows them.
var special = map[ui.Key]string{
	ui.KeyEnter: "Enter", ui.KeyEscape: "Escape", ui.KeyBackspace: "Backspace", ui.KeyDelete: "Delete", ui.KeySpace: " ",
	ui.KeyLeft: "ArrowLeft", ui.KeyRight: "ArrowRight", ui.KeyUp: "ArrowUp", ui.KeyDown: "ArrowDown",
	ui.KeyMinus: "-", ui.KeyEqual: "=", ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyQuote: "'",
}

// keyName returns the name of a key, or "" if nothing uses it.
func keyName(k ui.KeyEvent) string {
	switch {
	case k.Key >= ui.KeyA && k.Key <= ui.KeyZ:
		return string(rune('a' + k.Key - ui.KeyA))
	case k.Key >= ui.Key0 && k.Key <= ui.Key9:
		if k.Mods&ui.Shift != 0 {
			return string(")!@#$%^&*("[k.Key-ui.Key0])
		}
		return string(rune('0' + k.Key - ui.Key0))
	}
	return special[k.Key]
}
