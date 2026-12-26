package diagram

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
)

// This file lets people, and models quoting them, use everyday words: names
// instead of ids, "light blue" instead of a hex code, "box" or "decision"
// instead of a shape type.

var colorWords = map[string]string{
	"grey": "gray", "cyan": "teal", "turquoise": "teal", "mint": "teal", "aqua": "teal",
	"violet": "purple", "lavender": "purple", "magenta": "pink", "rose": "pink",
	"lime": "green", "gold": "yellow", "amber": "orange", "crimson": "red", "navy": "blue", "sky": "blue",
}

var shapeWords = map[string]element.Type{
	"box": element.Rect, "square": element.Rect, "rect": element.Rect, "card": element.Rect, "process": element.Rect,
	"circle": element.Ellipse, "oval": element.Ellipse, "round": element.Ellipse, "start": element.Ellipse, "end": element.Ellipse,
	"rhombus": element.Diamond, "decision": element.Diamond, "condition": element.Diamond, "question": element.Diamond,
	"note": element.StickyNote, "sticky": element.StickyNote, "sticky note": element.StickyNote, "postit": element.StickyNote, "label": element.Text,
}

var directionWords = map[string]string{
	"td": DirectionDown, "tb": DirectionDown, "down": DirectionDown, "top to bottom": DirectionDown, "vertical": DirectionDown,
	"bt": DirectionUp, "up": DirectionUp, "bottom to top": DirectionUp,
	"lr": DirectionRight, "right": DirectionRight, "left to right": DirectionRight, "horizontal": DirectionRight,
	"rl": DirectionLeft, "left": DirectionLeft, "right to left": DirectionLeft,
}

var styleWords = map[string]string{
	"solid": "solid", "normal": "solid", "dashed": "dashed", "dash": "dashed", "dotted": "dotted", "dots": "dotted", "dot": "dotted",
}

// plain lowercases s and treats hyphens, underscores and runs of spaces alike.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("-", " ", "_", " ").Replace(strings.ToLower(s))), " ")
}

func word(words map[string]string, s string) string {
	if w, ok := words[plain(s)]; ok {
		return w
	}
	return s
}

// ShapeNamed is the type of element that people mean by a word, or the word
// itself.
func ShapeNamed(s string) element.Type {
	if t, ok := shapeWords[plain(s)]; ok {
		return t
	}
	return element.Type(plain(s))
}

// colorName returns the palette name for a description such as "Light Blue",
// or "".
func colorName(s string) string {
	name := plain(s)
	for _, shade := range []string{"light ", "dark ", "pale ", "bright ", "pastel "} {
		name = strings.TrimPrefix(name, shade)
	}
	name = word(colorWords, name)
	if _, ok := palette[name]; ok {
		return name
	}
	return ""
}

var reHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?$`)

// didYouMean returns a hint naming the closest option, or "".
func didYouMean(s string, options []string) string {
	if best := closest(s, options); best != "" {
		return fmt.Sprintf("; did you mean %q?", best)
	}
	return ""
}

func closest(s string, options []string) string {
	want := plain(s)
	best, bestDistance := "", 3
	for _, o := range options {
		have := plain(o)
		// Short words are all close to each other, so allow fewer typos there.
		limit := min(2, max(len(want), len(have))/4)
		if d := editDistance(want, have); d <= limit && d < bestDistance {
			best, bestDistance = o, d
		}
	}
	return best
}

// maxCompared bounds the length of words that are checked for typos.
const maxCompared = 64

// editDistance counts the typos between a and b.
func editDistance(a, b string) int {
	x, y := []rune(a), []rune(b)
	if len(x) > maxCompared || len(y) > maxCompared {
		return maxCompared
	}
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i, r := range x {
		diagonal := row[0]
		row[0] = i + 1
		for j, q := range y {
			cost := diagonal
			if r != q {
				cost = min(diagonal, row[j], row[j+1]) + 1
			}
			diagonal, row[j+1] = row[j+1], cost
		}
	}
	return row[len(y)]
}

func unknownColor(s string) error {
	return fmt.Errorf("unknown color %q%s; use %s, or a hex code such as #a5d8ff", s, strings.TrimSuffix(didYouMean(s, Colors), "?"), strings.Join(Colors, ", "))
}

// friendly returns a copy of g in the exact terms Layout needs. Edges and
// groups may use labels instead of ids, and may name nodes that were not
// listed: those are added.
func (g *Graph) friendly() (*Graph, error) {
	out := *g
	out.Direction = word(directionWords, g.Direction)
	out.Nodes, out.Edges, out.Groups = slices.Clone(g.Nodes), slices.Clone(g.Edges), slices.Clone(g.Groups)
	groups, all := map[string]string{}, map[string]string{}
	for _, gr := range out.Groups {
		groups[gr.ID] = gr.Label
	}
	maps.Copy(all, groups)
	for i, n := range out.Nodes {
		if n.Group != "" {
			id, err := named(groups, "group", n.Group)
			if err != nil {
				return nil, err
			}
			if _, ok := groups[id]; !ok {
				groups[id], all[id] = "", ""
				out.Groups = append(out.Groups, Group{ID: id})
			}
			out.Nodes[i].Group = id
		}
		all[n.ID] = n.Label
		out.Nodes[i].Shape = ShapeNamed(string(n.Shape))
		if n.Color == "" {
			continue
		}
		switch name := colorName(n.Color); {
		case name != "":
			out.Nodes[i].Color = name
		case reHexColor.MatchString(n.Color):
			out.Nodes[i].Color, out.Nodes[i].Fill, out.Nodes[i].Stroke = "", n.Color, "#1e1e1e"
		default:
			return nil, unknownColor(n.Color)
		}
	}
	for i := range out.Edges {
		e := &out.Edges[i]
		e.Style = word(styleWords, e.Style)
		for _, end := range []*string{&e.From, &e.To} {
			if *end == "" {
				return nil, fmt.Errorf("edge %d is missing where it starts or ends; give both from and to", i+1)
			}
			id, err := named(all, "box", *end)
			if err != nil {
				return nil, err
			}
			if _, ok := all[id]; !ok {
				all[id] = ""
				out.Nodes = append(out.Nodes, Node{ID: id})
			}
			*end = id
		}
	}
	return &out, nil
}

// named returns the id ref stands for among ids and their labels, or ref
// itself when it is a new name. A likely typo is an error.
func named(known map[string]string, what, ref string) (string, error) {
	if _, ok := known[ref]; ok {
		return ref, nil
	}
	var found []string
	names := make([]string, 0, 2*len(known))
	for id, label := range known {
		names = append(names, id, label)
		if plain(id) == plain(ref) || plain(label) == plain(ref) {
			found = append(found, id)
		}
	}
	slices.Sort(found)
	slices.Sort(names)
	switch len(found) {
	case 0:
		if hint := didYouMean(ref, names); hint != "" {
			return "", fmt.Errorf("there is no %s called %q%s If it is a new one, add it to the list", what, ref, hint)
		}
		return ref, nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("%d of the listed items are called %q; use the id: %s", len(found), ref, strings.Join(found, ", "))
}

// Paint returns the colors for a word such as "light blue", or a color as CSS
// writes it: that to fill shapes with, and the one for strokes.
func Paint(s string) (fill, stroke string, err error) {
	if name := colorName(s); name != "" {
		return palette[name].fill, palette[name].stroke, nil
	}
	if c := color.Parse(s); s == transparent || c.Valid() {
		return s, s, nil
	}
	return "", "", unknownColor(s)
}

const transparent = "transparent"
