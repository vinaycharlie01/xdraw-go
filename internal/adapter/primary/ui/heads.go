package ui

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
)

const (
	headsInRow    = 4
	headGap       = 8
	headPopup     = 12 // from the button to its picker, both ways
	headKeySize   = 9.33
	headsWidth    = headsInRow*(choiceSize+headGap) - headGap
	collapserSize = 12
)

// headChoice is an arrowhead to pick, with the key that picks it.
type headChoice struct {
	head       element.Arrowhead // "" for none
	label, key string
}

// The arrowheads as the picker groups them: those that always show, and those
// behind "More options".
var (
	commonHeads = []headChoice{
		{"", "none", "q"}, {element.HeadArrow, "arrow", "w"},
		{element.HeadTriangle, "triangle", "e"}, {element.HeadTriangleOutline, "triangle_outline", "r"},
	}
	otherHeads = []headChoice{
		{element.HeadCircle, "circle", "a"}, {element.HeadCircleOutline, "circle_outline", "s"},
		{element.HeadDiamond, "diamond", "d"}, {element.HeadDiamondOutline, "diamond_outline", "f"}, {element.HeadBar, "bar", "z"},
	}
	cardinalities = []headChoice{
		{element.CardinalityOne, "cardinality_one", "x"}, {element.CardinalityMany, "cardinality_many", "c"},
		{element.CardinalityOneOrMany, "cardinality_one_or_many", "v"}, {element.CardinalityExactlyOne, "cardinality_exactly_one", ""},
		{element.CardinalityZeroOrOne, "cardinality_zero_or_one", ""}, {element.CardinalityZeroOrMany, "cardinality_zero_or_many", ""},
	}
	allHeads = slices.Concat(commonHeads, otherHeads, cardinalities)
)

// headRows are the rows of the picker.
func headRows(more bool) [][]headChoice {
	groups := [][]headChoice{commonHeads}
	if more {
		groups = append(groups, otherHeads, cardinalities)
	}
	var out [][]headChoice
	for _, g := range groups {
		out = slices.AppendSeq(out, slices.Chunk(g, headsInRow))
	}
	return out
}

// headByKey is the arrowhead a key picks, if it does. It ports handleKeyDown of
// IconPicker.tsx: the keys sideways and Tab go through all, those up and down
// only through the rows that show.
func headByKey(now element.Arrowhead, key string, m editor.Modifiers, more bool) (element.Arrowhead, bool) {
	is := func(c headChoice) bool { return c.head == now }
	if !m.Ctrl && !m.Alt {
		if i := slices.IndexFunc(allHeads, func(c headChoice) bool { return c.key != "" && c.key == key }); i >= 0 {
			return allHeads[i].head, true
		}
	}
	by := map[string]int{"ArrowRight": 1, "ArrowDown": 1, "ArrowLeft": -1, "ArrowUp": -1, "Tab": 1}[key]
	if key == "Tab" && m.Shift {
		by = -1
	}
	at := slices.IndexFunc(allHeads, is)
	if by == 0 || at < 0 {
		return "", false
	}
	if key == "ArrowUp" || key == "ArrowDown" {
		rows := headRows(more)
		if row := slices.IndexFunc(rows, func(r []headChoice) bool { return slices.ContainsFunc(r, is) }); row >= 0 {
			next := rows[(row+by+len(rows))%len(rows)]
			return next[min(slices.IndexFunc(rows[row], is), len(next)-1)].head, true
		}
	}
	return allHeads[(at+by+len(allHeads))%len(allHeads)].head, true
}

// headPicture names the icon of an arrowhead.
func headPicture(head element.Arrowhead, atStart bool) string {
	name := headIcon + string(head)
	if head == "" {
		name += "none"
	}
	if atStart {
		name += mirrored
	}
	if icons[name] == nil { // a file can hold any
		return headPicture("", atStart)
	}
	return name
}

// arrowheads has a button for each end of an arrow, which opens its picker.
func (a *App) arrowheads(l look) {
	section(a.Texts.Text("labels.arrowheads"), func() {
		row(func() {
			for i, name := range [2]string{startPicker, endPicker} {
				b := button{icon: headPicture(l.heads[i], i == 0), label: name, on: l.open == name, plain: buttonFill, click: func() { a.toggle(name) }}
				el := b.show(0, 0, choiceSize).Style(s.Position(s.Relative))
				if l.open == name {
					ui.AttachTo(el, ui.Placement{Offset: headPopup}, func(ui.Element) { a.headPicker(l.heads[i], i == 0) })
				}
			}
		})
	})
}

// headPicker picks what one end of an arrow looks like. It stays open, so that
// one can try them. It ports IconPicker.tsx.
func (a *App) headPicker(now element.Arrowhead, atStart bool) {
	say := a.Texts.Text
	set := func(head element.Arrowhead) {
		a.do(func(e *editor.Editor) { e.SetArrowhead(atStart, head) })
	}
	if !slices.ContainsFunc(commonHeads, func(c headChoice) bool { return c.head == now }) {
		a.more.Set(true)
	}
	option := func(c headChoice) {
		name := say("labels.arrowhead_" + c.label)
		tip := name
		if c.key != "" {
			tip += " — " + strings.ToUpper(c.key)
		}
		ui.Box().Style(s.Width(choiceSize), s.Height(choiceSize)).Children(func() {
			button{icon: headPicture(c.head, atStart), label: name, on: c.head == now, plain: buttonFill, click: func() { set(c.head) }}.
				show(0, 0, choiceSize).Tooltip(tip)
			if c.key != "" {
				ui.Text(c.key).PassThrough(true).Style(s.Position(s.Absolute), s.Right(3), s.Bottom(3), s.FontSize(headKeySize), s.LineHeight(1.0), s.TextColor(muted))
			}
		})
	}
	options := func(rows [][]headChoice) {
		for _, r := range rows {
			row(func() {
				for _, c := range r {
					option(c)
				}
			})
		}
	}
	key := func(k ui.KeyEvent) bool {
		name := keyName(k)
		if k.Key == ui.KeyTab {
			name = "Tab"
		}
		if name == "Escape" || name == "Enter" {
			a.menu.Set("")
			a.canvas.Focus()
		} else if head, ok := headByKey(now, name, modifiers(k.Mods), a.more.Peek()); ok {
			set(head)
		}
		return true // the canvas has none of them meanwhile
	}
	ui.Column().Label("arrowheads").Focusable().AutoFocus().OnKey(key).Style(s.Margin(0, 0, 0, headPopup), s.Padding(headGap), s.Gap(headGap),
		s.Font(fontNames[font.Assistant]), s.FontSize(12), s.TextColor(ink), // it is outside of the root, which has these
		s.Background(island), s.Radius(4), popupShade).Children(func() {
		options(headRows(false))
		ui.DynamicOn(a.more.Get, func(more bool) {
			arrow := "collapse-down"
			if more {
				arrow = "collapse-up"
			}
			ui.Column().Style(s.Gap(headGap)).Children(func() {
				ui.ButtonBase().Label(say("labels.more_options")).OnClick(func() { a.more.Set(!more) }).
					Style(s.Width(headsWidth), s.Height(legendHeight), s.Padding(0, 3, 0, 0), s.Justify(s.SpaceBetween), s.Cursor(s.CursorPointer)).
					Children(func() {
						ui.Text(say("labels.more_options")).Style(s.LineHeight(1.25))
						ui.Icon(icons[arrow]).Style(s.Width(collapserSize), s.Height(collapserSize))
					})
				if more {
					options(slices.Collect(slices.Chunk(otherHeads, headsInRow)))
					ui.Text(say("labels.cardinality")).Style(s.Height(legendHeight), s.LineHeight(1.25))
					options(slices.Collect(slices.Chunk(cardinalities, headsInRow)))
				}
			})
		})
	})
}
