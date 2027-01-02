package ui

import (
	"embed"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

//go:embed icons/*.svg
var iconFiles embed.FS

// filled is the end of the names of filled icons.
const filled = "-filled"

// headIcon is the start of the names of the icons of arrowheads. They show the
// end of an arrow, and mirrored its start.
const headIcon, mirrored = "head-", "-mirrored"

var icons = readIcons()

func readIcons() map[string]*ui.SVG {
	out := map[string]*ui.SVG{}
	files, err := iconFiles.ReadDir("icons")
	if err != nil {
		panic(err) // the files are part of the program
	}
	for _, f := range files {
		data, err := iconFiles.ReadFile("icons/" + f.Name())
		if err != nil {
			panic(err)
		}
		name := strings.TrimSuffix(f.Name(), ".svg")
		out[name] = ui.MustParseSVG(data)
		if strings.HasPrefix(name, headIcon) {
			open, close := strings.Index(string(data), "<g"), strings.LastIndex(string(data), "</svg>")
			out[name+mirrored] = ui.MustParseSVG([]byte(string(data[:open]) + `<g transform="translate(40 0) scale(-1 1)">` + string(data[open:close]) + "</g></svg>"))
		}
		if tool.Get(tool.Type(name)).Fillable {
			out[name+filled] = ui.MustParseSVG([]byte(strings.Replace(string(data), `fill="none"`, `fill="currentColor"`, 1)))
		}
	}
	return out
}

const (
	barWidth, barHeight = 542, 44
	barTop              = 16
	buttonSize          = 36
	iconSize            = 16
	letterSize          = 10
	hintTop, hintSize   = 68, 12
	hintHeight          = 24
)

// buttons are the tools with a button of their own.
var buttons = []tool.Type{
	tool.Hand, tool.Selection, tool.Rectangle, tool.Diamond, tool.Ellipse, tool.Arrow,
	tool.Line, tool.Freedraw, tool.Text, tool.StickyNote, tool.Eraser,
}

// extras are the tools that show their icon on the button of the menu.
var extras = map[tool.Type]bool{
	tool.Image: true, tool.Frame: true, tool.Embeddable: true, tool.Autoshape: true,
	tool.Laser: true, tool.BucketFill: true, tool.Lasso: true,
}

// at places an element in its parent.
func at(x, y, w, h float32) s.Attr {
	return s.Of(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(w), s.Height(h))
}

// button is a square with an icon.
type button struct {
	icon, label, letter string
	on, fill, off       bool
	plain               s.Color // the background when it isn't on
	click               func()
}

func (b button) show(x, y, size float32) ui.Element {
	color, background := ink, b.plain
	if b.on {
		color, background = active, activeFill
	}
	if b.off {
		color = color.Alpha(0.3)
	}
	el := ui.ButtonBase().Label(b.label).Tooltip(b.label).Disabled(b.off).OnClick(b.click).
		Style(at(x, y, size, size), s.Radius(8), s.Padding(0), s.Cursor(s.CursorPointer))
	if background.IsSet() {
		el.Style(s.Background(background))
	}
	if !b.on {
		over := hoverFill
		if background.IsSet() {
			over = buttonHover
		}
		el.Style(s.Hover(s.Background(over)))
	}
	el.Children(func() {
		name := b.icon
		if b.on && b.fill {
			name += filled
		}
		ui.Icon(icons[name]).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(color))
		if b.letter != "" {
			shade := muted
			if b.on {
				shade = active
			}
			ui.Text(b.letter).Style(s.Position(s.Absolute), s.Right(3), s.Bottom(2), s.FontSize(letterSize), s.LineHeight(1.0), s.TextColor(shade))
		}
	})
	return el
}

func divider(x, y, h float32) {
	ui.Box().Style(at(x, y, 1, h), s.Background(hoverFill))
}

// centered makes a row across the window that lets the canvas have the mouse
// beside what is in it.
func centered(top, height float32, content func()) {
	ui.Row().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(top), s.Height(height), s.Justify(s.Center)).Children(content)
}

func (a *App) toolbar() {
	centered(barTop, barHeight, func() {
		ui.Box().Style(s.Width(barWidth), s.Height(barHeight), s.Background(island), s.Radius(8), islandShade).Children(func() {
			ui.DynamicOn(func() tool.Active {
				a.tick.Get()
				now := a.editor.Tools().Active
				now.Previous = nil
				return now
			}, a.tools)
		})
	})
	centered(hintTop, hintHeight, func() {
		ui.DynamicOn(func() string { a.tick.Get(); return a.hint() }, func(hint string) {
			ui.Row().PassThrough(true).Style(s.Align(s.Center), s.FontSize(hintSize), s.TextColor(muted)).Children(func() { withKeys(hint) })
		})
	})
	a.extraTools()
}

func (a *App) tools(now tool.Active) {
	lock := button{icon: "unlocked", label: a.Texts.Text("toolBar.lock") + " — Q", on: now.Locked, click: a.act((*editor.Editor).ToggleLock)}
	if now.Locked {
		lock.icon = "locked"
	}
	lock.show(4, 4, buttonSize)
	divider(44, 10, 24)
	for i, t := range buttons {
		shown, on, click := t, now.Type == t, t
		if t == tool.Selection && a.editor.Tools().Preferred == tool.Lasso {
			shown, click = tool.Lasso, tool.Lasso
			on = now.Type == tool.Lasso
		}
		b := button{icon: string(shown), label: capitalize(a.Texts.Text("toolBar."+string(shown))) + " — " + a.shortcut(t), on: on,
			fill: tool.Get(shown).Fillable, click: a.act(func(e *editor.Editor) { e.ClickTool(click) })}
		if t != tool.Hand {
			b.letter = letter(t)
		}
		b.show(float32(53+40*i), 4, buttonSize)
	}
	divider(497, 10, 24)
	more := button{icon: "more", label: a.Texts.Text("toolBar.extraTools"), click: func() { a.toggle(extraMenu) }}
	if extras[now.Type] {
		more.icon, more.on = string(now.Type), true
	}
	more.show(502, 4, buttonSize)
}

// letter returns the letter on the button of a tool.
func letter(t tool.Type) string {
	if letters := tool.Get(t).Letters; len(letters) > 0 {
		return strings.ToUpper(letters[0])
	}
	return ""
}

// shortcut describes the keys of a tool, such as "R or 2".
func (a *App) shortcut(t tool.Type) string {
	if digit := tool.Get(t).Digit; digit != "" {
		return letter(t) + " " + a.Texts.Text("helpDialog.or") + " " + digit
	}
	return letter(t)
}

// hint says what can be done now. It ports getHints in HintViewer.tsx, with
// <kbd> around the keys.
func (a *App) hint() string {
	key := func(name string) string { return "<kbd>" + name + "</kbd>" }
	named := func(name string) string { return a.Texts.Text("keys." + name) }
	alt, ctrl := "alt", "ctrl"
	if a.Mac {
		alt, ctrl = "option", "cmd"
	}
	if el := a.editor.Writing(); el != nil {
		done := a.Texts.Text("hints.text_editing", "shortcut_1", key(named("escape")), "shortcut_2", key(named(ctrl)+" + "+named("enter")))
		if el.ContainerID != nil {
			return done
		}
		return done + ", " + a.Texts.Text("hints.toggleTextAutoResize", "shortcut", key(named(alt)+" + W"))
	}
	if a.editor.Bending() {
		return a.Texts.Text("hints.arrowBindModifiers", "shortcut_1", key(named(ctrl)), "shortcut_2", key(named(alt)))
	}
	switch a.editor.Tools().Active.Type {
	case tool.Selection:
		return a.selectionHint(key, named, ctrl, alt)
	case tool.Eraser:
		return a.Texts.Text("hints.eraserRevert", "shortcut", key(named(alt)))
	case tool.Arrow, tool.Line:
		if a.editor.DrawingLine() {
			return a.Texts.Text("hints.linearElementMulti", "shortcut_1", key(named("escape")), "shortcut_2", key(named("enter")))
		}
		if a.editor.Tools().Active.Type == tool.Line {
			return a.Texts.Text("hints.linearElement")
		}
		return a.Texts.Text("hints.arrowTool", "shortcut", key("A"))
	case tool.Freedraw:
		return a.Texts.Text("hints.freeDraw")
	case tool.Text:
		return a.Texts.Text("hints.text")
	case tool.StickyNote:
		return a.Texts.Text("hints.stickynote")
	case tool.Embeddable:
		return a.Texts.Text("hints.embeddable")
	case tool.Autoshape:
		return a.Texts.Text("hints.autoshape")
	default:
		return ""
	}
}

func (a *App) selectionHint(key, named func(string) string, ctrl, alt string) string {
	selected := a.editor.Selection()
	if a.editor.Cycles() {
		return a.Texts.Text("hints.cycleSelection", "shortcut", key(named(alt)))
	}
	if len(selected) == 0 && a.editor.Box() != nil {
		return a.Texts.Text("hints.deepBoxSelect", "shortcut", key(named(ctrl)))
	}
	if len(selected) == 0 {
		return a.Texts.Text("hints.canvasPanning", "shortcut_1", key(named("mmb")), "shortcut_2", key(named("spacebar")))
	}
	if len(selected) > 1 {
		return ""
	}
	if a.editor.Edited() != nil {
		if len(a.editor.Picked()) > 0 {
			return a.Texts.Text("hints.lineEditor_pointSelected", "shortcut_1", key(named("delete")), "shortcut_2", key(named(ctrl)+" + D"))
		}
		return a.Texts.Text("hints.lineEditor_nothingSelected", "shortcut_1", key(named("shift")), "shortcut_2", key(named(alt)))
	}
	switch el := selected[0]; el.Type {
	case element.Text:
		edit := a.Texts.Text("hints.text_selected", "shortcut", key(named("enter")))
		if el.AutoResize {
			return edit
		}
		return edit + ", " + a.Texts.Text("hints.toggleTextAutoResize", "shortcut", key(named(alt)+" + W"))
	case element.Line:
		return a.Texts.Text("hints.lineEditor_line_info", "shortcut", key(named("enter")))
	case element.Arrow:
		return a.Texts.Text("hints.lineEditor_info", "shortcut_1", key(named(ctrl)), "shortcut_2", key(named(ctrl)+" + "+named("enter")))
	case element.Rect, element.Diamond, element.Ellipse, element.StickyNote:
		if a.editor.Dragging() {
			return ""
		}
		label := a.Texts.Text("hints.bindTextToElement", "shortcut", key(named("enter")))
		return label + ", " + a.Texts.Text("hints.createFlowchart", "shortcut", key(named(ctrl)+" + ↑↓"))
	default:
		return ""
	}
}

// withKeys shows a hint, with a border around each key.
func withKeys(hint string) {
	for hint != "" {
		before, rest, found := strings.Cut(hint, "<kbd>")
		if before != "" {
			// spaces at the ends count, unlike in other texts
			ui.Text(strings.ReplaceAll(before, " ", "\u00a0")).Style(s.NoWrap(true))
		}
		if !found {
			return
		}
		name, after, _ := strings.Cut(rest, "</kbd>")
		ui.Text(name).Style(s.Font("monospace"), s.FontSize(10), s.NoWrap(true), s.LineHeight(1.0), s.Height(15), s.Padding(1, 4), s.Radius(4), s.BorderWidth(1), s.BorderColor(muted))
		hint = after
	}
}

func capitalize(text string) string {
	first, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return text
	}
	return string(unicode.ToUpper(first)) + text[size:]
}
