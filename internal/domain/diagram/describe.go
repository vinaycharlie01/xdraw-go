package diagram

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

// Item is an element as people see it: a shape with its label is one.
type Item struct {
	ID            string
	Type          element.Type
	Text          string
	Box           element.Bounds // around it, in whole pixels
	Stroke, Fill  string         // colors; Fill is "" if it has none
	Frame, Group  string         // ids, or ""
	Locked        bool
	Start, Finish string // of an arrow: the ids of what it is attached to
}

// Describe lists what is in a drawing, bottom to top.
func Describe(elements []*element.Element) []Item {
	m := element.NewMap(elements)
	items := make([]Item, 0, len(elements))
	for _, el := range elements {
		if m.Container(el) != nil {
			continue
		}
		it := Item{ID: el.ID, Type: el.Type, Text: TextOf(m, el), Box: m.Box(el), Stroke: el.StrokeColor, Locked: el.Locked}
		for i, x := range it.Box {
			it.Box[i] = math.Round(x)
		}
		if el.BackgroundColor != transparent && el.Type != element.Text {
			it.Fill = el.BackgroundColor
		}
		if el.FrameID != nil {
			it.Frame = *el.FrameID
		}
		if n := len(el.GroupIDs); n > 0 {
			it.Group = el.GroupIDs[n-1]
		}
		if el.StartBinding != nil {
			it.Start = el.StartBinding.ElementID
		}
		if el.EndBinding != nil {
			it.Finish = el.EndBinding.ElementID
		}
		items = append(items, it)
	}
	return items
}

// TextOf is what is written in an element, on it, or as its name.
func TextOf(m element.Map, el *element.Element) string {
	switch {
	case el.Type == element.Text:
		return el.OriginalText
	case el.IsFrameLike():
		if el.Name != nil {
			return *el.Name
		}
		return ""
	}
	if label := m.BoundText(el); label != nil {
		return label.OriginalText
	}
	return ""
}

var nouns = map[element.Type]string{
	element.StickyNote: "sticky note", element.FreeDraw: "freehand stroke", element.Embeddable: "web page",
	element.Iframe: "web page", element.MagicFrame: "frame",
}

// Contents says what is in a drawing, such as "2 rectangles and an arrow".
func Contents(items []Item) string {
	var kinds []string
	count := map[string]int{}
	for _, it := range items {
		noun := nouns[it.Type]
		if noun == "" {
			noun = string(it.Type)
		}
		if count[noun]++; count[noun] == 1 {
			kinds = append(kinds, noun)
		}
	}
	for i, noun := range kinds {
		switch n := count[noun]; {
		case n > 1:
			kinds[i] = fmt.Sprintf("%d %ss", n, noun)
		case strings.ContainsRune("aeiou", rune(noun[0])):
			kinds[i] = "an " + noun
		default:
			kinds[i] = "a " + noun
		}
	}
	switch n := len(kinds); n {
	case 0:
		return "nothing yet"
	case 1:
		return kinds[0]
	default:
		return strings.Join(kinds[:n-1], ", ") + " and " + kinds[n-1]
	}
}

// Find returns the id of the element that a person means: by its id, or by the
// text on it. The label of a shape stands for the shape.
func Find(elements []*element.Element, ref string) (string, error) {
	m := element.NewMap(elements)
	if el := m[ref]; el != nil {
		if shape := m.Container(el); shape != nil {
			return shape.ID, nil
		}
		return ref, nil
	}
	var found, names []string
	for _, el := range elements {
		if m.Container(el) != nil {
			continue
		}
		s := TextOf(m, el)
		if s == "" {
			continue
		}
		names = append(names, s)
		if plain(s) == plain(ref) {
			found = append(found, el.ID)
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("there is nothing called %q in this drawing%s", ref, didYouMean(ref, names))
	case 1:
		return found[0], nil
	}
	slices.Sort(found)
	return "", fmt.Errorf("%d elements are called %q; say which one by its id: %s", len(found), ref, strings.Join(found, ", "))
}

// Below is where to put something new under what is in a drawing already.
func Below(elements []*element.Element) geom.Point {
	if len(elements) == 0 {
		return geom.Point{}
	}
	box := element.NewMap(elements).CommonBounds(elements)
	return geom.Point{math.Round(box[0]), math.Round(box[3]) + below}
}

const below = 80
