// Package ui is the window with the editor. It draws with mygo, so there is no
// web page in it: package editor decides what happens, and this package shows
// it and passes on what the mouse and keyboard do.
package ui

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/font"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/locale"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// saveDelay is how long the drawing rests before it is kept.
const saveDelay = 500 * time.Millisecond

// Config is what the window needs.
type Config struct {
	Texts    locale.Texts
	Fonts    port.Typesetter
	Desk     port.Desk
	Chooser  port.Chooser
	Exporter port.Exporter
	Source   editor.Source
	Mac      bool // keys are named as on a Mac
	// Appearance tells the system the theme of the window: light, dark or system.
	Appearance func(theme string)
}

// App is the editor in a window. Its methods run on the thread of the window.
type App struct {
	Config
	editor  *editor.Editor
	painter *painter

	// tick counts the changes that what is around the canvas may show.
	tick    *ui.Signal[int]
	menu    *ui.Signal[string] // the open menu, or ""
	theme   *ui.Signal[string] // the chosen one
	more    *ui.Signal[bool]   // all arrowheads show in their picker
	message *ui.Signal[string]
	image   *imaging
	cursor  *ui.Signal[s.CursorShape]
	canvas  ui.Element
	overlay ui.Element // over everything else, for the eraser
	field   ui.Element // over the text being typed
	context *ui.Context

	at      geom.Point // of the pointer, in pixels
	mods    editor.Modifiers
	clicks  int // of the press that is going on
	pressed bool
	over    bool       // the pointer is over the canvas
	erased  bool       // whether the circle of the eraser was shown last
	marks   int        // of the eraser that were shown last
	seen    int        // the revision that was shown last
	busy    bool       // whether a gesture was going on then
	during  gesture    // the one that was shown last
	lit     geom.Point // the point of a line that glows, or the end of an arrow
	unsaved bool       // the drawing changed since it was kept
	saving  func()     // cancels the save that is planned
	tip     tip

	scrolled *ui.ScrollState // the panel, which is made anew when it changes
}

// New returns the editor with the drawing that was on the desk.
func New(c Config) (*App, error) {
	if err := registerFonts(c.Fonts); err != nil {
		return nil, err
	}
	theme, err := keptTheme(c.Desk)
	if err != nil {
		return nil, err
	}
	image, err := newImaging(c.Desk)
	if err != nil {
		return nil, err
	}
	a := &App{
		Config: c, editor: editor.New(c.Source, c.Fonts), painter: newPainter(c.Fonts, c.Source.Now()),
		tick: ui.NewSignal(0), menu: ui.NewSignal(""), theme: ui.NewSignal(theme), more: ui.NewSignal(false), message: ui.NewSignal(""), image: image,
		cursor: ui.NewSignal(s.CursorDefault), tip: newTip(), scrolled: ui.NewScrollState(),
	}
	data, err := c.Desk.Drawing(context.Background())
	switch {
	case errors.Is(err, port.ErrNotFound):
	case err != nil:
		return nil, err
	default:
		if err := a.editor.Load(data); err != nil {
			return nil, err
		}
	}
	a.seen = a.editor.Revision()
	return a, nil
}

// fontNames are the fonts one can type with, by the names ui knows them by.
var fontNames = map[font.Family]string{}

func registerFonts(fonts port.Typesetter) error {
	for _, family := range []font.Family{
		font.Assistant, font.Default, font.Nunito, font.ComicShanns, font.Virgil, font.Cascadia, font.LilitaOne, font.LiberationSans,
	} {
		if fontNames[family] != "" {
			continue
		}
		faces, err := fonts.TrueType(family)
		if err != nil {
			return err
		}
		name := fmt.Sprintf("Xdraw %d", family.ID)
		for _, data := range faces {
			if err := ui.RegisterFont(data, name); err != nil {
				return fmt.Errorf("font %d: %w", family.ID, err)
			}
		}
		fontNames[family] = name
	}
	return nil
}

// Keep saves the drawing if it changed.
func (a *App) Keep() {
	if !a.unsaved {
		return
	}
	data, err := a.editor.Keep()
	if err == nil {
		err = a.Desk.SaveDrawing(context.Background(), data)
	}
	if err != nil {
		a.fail(err)
		return
	}
	a.unsaved = false
}

func (a *App) fail(err error) {
	if err != nil && !errors.Is(err, port.ErrCancelled) {
		a.message.Set(err.Error())
	}
}

// do changes the editor and shows the outcome.
func (a *App) do(change func(e *editor.Editor)) {
	writing := a.editor.Writing()
	change(a.editor)
	a.show()
	if writing != nil && a.editor.Writing() == nil {
		a.canvas.Focus()
	}
}

func (a *App) show() {
	if !a.editor.Pressed() || a.editor.Panning() || a.editor.Sliding() { // another drag keeps the cursor it began with
		a.cursor.Set(a.cursorShape())
	}
	lit, ok := a.editor.KnobAt(a.at)
	if !ok {
		lit, _ = a.tipLit()
	}
	if lit != a.lit {
		a.lit = lit
		a.canvas.Repaint()
	}
	if now := a.erases(); now || a.erased {
		a.erased = now
		a.overlay.Repaint()
	}
	if now := a.editor.Marks(); now != a.marks {
		a.marks = now
		a.canvas.Repaint()
	}
	changed, pressed := a.seen != a.editor.Revision(), a.busy != a.editor.Pressed()
	if !changed && !pressed {
		return
	}
	a.seen, a.busy = a.editor.Revision(), a.editor.Pressed()
	a.canvas.Repaint()
	if now := a.gesture(); pressed || !now.steady || now != a.during {
		a.during = now
		a.tick.Update(func(n int) int { return n + 1 })
	}
	if changed {
		a.unsaved = true
		if a.saving != nil {
			a.saving()
		}
		a.saving = a.context.After(saveDelay, a.Keep)
	}
}

// gesture is what can change around the canvas while something is dragged or
// drawn. The rest is the same until the pointer is released, except when
// resizing, which changes the size of letters.
type gesture struct {
	steady  bool // whether that is so
	tool    tool.Active
	view    editor.View
	held    editor.Modifiers
	moves   bool
	draws   bool
	bending bool
}

func (a *App) gesture() gesture {
	e := a.editor
	g := gesture{tool: e.Tools().Active, view: e.View(), held: a.mods, moves: e.Moving(), draws: e.Drawing(), bending: e.Bending()}
	g.tool.Previous = nil
	g.steady = e.Pressed() && e.Writing() == nil && (g.moves || g.draws || g.bending)
	return g
}

// act is do for a button: the keyboard returns to the canvas.
func (a *App) act(change func(e *editor.Editor)) func() {
	return func() {
		a.menu.Set("")
		a.do(change)
		a.refocus()
	}
}

// refocus returns the keyboard to the canvas, or to the text being typed.
func (a *App) refocus() {
	if a.editor.Writing() == nil {
		a.canvas.Focus()
	} else {
		a.field.Focus()
	}
}

// View makes the window.
func (a *App) View() {
	a.context = ui.Current()
	ui.OnCleanup(a.Keep) // a save that is planned is cancelled as the window closes
	a.followTheme()
	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(page),
		s.Font(fontNames[font.Assistant]), s.TextColor(ink), s.FontSize(14))
	root.Children(func() {
		a.canvas = ui.Box().Label("canvas").Focusable().AutoFocus().
			Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Cursor(a.cursor)).
			Draw(a.paint).
			OnPointer(a.point).
			OnPointerMove(func(x, y float32) { a.move(pixel(x, y), a.held()) }).
			OnHover(func(in bool) {
				a.over = in
				a.overlay.Repaint()
				a.show()
			}).
			OnScroll(a.scroll).
			OnPinch(a.pinch).
			OnKey(a.key).
			OnKeyUp(func(k ui.KeyEvent) bool {
				if name := keyName(k); name != "" {
					a.do(func(e *editor.Editor) { e.Release(name) })
				}
				return false
			}).
			OnFocus(func(on bool) {
				if !on {
					a.do(func(e *editor.Editor) { e.Release(" ") })
				}
			})
		a.typing()
		a.toolbar()
		a.panel()
		a.footer()
		a.mainMenu()
		a.exportMenu()
		a.exporting()
		a.toast()
		a.tooltip()
		a.eraser()
	})
	ui.Watch(a.held, func(now, _ editor.Modifiers) { a.hold(now) })
	size := a.canvas.Size()
	ui.Effect(func() {
		if now := size.Get(); now.Width > 0 && now.Height > 0 {
			a.editor.Resize(float64(now.Width), float64(now.Height))
		}
	})
}

func pixel(x, y float32) geom.Point { return geom.Point{float64(x), float64(y)} }

func modifiers(m ui.Modifiers) editor.Modifiers {
	return editor.Modifiers{Shift: m&ui.Shift != 0, Alt: m&ui.Alt != 0, Ctrl: m&ui.Cmd != 0}
}

func (a *App) held() editor.Modifiers { return modifiers(a.context.Modifiers()) }

func (a *App) move(at geom.Point, m editor.Modifiers) {
	if at == a.at && m == a.mods {
		return // a release is followed by a move to where the pointer is already
	}
	a.at, a.mods = at, m
	a.tip.at.Set(at)
	a.do(func(e *editor.Editor) { e.Move(at, m) })
}

// hold tells the editor that a modifier was pressed or let go of.
func (a *App) hold(m editor.Modifiers) {
	a.mods = m
	a.do(func(e *editor.Editor) { e.Hold(m) })
}

const (
	leftButton   = 0
	middleButton = 2
)

func (a *App) point(p ui.PointerEvent) {
	m := modifiers(p.Mods)
	if p.Kind == ui.PointerMove {
		if a.pressed {
			a.move(pixel(p.X, p.Y), m)
		}
		return
	}
	a.at, a.mods = pixel(p.X, p.Y), m
	switch p.Kind {
	case ui.PointerPress:
		if p.Button != leftButton && p.Button != middleButton || a.pressed {
			return
		}
		a.pressed, a.clicks = true, p.Clicks
		a.tip.icon.Set("")
		a.menu.Set("")
		a.canvas.Focus()
		a.do(func(e *editor.Editor) {
			e.Down(a.at, m, p.Button == middleButton)
		})
	case ui.PointerRelease, ui.PointerCancel:
		if !a.pressed {
			return
		}
		a.pressed = false
		a.do(func(e *editor.Editor) {
			e.Up(a.at, m)
			if a.clicks == 2 && p.Kind == ui.PointerRelease {
				e.DoubleClick(a.at, m)
			}
		})
	default:
	}
}

func (a *App) scroll(v ui.ScrollEvent) bool {
	a.do(func(e *editor.Editor) {
		e.Wheel(pixel(v.X, v.Y), geom.Vector{float64(v.DX), float64(v.DY)}, modifiers(v.Mods))
	})
	return true
}

// pinchStep is how much of a turn of the wheel a pinch to twice the size is.
const pinchStep = 100

func (a *App) pinch(p ui.Pinch) {
	if p.Scale <= 0 {
		return
	}
	a.do(func(e *editor.Editor) {
		e.Wheel(pixel(p.X, p.Y), geom.Vector{0, (1 - float64(p.Scale)) * pinchStep * e.View().Zoom}, editor.Modifiers{Ctrl: true})
	})
}

func (a *App) key(k ui.KeyEvent) bool {
	name, m := keyName(k), modifiers(k.Mods)
	if name == "" {
		return false
	}
	if name == "Escape" && (a.menu.Peek() != "" || a.message.Peek() != "") {
		a.menu.Set("")
		a.message.Set("")
		return true
	}
	if togglesTheme(name, m) {
		a.toggleTheme()
		return true
	}
	if m.Ctrl && a.command(name, m) {
		return true
	}
	taken, tools, arrow := false, a.editor.Tools().Active.Type, a.editor.ArrowType()
	a.do(func(e *editor.Editor) { taken = e.Press(name, m) })
	a.picked(name, tools, arrow)
	return taken
}

// command handles the keys that reach outside of the drawing.
func (a *App) command(name string, m editor.Modifiers) bool {
	board := a.context.Clipboard()
	switch {
	case name == "o" && !m.Shift:
		a.open()
	case name == "s":
		a.save()
	case name == "e" && m.Shift:
		a.toggle(exportMenu)
	case name == "c" && !m.Shift:
		a.copied(board, (*editor.Editor).Copy)
	case name == "x" && !m.Shift:
		a.copied(board, (*editor.Editor).Cut)
	case name == "v":
		text := board.Text()
		a.do(func(e *editor.Editor) { e.Paste(text, a.at) })
	default:
		return false
	}
	return true
}

func (a *App) copied(board ui.Clipboard, take func(*editor.Editor) string) {
	a.do(func(e *editor.Editor) {
		if text := take(e); text != "" {
			board.SetText(text)
		}
	})
}

// choose asks for a file, and passes it on.
func (a *App) choose(kind port.FileKind, take func(data []byte) error) {
	a.menu.Set("")
	name, data, err := a.Chooser.Open(context.Background(), kind)
	if err != nil {
		a.fail(err)
		return
	}
	if err := take(data); err != nil {
		a.fail(fmt.Errorf("%s: %w", filepath.Base(name), err))
	}
}

// open shows a drawing, or the one that a picture holds.
func (a *App) open() {
	a.choose(port.DrawingFile, func(data []byte) (err error) {
		file, err := drawing.Extract(data)
		if errors.Is(err, drawing.ErrNoDrawing) || strings.HasPrefix(http.DetectContentType(file), "image/") {
			return errors.New(a.Texts.Text("alerts.cannotRestoreFromImage"))
		}
		if err != nil {
			return err
		}
		a.do(func(e *editor.Editor) {
			if err = e.Load(file); err == nil {
				a.seen = -1 // the new drawing counts its revisions anew
			}
		})
		return err
	})
}

// insertImage puts an image into the drawing, also one that holds a drawing.
func (a *App) insertImage() {
	a.choose(port.ImageFile, func(data []byte) error {
		kind := http.DetectContentType(data)
		if !strings.HasPrefix(kind, "image/") {
			return errors.New(a.Texts.Text("errors.unsupportedFileType"))
		}
		picture, err := ui.DecodeBitmapScaled(data, maxPicture)
		if err != nil {
			return err
		}
		w, h := picture.Size()
		file := drawing.File{ID: a.Source.ID(), MimeType: kind, DataURL: "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data)}
		a.do(func(e *editor.Editor) { e.Insert(file, float64(w), float64(h)) })
		return nil
	})
}

func (a *App) save() {
	a.menu.Set("")
	data, err := a.editor.Save()
	if err == nil {
		err = a.Chooser.Save(context.Background(), "drawing.xdraw", data)
	}
	a.fail(err)
}

func (a *App) cursorShape() s.CursorShape {
	e := a.editor
	switch t := e.Tools().Active.Type; {
	case e.Panning(), e.Sliding():
		return s.CursorGrabbing
	case t == tool.Hand:
		return s.CursorGrab
	case t == tool.Text:
		if _, ok := a.tipLit(); ok {
			return s.CursorPointer
		}
		return s.CursorText
	case t == tool.Eraser:
		return s.CursorNone // a circle is drawn in its place
	case t != tool.Selection:
		return s.CursorCrosshair
	}
	if _, ok := e.KnobAt(a.at); ok {
		return s.CursorPointer
	}
	switch e.HandleAt(a.at) {
	case editor.Rotation:
		return s.CursorGrab
	case "n", "s":
		return s.CursorResizeNS
	case "e", "w":
		return s.CursorResizeEW
	case "nw", "se":
		return s.CursorResizeNWSE
	case "ne", "sw":
		return s.CursorResizeNESW
	}
	if e.Slides(a.at) {
		return s.CursorGrab
	}
	if e.MovesAt(a.at) {
		return s.CursorMove
	}
	return s.CursorDefault
}

// typing is the field over the text that is being typed.
func (a *App) typing() {
	id := func() string {
		a.tick.Get()
		if el := a.editor.Writing(); el != nil {
			return el.ID
		}
		return ""
	}
	ui.DynamicOn(id, func(id string) {
		if id == "" {
			return
		}
		now := a.editor.Writing()
		el := func() element.Element {
			a.tick.Get()
			if el := a.editor.Writing(); el != nil {
				return *el
			}
			return *now
		}
		draft := ui.NewSignal(now.OriginalText)
		number := func(of func(el element.Element, v editor.View) float64) func() float32 {
			return func() float32 { return float32(of(el(), a.editor.View())) }
		}
		// room keeps a line from wrapping where the canvas doesn't wrap it
		const room = 2
		field := ui.TextAreaBase(draft)
		field.Label("text").Ref(&a.field).AutoFocus().Scrollbars(false).Style(
			s.Position(s.Absolute),
			s.Left(number(func(el element.Element, v editor.View) float64 { return v.Pixel(geom.Point{el.X, el.Y})[0] })),
			s.Top(number(func(el element.Element, v editor.View) float64 { return v.Pixel(geom.Point{el.X, el.Y})[1] })),
			s.Width(number(func(el element.Element, v editor.View) float64 { return el.Width*v.Zoom + room })),
			s.Height(number(func(el element.Element, v editor.View) float64 { return el.Height * v.Zoom })),
			s.FontSize(number(func(el element.Element, v editor.View) float64 { return el.FontSize * v.Zoom })),
			s.LineHeight(number(func(el element.Element, _ editor.View) float64 { return el.LineHeight })),
			s.Rotate(number(func(el element.Element, _ editor.View) float64 { return float64(el.Angle) * degrees })),
			s.Font(func() string { return fontNames[el().FontFamily] }),
			s.TextColor(s.RGBA(0, 0, 0, 0)), // the canvas draws the letters
			s.CaretColor(func() s.Color { return paint(color.Themed(now.StrokeColor, a.dark()), 1) }),
			s.TextAlign(alignment(now.TextAlign)),
		)
		if a.editor.Rewriting() {
			field.SetTextSelection(0, utf8.RuneCountInString(now.OriginalText))
		}
		field.OnChange(func() { a.do(func(e *editor.Editor) { e.Type(draft.Peek()) }) })
		field.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEscape && (k.Key != ui.KeyEnter || k.Mods&ui.Cmd == 0) {
				return false
			}
			a.do(func(e *editor.Editor) { e.Written(true) })
			return true
		})
	})
}
