package ui

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

const (
	panelLeft, panelTop = 16, 76
	panelWidth          = 195
	panelPadding        = 12
	panelBottom         = 68 // the footer
	legendHeight        = 15
	choiceSize          = 32
	pickSize            = 22
	pickStep            = 27
	pickHeight          = 26
	opacityHeight       = 58
)

var (
	strokes     = []string{"#1e1e1e", "#e03131", "#2f9e44", "#1971c2", "#f08c00"}
	backgrounds = []string{"transparent", "#ffc9c9", "#b2f2bb", "#a5d8ff", "#ffec99"}
	stickies    = []string{"#ffdf6b", "#ffc9c9", "#b2f2bb", "#a5d8ff", "#ffec99"}
	canvases    = []string{"#ffffff", "#f8f9fa", "#f5faff", "#fffce8", "#fdf8f6"}
)

// sections are the parts of the panel.
type sections struct {
	stroke, background, fill, width, dash, rough, edges, arrows, text, align, opacity, selected, arrange, distribute, group, ungroup, polygon bool
	line                                                                                                                                      string // names the button that edits the points of a line, or ""
}

// look is what the panel shows. The opacity isn't in it, as the panel would be
// made anew while its slider moves.
type look struct {
	sections
	style editor.Style
	arrow editor.ArrowType
	heads [2]element.Arrowhead // of the start and the end
	open  string               // the picker that is open
}

// sectionsOf returns what can be changed. It ports SelectedShapeActions.
func sectionsOf(e *editor.Editor) sections {
	selected := e.Selection()
	types := make([]string, 0, len(selected))
	for _, el := range selected {
		types = append(types, string(el.Type))
	}
	labels := false
	if len(selected) == 0 {
		t := e.Tools().Active.Type
		if t == tool.Selection || t == tool.Hand || t == tool.Eraser || t == tool.Laser || t == tool.Lasso || t == tool.Frame {
			return sections{}
		}
		types = []string{string(t)}
	} else {
		m := element.NewMap(e.Elements())
		labels = slices.ContainsFunc(selected, func(el *element.Element) bool { return m.BoundText(el) != nil })
	}
	any := func(of ...string) bool {
		return slices.ContainsFunc(types, func(t string) bool { return slices.Contains(of, t) })
	}
	p := sections{
		stroke:     any("rectangle", "diamond", "ellipse", "arrow", "line", "freedraw", "text", "stickynote"),
		background: any("rectangle", "diamond", "ellipse", "line", "freedraw", "stickynote"),
		width:      any("rectangle", "diamond", "ellipse", "arrow", "line", "freedraw"),
		dash:       any("rectangle", "diamond", "ellipse", "arrow", "line"),
		edges:      any("rectangle", "diamond", "line", "image"),
		arrows:     any("arrow"),
		text:       any("text", "stickynote") || labels,
		opacity:    !any("frame") || len(types) > 1,
		selected:   len(selected) > 0,
		arrange:    e.CanAlign(), distribute: e.CanDistribute(),
		group: e.CanGroup(), ungroup: e.CanUngroup(),
	}
	if e.CanEditPoints() {
		p.line = "labels.lineEditor.edit"
		if selected[0].Type == element.Arrow {
			p.line = "labels.lineEditor.editArrow"
		}
	}
	p.polygon = e.CanBreakPolygon()
	p.rough = p.dash
	p.align = any("text") || labels
	p.fill = p.background && !any("stickynote") && !color.IsTransparent(e.Style().Background)
	return p
}

func (a *App) panel() {
	ui.DynamicOn(func() look {
		a.tick.Get()
		l := look{sections: sectionsOf(a.editor), style: a.editor.Style(), arrow: a.editor.ArrowType()}
		l.style.Opacity = 0
		l.heads[0], l.heads[1] = a.editor.Arrowheads()
		if open := a.menu.Get(); pickers[open] {
			l.open = open
		}
		return l
	}, func(l look) {
		if !l.opacity && !l.selected {
			a.scrolled = ui.NewScrollState() // the next one starts at its top
			return
		}
		most := func() float32 { return a.context.Size().Get().Height - panelTop - panelBottom }
		ui.Column().Label("Selected shape actions").Style(islandLook, s.Left(panelLeft), s.Top(panelTop), s.Width(panelWidth), s.MaxHeight(most),
			s.Overflow(s.Scroll), s.Padding(panelPadding), s.Gap(12), s.FontSize(12)).TrackScroll(a.scrolled).Children(func() { a.sections(l) })
		a.picker(l)
	})
}

// section shows a part of the panel with its name.
func section(name string, content func()) {
	ui.Column().Style(s.Gap(8), s.Shrink(0)).Children(func() {
		ui.Text(name).Style(s.Height(legendHeight), s.LineHeight(1.25))
		content()
	})
}

// choice is a button of which one of a row is on.
type choice[T any] struct {
	icon, label string
	value       T
}

func choices[T comparable](a *App, name string, now T, set func(*editor.Style, T), all ...choice[T]) {
	pick(a, name, now, func(e *editor.Editor, v T) {
		next := e.Style()
		set(&next, v)
		e.Restyle(next)
	}, all...)
}

func pick[T comparable](a *App, name string, now T, set func(*editor.Editor, T), all ...choice[T]) {
	section(name, func() {
		row(func() {
			for _, c := range all {
				a.square(button{icon: c.icon, label: c.label, on: c.value == now, click: a.act(func(e *editor.Editor) { set(e, c.value) })})
			}
		})
	})
}

// restyle changes the style of what is selected, and of what is drawn next.
func (a *App) restyle(change func(*editor.Style)) func() {
	return a.act(func(e *editor.Editor) {
		next := e.Style()
		change(&next)
		e.Restyle(next)
	})
}

func row(content func()) { ui.Row().Style(s.Gap(8)).Children(content) }

func (a *App) square(b button) {
	b.plain = buttonFill
	b.show(0, 0, choiceSize).Style(s.Position(s.Relative))
}

func (a *App) sections(l look) {
	say, now := a.Texts.Text, l.style
	if l.stroke {
		a.colors(say("labels.stroke"), strokePicker, now.Stroke, strokes, func(n *editor.Style, c string) { n.Stroke = c })
	}
	if l.background {
		picks := backgrounds
		if !l.width {
			picks = stickies
		}
		a.colors(say("labels.background"), backgroundPicker, now.Background, picks, func(n *editor.Style, c string) { n.Background = c })
	}
	if l.fill {
		choices(a, say("labels.fill"), now.Fill, func(n *editor.Style, v string) { n.Fill = v },
			choice[string]{"fill-hachure", say("labels.hachure"), "hachure"},
			choice[string]{"fill-cross", say("labels.crossHatch"), "cross-hatch"},
			choice[string]{"fill-solid", say("labels.solid"), "solid"})
	}
	if l.width {
		choices(a, say("labels.strokeWidth"), now.Width, func(n *editor.Style, v float64) { n.Width = v },
			choice[float64]{"width-thin", say("labels.thin"), 1},
			choice[float64]{"width-bold", say("labels.bold"), 2},
			choice[float64]{"width-extra", say("labels.extraBold"), 4})
	}
	if l.dash {
		choices(a, say("labels.strokeStyle"), now.Dash, func(n *editor.Style, v string) { n.Dash = v },
			choice[string]{"dash-solid", say("labels.strokeStyle_solid"), element.StrokeSolid},
			choice[string]{"dash-dashed", say("labels.strokeStyle_dashed"), element.StrokeDashed},
			choice[string]{"dash-dotted", say("labels.strokeStyle_dotted"), element.StrokeDotted})
	}
	if l.rough {
		choices(a, say("labels.sloppiness"), now.Roughness, func(n *editor.Style, v float64) { n.Roughness = v },
			choice[float64]{"rough-architect", say("labels.architect"), element.Architect},
			choice[float64]{"rough-artist", say("labels.artist"), element.Artist},
			choice[float64]{"rough-cartoonist", say("labels.cartoonist"), element.Cartoonist})
	}
	if l.edges {
		section(say("labels.edges"), func() {
			row(func() {
				for _, c := range []choice[bool]{{"edge-sharp", say("labels.sharp"), false}, {"edge-round", say("labels.round"), true}} {
					a.square(button{icon: c.icon, label: c.label, on: c.value == now.Round, click: a.restyle(func(n *editor.Style) { n.Round = c.value })})
				}
				if l.polygon {
					ui.Box().Style(s.Grow(1))
					a.square(button{icon: "polygon", label: say("labels.polygon.breakPolygon"), on: true, click: a.act((*editor.Editor).BreakPolygon)})
				}
			})
		})
	}
	if l.arrows {
		pick(a, say("labels.arrowtypes"), l.arrow, (*editor.Editor).SetArrowType,
			choice[editor.ArrowType]{arrowIcons[editor.Sharp], say("labels.arrowtype_sharp"), editor.Sharp},
			choice[editor.ArrowType]{arrowIcons[editor.Round], say("labels.arrowtype_round"), editor.Round},
			choice[editor.ArrowType]{arrowIcons[editor.Elbow], say("labels.arrowtype_elbowed"), editor.Elbow})
	}
	if l.text {
		choices(a, say("labels.fontFamily"), now.Font, func(n *editor.Style, v font.Family) { n.Font = v },
			choice[font.Family]{"font-hand", say("labels.handDrawn"), font.Default},
			choice[font.Family]{"font-normal", say("labels.normal"), font.Nunito},
			choice[font.Family]{"font-code", say("labels.code"), font.ComicShanns})
		choices(a, say("labels.fontSize"), now.FontSize, func(n *editor.Style, v float64) { n.FontSize = v },
			choice[float64]{"size-s", say("labels.small"), 16}, choice[float64]{"size-m", say("labels.medium"), 20},
			choice[float64]{"size-l", say("labels.large"), 28}, choice[float64]{"size-xl", say("labels.veryLarge"), 36})
	}
	if l.align {
		choices(a, say("labels.textAlign"), now.Align, func(n *editor.Style, v string) { n.Align = v },
			choice[string]{"align-left", say("labels.left"), "left"},
			choice[string]{"align-center", say("labels.center"), "center"},
			choice[string]{"align-right", say("labels.right"), "right"})
	}
	if l.arrows {
		a.arrowheads(l)
	}
	if l.opacity {
		a.opacity(say("labels.opacity"))
	}
	if !l.selected {
		return
	}
	section(say("labels.layers"), func() {
		row(func() {
			for _, d := range []struct {
				icon, label string
				to          editor.Direction
			}{
				{"to-back", say("labels.sendToBack"), editor.ToBack}, {"backward", say("labels.sendBackward"), editor.Backward},
				{"forward", say("labels.bringForward"), editor.Forward}, {"to-front", say("labels.bringToFront"), editor.ToFront},
			} {
				a.square(button{icon: d.icon, label: d.label, click: a.act(func(e *editor.Editor) { e.Reorder(d.to) })})
			}
		})
	})
	if l.arrange {
		a.arranging(l.distribute)
	}
	section(say("labels.actions"), func() {
		row(func() {
			a.square(button{icon: "duplicate", label: say("labels.duplicateSelection"), click: a.act((*editor.Editor).Duplicate)})
			a.square(button{icon: "delete", label: say("labels.delete"), click: a.press("Delete", editor.Modifiers{})})
			if l.group {
				a.square(button{icon: "group", label: say("labels.group"), click: a.act((*editor.Editor).Group)})
			}
			if l.ungroup {
				a.square(button{icon: "ungroup", label: say("labels.ungroup"), click: a.act((*editor.Editor).Ungroup)})
			}
			if l.line != "" {
				a.square(button{icon: "edit-points", label: say(l.line), click: a.act((*editor.Editor).EditPoints)})
			}
		})
	})
}

// arranging shows the buttons that align and distribute what is selected.
func (a *App) arranging(distribute bool) {
	say := a.Texts.Text
	type part struct {
		icon, label string
		to          editor.Edge
	}
	section(say("labels.align"), func() {
		for _, line := range []struct {
			axis  editor.Axis
			parts [3]part
			last  part
		}{
			{editor.Across, [3]part{
				{"arrange-left", say("labels.alignLeft"), editor.Start},
				{"arrange-center", say("labels.centerHorizontally"), editor.Middle},
				{"arrange-right", say("labels.alignRight"), editor.End},
			}, part{icon: "distribute-across", label: say("labels.distributeHorizontally")}},
			{editor.Down, [3]part{
				{"arrange-top", say("labels.alignTop"), editor.Start},
				{"arrange-middle", say("labels.centerVertically"), editor.Middle},
				{"arrange-bottom", say("labels.alignBottom"), editor.End},
			}, part{icon: "distribute-down", label: say("labels.distributeVertically")}},
		} {
			row(func() {
				for _, b := range line.parts {
					a.square(button{icon: b.icon, label: b.label, click: a.act(func(e *editor.Editor) { e.Align(line.axis, b.to) })})
				}
				if distribute {
					a.square(button{icon: line.last.icon, label: line.last.label, click: a.act(func(e *editor.Editor) { e.Distribute(line.axis) })})
				}
			})
		}
	})
}

func (a *App) press(key string, m editor.Modifiers) func() {
	return a.act(func(e *editor.Editor) { e.Press(key, m) })
}

// The menus that can be open, one at a time.
const (
	mainMenu, extraMenu            = "main", "extra"
	exportMenu, largeMenu          = "export", "large"
	strokePicker, backgroundPicker = "stroke", "background"
	startPicker, endPicker         = "arrowhead_start", "arrowhead_end"
)

// pickers are the menus that belong to the panel.
var pickers = map[string]bool{strokePicker: true, backgroundPicker: true, startPicker: true, endPicker: true}

func (a *App) toggle(menu string) {
	if a.menu.Peek() == menu {
		menu = ""
	}
	a.menu.Set(menu)
	if menu == "" {
		a.canvas.Focus() // so that its keys work again
	}
}

// colors shows the colors to pick from, and the current one.
func (a *App) colors(name, picker, now string, picks []string, set func(*editor.Style, string)) {
	section(name, func() {
		ui.Box().Style(s.Height(pickHeight), s.Shrink(0)).Children(func() {
			for i, c := range picks {
				swatch(name+" "+c, c, float32(pickStep*i), 2, pickSize, c == now, a.restyle(func(n *editor.Style) { set(n, c) }))
			}
			divider(137, 5, 16)
			swatch(name, now, 145, 0, pickHeight, false, func() { a.toggle(picker) })
		})
	})
}

// swatch is a button that shows a color.
func swatch(label, css string, x, y, size float32, on bool, click func()) {
	const radius, ring = 4, 2
	const faint = 240 // brighter colors need an edge to be seen
	ui.ButtonBase().Label(label).Tooltip(css).OnClick(click).
		Style(at(x-ring, y-ring, size+2*ring, size+2*ring), s.Padding(0), s.Cursor(s.CursorPointer)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			inner := ui.Rect{X: r.X + ring, Y: r.Y + ring, W: size, H: size}
			if color.IsTransparent(css) {
				checkers(p, inner, radius)
			} else {
				p.Fill(inner, paint(color.Themed(css, p.Theme().Dark), 1), radius)
			}
			if !color.IsDark(css, faint) || color.IsTransparent(css) {
				p.Border(inner, swatchEdge, 1, radius)
			}
			if on {
				p.Border(r, swatchRing, 1, radius+ring)
			}
		})
}

// checkers shows that there is no color.
func checkers(p *ui.Painter, r ui.Rect, radius float32) {
	p.Clip(r, radius, func() {
		half := r.W / 2 / 1.5
		for i := range 3 {
			for j := range 3 {
				if (i+j)%2 == 0 {
					p.Fill(ui.Rect{X: r.X + float32(i)*half, Y: r.Y + float32(j)*half, W: half, H: half}, checker, 0)
				}
			}
		}
	})
}

// picker lets one mix any color.
func (a *App) picker(l look) {
	if l.open != strokePicker && l.open != backgroundPicker {
		return
	}
	now := l.style.Stroke
	if l.open == backgroundPicker {
		now = l.style.Background
	}
	start := paint(now, 1)
	mixed := ui.NewSignal(start)
	ui.Watch(mixed.Get, func(c, _ s.Color) {
		css := fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
		if c.A < math.MaxUint8 {
			css += fmt.Sprintf("%02x", c.A)
		}
		a.do(func(e *editor.Editor) {
			next := e.Style()
			if l.open == strokePicker {
				next.Stroke = css
			} else {
				next.Background = css
			}
			e.Restyle(next)
		})
	})
	ui.Box().Style(islandLook, s.Left(panelLeft+panelWidth+8), s.Top(panelTop), s.Padding(panelPadding)).Children(func() { ui.ColorPicker(mixed) })
}

// opacity is the slider.
func (a *App) opacity(name string) {
	const width, knob, line = panelWidth - 2*panelPadding, 16, 4
	var slider ui.Element
	set := func(x float32) {
		part := min(max(float64(x-knob/2)/(width-knob), 0), 1)
		a.do(func(e *editor.Editor) {
			next := e.Style()
			next.Opacity = math.Round(part*10) * 10
			e.Restyle(next)
		})
	}
	ui.Column().Style(s.Shrink(0), s.Height(opacityHeight), s.Gap(6)).Children(func() {
		ui.Text(name).Style(s.Height(legendHeight), s.LineHeight(1.25))
		slider = ui.Box().Label(name).Style(s.Height(knob), s.Width(width), s.Cursor(s.CursorPointer)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				middle := r.Y + r.H/2
				x := r.X + float32(a.editor.Style().Opacity/100)*(r.W-knob)
				p.Fill(ui.Rect{X: r.X, Y: middle - line/2, W: r.W, H: line}, buttonFill, line/2)
				p.Fill(ui.Rect{X: r.X, Y: middle - line/2, W: x - r.X + knob/2, H: line}, sliderFill, line/2)
				p.Fill(ui.Rect{X: x, Y: middle - knob/2, W: knob, H: knob}, sliderKnob, knob/2)
			}).
			OnPointer(func(v ui.PointerEvent) {
				if v.Kind == ui.PointerPress || v.Kind == ui.PointerMove {
					set(v.X)
				}
			})
		ui.Row().Style(s.Justify(s.SpaceBetween), s.Padding(0, 0, 0, 4), s.LineHeight(1.25)).Children(func() {
			ui.Text("0")
			ui.Text("100")
		})
	})
	ui.Effect(func() {
		a.tick.Get()
		slider.Repaint()
	})
}

func alignment(css string) s.Alignment {
	switch css {
	case "center":
		return s.Center
	case "right":
		return s.End
	}
	return s.Start
}
