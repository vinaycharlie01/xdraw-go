// Package tool holds the drawing tools and the rules for switching between
// them. It ports TOOLS and findShapeByKey of components/Tools.tsx, and the
// parts of App.tsx and actionDeselect.ts that change the active tool.
package tool

import (
	"slices"
	"strings"
)

// Type names a tool.
type Type string

// The tools, in the order in which their shortcuts are looked up.
const (
	Hand       Type = "hand"
	Selection  Type = "selection"
	Rectangle  Type = "rectangle"
	Diamond    Type = "diamond"
	Ellipse    Type = "ellipse"
	Arrow      Type = "arrow"
	Line       Type = "line"
	Freedraw   Type = "freedraw"
	Text       Type = "text"
	StickyNote Type = "stickynote"
	Image      Type = "image"
	Eraser     Type = "eraser"
	Frame      Type = "frame"
	Autoshape  Type = "autoshape"
	Embeddable Type = "embeddable"
	Laser      Type = "laser"
	BucketFill Type = "bucketfill"
	Lasso      Type = "lasso"
)

// Config describes a tool.
type Config struct {
	Type     Type
	Letters  []string // lower case; the first one is shown
	Shift    bool     // the letters need Shift
	Digit    string
	Fillable bool // its icon is filled while it is active
	Toggle   bool // activating it again returns to the tool before it
}

var configs = []Config{
	{Type: Hand, Letters: []string{"h"}, Toggle: true},
	{Type: Selection, Letters: []string{"v"}, Digit: "1", Fillable: true},
	{Type: Rectangle, Letters: []string{"r"}, Digit: "2", Fillable: true},
	{Type: Diamond, Letters: []string{"d"}, Digit: "3", Fillable: true},
	{Type: Ellipse, Letters: []string{"o"}, Digit: "4", Fillable: true},
	{Type: Arrow, Letters: []string{"a"}, Digit: "5", Fillable: true},
	{Type: Line, Letters: []string{"l"}, Digit: "6", Fillable: true},
	{Type: Freedraw, Letters: []string{"p", "x"}, Digit: "7"},
	{Type: Text, Letters: []string{"t"}, Digit: "8"},
	{Type: StickyNote, Letters: []string{"n"}},
	{Type: Image, Digit: "9"},
	{Type: Eraser, Letters: []string{"e"}, Digit: "0", Toggle: true},
	{Type: Frame, Letters: []string{"f"}},
	{Type: Autoshape, Letters: []string{"x"}, Shift: true},
	{Type: Embeddable},
	{Type: Laser, Letters: []string{"k"}},
	{Type: BucketFill, Letters: []string{"b"}},
	{Type: Lasso},
}

// Get returns the description of a tool, which is empty for an unknown one.
func Get(t Type) Config {
	i := slices.IndexFunc(configs, func(c Config) bool { return c.Type == t })
	if i < 0 {
		return Config{}
	}
	return configs[i]
}

// ByKey returns the tool with the shortcut. Capitals are the same as small
// letters, for Caps Lock; whether Shift is held is told by shift.
func ByKey(key string, shift bool) (Type, bool) {
	letter := strings.ToLower(key)
	for _, c := range configs {
		if c.Shift == shift && (c.Digit != "" && c.Digit == key || slices.Contains(c.Letters, letter)) {
			return c.Type, true
		}
	}
	return "", false
}
