package mcp

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/diagram"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// What one call can ask for.
const (
	mostAtOnce  = 500
	mostPoints  = 1000
	longestText = 20000
	longestID   = 100
	farthest    = 1e6 // from the middle of the canvas
	largest     = 1e5
)

// registerElements adds the tools for what is in a drawing.
func (t *tools) registerElements(s *mcp.Server) {
	offer(s, "add_elements", "Add elements",
		"Adds shapes, texts, sticky notes, frames, lines and arrows to a drawing. Coordinates are in pixels; y grows downwards. "+
			"Shapes get a size that fits their text, and arrows with from and to run between the shapes by themselves and stay attached. "+
			"Leave about 80 pixels between shapes. Put frames before what goes into them.", adds, t.add)
	offer(s, "update_elements", "Change elements",
		"Changes the text, colors, size, place or look of elements. What isn't given stays. "+
			"Labels, attached arrows and what is in a frame follow.", adds, t.update)
	offer(s, "delete_elements", "Delete elements",
		"Removes elements with their labels. Arrows that were attached stay, and so does what was in a frame.", replaces, t.remove)
	offer(s, "organize_elements", "Organize elements",
		"Groups, ungroups or duplicates elements, or moves them in front of or behind others.", adds, t.organize)
}

type lookInput struct {
	Color           string   `json:"color,omitempty" jsonschema:"Fills a shape with a matching outline, or colors a text, line or arrow: blue, green, orange, purple, red, yellow, teal, pink or gray, or a hex code."`
	BackgroundColor string   `json:"backgroundColor,omitempty" jsonschema:"Only the fill of a shape. transparent for none."`
	StrokeColor     string   `json:"strokeColor,omitempty" jsonschema:"Only the outline of a shape."`
	TextColor       string   `json:"textColor,omitempty"`
	FillStyle       string   `json:"fillStyle,omitempty" jsonschema:"solid (default), hachure, cross-hatch or zigzag."`
	StrokeStyle     string   `json:"strokeStyle,omitempty" jsonschema:"solid (default), dashed or dotted."`
	StrokeWidth     *float64 `json:"strokeWidth,omitempty" jsonschema:"1 is thin, 2 the default, 4 bold."`
	Opacity         *float64 `json:"opacity,omitempty" jsonschema:"0 to 100."`
	Rounded         *bool    `json:"rounded,omitempty" jsonschema:"Round corners."`
	FontSize        *float64 `json:"fontSize,omitempty" jsonschema:"16 is small, 20 the default, 28 large, 36 very large."`
	ArrowType       string   `json:"arrowType,omitempty" jsonschema:"curved (default), sharp or elbow. Elbow arrows have right angles and go around the shapes they join."`
	StartArrowhead  string   `json:"startArrowhead,omitempty" jsonschema:"none (default), arrow, bar, circle, triangle, diamond, or cardinality_one, cardinality_many and the like."`
	EndArrowhead    string   `json:"endArrowhead,omitempty" jsonschema:"arrow by default; the same choices."`
}

// choose returns what is meant by a word, or nil for "".
func choose[T ~string](name, value string, choices map[string]T) (*T, error) {
	if value == "" {
		return nil, nil
	}
	if c, ok := choices[strings.ToLower(value)]; ok {
		return &c, nil
	}
	var all []string
	for c := range choices {
		all = append(all, c)
	}
	slices.Sort(all)
	return nil, fmt.Errorf("unknown %s %q; use one of %s", name, value, strings.Join(all, ", "))
}

func same[T ~string](values ...T) map[string]T {
	out := map[string]T{}
	for _, v := range values {
		out[string(v)] = v
	}
	return out
}

var (
	fills      = same("solid", "hachure", "cross-hatch", "zigzag")
	dashes     = same[string](element.StrokeSolid, element.StrokeDashed, element.StrokeDotted)
	arrowTypes = map[string]editor.ArrowType{"curved": editor.Round, "round": editor.Round, "sharp": editor.Sharp, "straight": editor.Sharp, "elbow": editor.Elbow}
	arrowheads = func() map[string]element.Arrowhead {
		out := same(element.HeadArrow, element.HeadBar, element.HeadCircle, element.HeadCircleOutline, element.HeadTriangle,
			element.HeadTriangleOutline, element.HeadDiamond, element.HeadDiamondOutline, element.CardinalityOne, element.CardinalityMany,
			element.CardinalityOneOrMany, element.CardinalityExactlyOne, element.CardinalityZeroOrOne, element.CardinalityZeroOrMany)
		out["none"] = ""
		return out
	}()
)

func (in lookInput) look() (editor.Look, error) {
	l := editor.Look{Thickness: in.StrokeWidth, Opacity: in.Opacity, Round: in.Rounded, FontSize: in.FontSize}
	var errs [10]error
	l.Fill, errs[0] = choose("fillStyle", in.FillStyle, fills)
	l.Dash, errs[1] = choose("strokeStyle", in.StrokeStyle, dashes)
	l.Arrow, errs[2] = choose("arrowType", in.ArrowType, arrowTypes)
	l.Start, errs[3] = choose("startArrowhead", in.StartArrowhead, arrowheads)
	l.End, errs[4] = choose("endArrowhead", in.EndArrowhead, arrowheads)
	errs[5] = within("strokeWidth", in.StrokeWidth, 0.5, 50)
	errs[6] = within("opacity", in.Opacity, 0, 100)
	errs[7] = within("fontSize", in.FontSize, 4, 500)
	if in.BackgroundColor != "" {
		var fill string
		fill, _, errs[8] = diagram.Paint(in.BackgroundColor)
		l.Background = &fill
	}
	for _, c := range []struct {
		name string
		to   **string
	}{{in.StrokeColor, &l.Stroke}, {in.TextColor, &l.TextColor}} {
		if c.name == "" {
			continue
		}
		_, stroke, err := diagram.Paint(c.name)
		errs[9] = errors.Join(errs[9], err)
		*c.to = &stroke
	}
	return l, errors.Join(errs[:]...)
}

func within(name string, x *float64, least, most float64) error {
	if x != nil && !(*x >= least && *x <= most) {
		return fmt.Errorf("%s has to be from %g to %g", name, least, most)
	}
	return nil
}

func short(text string) error {
	if utf8.RuneCountInString(text) > longestText {
		return fmt.Errorf("a text can have at most %d letters", longestText)
	}
	return nil
}

func few[T any](what string, all []T) error {
	switch n := len(all); {
	case n == 0:
		return fmt.Errorf("give at least one of the %s", what)
	case n > mostAtOnce:
		return fmt.Errorf("give at most %d %s at once", mostAtOnce, what)
	}
	return nil
}

type addInput struct {
	drawingInput
	Elements []elementInput `json:"elements" jsonschema:"What to add, bottom to top."`
}

type elementInput struct {
	Type   string       `json:"type" jsonschema:"rectangle, ellipse, diamond, stickynote, text, arrow, line or frame."`
	ID     string       `json:"id,omitempty" jsonschema:"A short name of your choice, to refer to the element with. It has to be new in the drawing."`
	Text   string       `json:"text,omitempty" jsonschema:"The text, the label on a shape or arrow, or the name of a frame."`
	X      *float64     `json:"x,omitempty" jsonschema:"Left side. Without x and y the element goes next to the one before, below what is in the drawing."`
	Y      *float64     `json:"y,omitempty" jsonschema:"Top side."`
	Width  *float64     `json:"width,omitempty" jsonschema:"Fits the text by default. Only frames need one. A text with a width is wrapped."`
	Height *float64     `json:"height,omitempty"`
	From   string       `json:"from,omitempty" jsonschema:"Of an arrow: the id or text of the shape it starts at."`
	To     string       `json:"to,omitempty" jsonschema:"Of an arrow: the id or text of the shape it ends at."`
	Points [][2]float64 `json:"points,omitempty" jsonschema:"Of a line or arrow: the corners as [x, y]. An arrow with from and to needs none; with only one of them it needs the other end."`
	lookInput
}

func (in elementInput) element() (port.NewElement, error) {
	d := port.NewElement{Color: in.Color, Placed: in.X != nil && in.Y != nil}
	look, err := in.look()
	if err := errors.Join(err, short(in.Text), within("x", in.X, -farthest, farthest), within("y", in.Y, -farthest, farthest),
		within("width", in.Width, 1, largest), within("height", in.Height, 1, largest)); err != nil {
		return d, err
	}
	switch {
	case (in.X == nil) != (in.Y == nil):
		return d, errors.New("give both x and y, or none of them")
	case len(in.ID) > longestID:
		return d, fmt.Errorf("an id can have at most %d letters", longestID)
	case len(in.Points) > mostPoints:
		return d, fmt.Errorf("a line can have at most %d points", mostPoints)
	}
	d.Draft = editor.Draft{ID: in.ID, Type: diagram.ShapeNamed(in.Type), Text: in.Text, From: in.From, To: in.To, Look: look}
	if d.Placed {
		d.At = geom.Point{*in.X, *in.Y}
	}
	for _, size := range []struct{ from, to *float64 }{{in.Width, &d.Width}, {in.Height, &d.Height}} {
		if size.from != nil {
			*size.to = *size.from
		}
	}
	for _, p := range in.Points {
		if err := errors.Join(within("a point", &p[0], -farthest, farthest), within("a point", &p[1], -farthest, farthest)); err != nil {
			return d, err
		}
		d.Points = append(d.Points, p)
	}
	return d, nil
}

func (t *tools) add(ctx context.Context, in addInput) (string, *changed, error) {
	if err := few("elements", in.Elements); err != nil {
		return "", nil, err
	}
	elements := make([]port.NewElement, len(in.Elements))
	for i, el := range in.Elements {
		var err error
		if elements[i], err = el.element(); err != nil {
			return "", nil, fmt.Errorf("element %d: %w", i+1, err)
		}
	}
	d, err := t.drawings.Add(ctx, in.Drawing, elements)
	return t.changed("Added.", d, err)
}

type updateInput struct {
	drawingInput
	Changes []changeInput `json:"changes"`
}

type changeInput struct {
	Element string   `json:"element" jsonschema:"Id of the element, or the text on it."`
	Text    *string  `json:"text,omitempty" jsonschema:"New text or label. An empty one removes a label."`
	X       *float64 `json:"x,omitempty" jsonschema:"New left side."`
	Y       *float64 `json:"y,omitempty" jsonschema:"New top side."`
	Width   *float64 `json:"width,omitempty"`
	Height  *float64 `json:"height,omitempty"`
	lookInput
}

func (t *tools) update(ctx context.Context, in updateInput) (string, *changed, error) {
	if err := few("changes", in.Changes); err != nil {
		return "", nil, err
	}
	changes := make([]port.ElementChange, len(in.Changes))
	for i, c := range in.Changes {
		look, err := c.look()
		if c.Text != nil {
			err = errors.Join(err, short(*c.Text))
		}
		if err := errors.Join(err, within("x", c.X, -farthest, farthest), within("y", c.Y, -farthest, farthest),
			within("width", c.Width, 1, largest), within("height", c.Height, 1, largest)); err != nil {
			return "", nil, fmt.Errorf("%q: %w", c.Element, err)
		}
		changes[i] = port.ElementChange{Element: c.Element, Color: c.Color, Change: editor.Change{
			Text: c.Text, X: c.X, Y: c.Y, Width: c.Width, Height: c.Height, Look: look,
		}}
	}
	d, err := t.drawings.Update(ctx, in.Drawing, changes)
	return t.changed("Changed.", d, err)
}

type elementsInput struct {
	drawingInput
	Elements []string `json:"elements" jsonschema:"Ids of the elements, or the texts on them."`
}

func (t *tools) remove(ctx context.Context, in elementsInput) (string, *changed, error) {
	if err := few("elements", in.Elements); err != nil {
		return "", nil, err
	}
	d, err := t.drawings.Delete(ctx, in.Drawing, in.Elements)
	return t.changed("Deleted; undo brings it back.", d, err)
}

type organizeInput struct {
	elementsInput
	Action string   `json:"action" jsonschema:"group, ungroup, duplicate, bring_to_front, bring_forward, send_backward or send_to_back. A group is meant by any of its elements."`
	DX     *float64 `json:"dx,omitempty" jsonschema:"How far to the right copies go; 10 by default."`
	DY     *float64 `json:"dy,omitempty" jsonschema:"How far down copies go; 10 by default."`
}

var actions = same(port.ActionGroup, port.ActionUngroup, port.ActionDuplicate, port.ActionToFront, port.ActionForward, port.ActionBackward, port.ActionToBack)

func (t *tools) organize(ctx context.Context, in organizeInput) (string, *changed, error) {
	action, err := choose("action", in.Action, actions)
	if err := errors.Join(err, few("elements", in.Elements), within("dx", in.DX, -farthest, farthest), within("dy", in.DY, -farthest, farthest)); err != nil {
		return "", nil, err
	}
	if action == nil {
		return "", nil, errors.New("say what to do as the action, such as group")
	}
	o := port.Organizing{Action: *action, By: geom.Vector{10, 10}}
	for i, by := range []*float64{in.DX, in.DY} {
		if by != nil {
			o.By[i] = *by
		}
	}
	d, err := t.drawings.Organize(ctx, in.Drawing, in.Elements, o)
	return t.changed("Done.", d, err)
}
