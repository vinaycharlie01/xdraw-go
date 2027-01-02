package ui

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

const (
	menuTop, menuWidth   = 60, 223
	itemHeight, itemStep = 32, 33
	footerBottom         = 16
)

// footer has the buttons at the bottom: zoom, undo and redo.
func (a *App) footer() {
	type state struct {
		zoom       int
		undo, redo bool
	}
	ui.DynamicOn(func() state {
		a.tick.Get()
		return state{int(math.Round(a.editor.View().Zoom * 100)), a.editor.CanUndo(), a.editor.CanRedo()}
	}, func(now state) {
		say, ctrl := a.Texts.Text, editor.Modifiers{Ctrl: true}
		bar := func(left, width float32, content func()) {
			ui.Box().Style(s.Position(s.Absolute), s.Left(left), s.Bottom(footerBottom), s.Width(width), s.Height(buttonSize),
				s.Radius(8), s.Background(surface)).Children(content)
		}
		bar(16, 132, func() {
			a.sign("−", say("buttons.zoomOut"), 0, buttonSize, a.press("-", ctrl))
			a.sign(fmt.Sprintf("%d%%", now.zoom), say("buttons.resetZoom"), 36, 60, a.press("0", ctrl))
			a.sign("+", say("buttons.zoomIn"), 96, buttonSize, a.press("=", ctrl))
		})
		bar(158, 72, func() {
			button{icon: "undo", label: say("buttons.undo"), off: !now.undo, click: a.press("z", ctrl)}.show(0, 0, buttonSize)
			button{icon: "redo", label: say("buttons.redo"), off: !now.redo, click: a.press("y", ctrl)}.show(36, 0, buttonSize)
		})
	})
}

// sign is a button with a text.
func (a *App) sign(text, label string, x, width float32, click func()) {
	ui.ButtonBase().Label(label).Tooltip(label).OnClick(click).
		Style(at(x, 0, width, buttonSize), s.Padding(0), s.Radius(8), s.Hover(s.Background(hoverFill)), s.Cursor(s.CursorPointer)).
		Children(func() { ui.Text(text) })
}

// item is a line of a menu.
type item struct {
	icon, label, keys string
	click             func()
	on                func() bool // of a setting: it has a check mark instead of an icon
}

func (a *App) items(all ...item) {
	for i, it := range all {
		ui.ButtonBase().Label(it.label).OnClick(it.click).
			Style(at(8, float32(8+itemStep*i), menuWidth-16, itemHeight), s.Padding(0, 8), s.Gap(10), s.Radius(8),
				s.Justify(s.Start), s.Hover(s.Background(hoverFill)), s.Cursor(s.CursorPointer)).
			Children(func() {
				picture := func(name string) {
					ui.Icon(icons[name]).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(ink))
				}
				if it.on == nil {
					picture(it.icon)
				} else {
					ui.DynamicOn(func() bool { a.tick.Get(); return it.on() }, func(on bool) {
						if on {
							picture("check")
						} else {
							ui.Box().Style(s.Width(iconSize), s.Height(iconSize))
						}
					})
				}
				ui.Text(it.label).Style(s.Grow(1), s.NoWrap(true))
				ui.Text(it.keys).Style(s.TextColor(menuKeys))
			})
	}
}

func (a *App) mainMenu() {
	say := a.Texts.Text
	button{icon: "menu", label: say("buttons.menu"), plain: surface, click: func() { a.toggle(mainMenu) }}.show(16, 16, buttonSize)
	ctrl, alt := "Ctrl+", "Alt+"
	if a.Mac {
		ctrl, alt = "Cmd+", "Option+"
	}
	ui.Show(func() bool { return a.menu.Get() == mainMenu }, func() {
		const lines = 11
		const below = 8 + lines*itemStep + 8
		const background = below + 4 + themeRow
		// what a selection box selects: what it holds, or also what it touches
		boxes := func(label string, touching bool) item {
			return item{"", say("labels.boxSelectionMode") + ": " + say(label), "", func() {
				if a.editor.Touching() != touching {
					a.do((*editor.Editor).ToggleTouching)
				}
			}, func() bool { return a.editor.Touching() == touching }}
		}
		ui.Box().Style(islandLook, s.Left(16), s.Top(menuTop), s.Width(menuWidth), s.Height(background+70)).Children(func() {
			a.items(
				item{"open", say("buttons.load"), ctrl + "O", a.open, nil},
				item{"save", say("buttons.export"), ctrl + "S", a.save, nil},
				item{"export", say("buttons.exportImage"), ctrl + "Shift+E", func() { a.toggle(exportMenu) }, nil},
				item{"clear", say("buttons.clearReset"), "", a.act((*editor.Editor).Clear), nil},
				// it stays open, as in the React app
				item{"", say("buttons.objectsSnapMode"), alt + "S", func() { a.do((*editor.Editor).ToggleSnapping) }, a.editor.Snapping},
				item{"", say("labels.arrowBinding"), "", func() { a.do((*editor.Editor).ToggleBinding) }, a.editor.Binding},
				item{"", say("labels.midpointSnapping"), "", func() { a.do((*editor.Editor).ToggleMidpoints) }, a.editor.Midpoints},
				item{"", say("labels.toggleGrid"), ctrl + "'", func() { a.do((*editor.Editor).ToggleGrid) }, func() bool { return a.editor.Grid().On }},
				boxes("labels.boxSelectionContain", false),
				boxes("labels.boxSelectionOverlap", true),
				item{"locked", say("labels.elementLock.unlockAll"), "", a.act((*editor.Editor).UnlockAll), nil},
			)
			ui.Box().Style(at(8, below-6, menuWidth-16, 1), s.Background(hoverFill))
			a.themes(below+2, "Shift+"+alt+"D")
			ui.Text(say("labels.canvasBackground")).Style(s.Position(s.Absolute), s.Left(16), s.Top(background))
			ui.DynamicOn(func() string { a.tick.Get(); return a.editor.Background() }, func(now string) {
				for i, c := range canvases {
					swatch(say("labels.canvasBackground")+" "+c, c, float32(16+31*i), background+28, 26, c == now,
						a.act(func(e *editor.Editor) { e.SetBackground(c) }))
				}
			})
		})
	})
}

func (a *App) extraTools() {
	say := a.Texts.Text
	ui.Show(func() bool { return a.menu.Get() == extraMenu }, func() {
		centered(menuTop+8, 3*itemStep+15, func() {
			ui.Box().Style(s.Width(menuWidth), s.Height(3*itemStep+15), s.Margin(0, 0, 0, barWidth-menuWidth), s.Background(island), s.Radius(8), islandShade).Children(func() {
				a.items(
					item{"frame", capitalize(say("toolBar.frame")), "F", a.act(func(e *editor.Editor) { e.ClickTool(tool.Frame) }), nil},
					item{"image", capitalize(say("toolBar.image")), "9", a.insertImage, nil},
					item{"lasso", capitalize(say("toolBar.lasso")), "", a.act(func(e *editor.Editor) { e.Prefer(tool.Lasso) }), nil},
				)
			})
		})
	})
}

// noticeFor is how long a message stays that nothing is wrong with.
const noticeFor = 5 * time.Second

// notify shows for a while that something was done.
func (a *App) notify(message string) {
	a.notice = message
	a.noticed++
	n := a.noticed
	a.message.Set(message)
	if a.Later != nil {
		a.Later(noticeFor, func() {
			if a.noticed == n && a.message.Peek() == message {
				a.message.Set("")
			}
		})
	}
}

// toast shows a message, until it is clicked.
func (a *App) toast() {
	ui.DynamicOn(a.message.Get, func(message string) {
		if message == "" {
			return
		}
		ui.Row().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(72), s.Justify(s.Center)).Children(func() {
			ui.ButtonBase().Label(a.Texts.Text("buttons.close")).OnClick(func() { a.message.Set("") }).
				Style(s.Background(island), s.Radius(8), islandShade, s.Padding(12, 16), s.MaxWidth(600)).
				Children(func() { ui.Text(message) })
		})
	})
}
