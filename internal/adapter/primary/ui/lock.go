package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
)

const unlockIcon = 20

// unlocking shows a button above what is locked and was clicked, that unlocks it.
func (a *App) unlocking() {
	shown := func() bool {
		a.tick.Get()
		_, ok := a.editor.UnlockButton()
		return ok
	}
	place := func(axis int) func() float32 {
		return func() float32 {
			a.tick.Get()
			p, _ := a.editor.UnlockButton()
			return float32(p[axis])
		}
	}
	ui.Show(shown, func() {
		label := a.Texts.Text("labels.elementLock.unlock")
		ui.ButtonBase().Label(label).Tooltip(label).OnClick(a.act((*editor.Editor).Unlock)).
			Style(s.Position(s.Absolute), s.Left(place(0)), s.Top(place(1)), s.Width(editor.UnlockSize), s.Height(editor.UnlockSize),
				s.Padding(0), s.Radius(8), s.Background(island), islandShade, s.TextColor(lockInk), s.Hover(s.TextColor(primary)), s.Cursor(s.CursorPointer)).
			Children(func() {
				ui.Icon(icons["lock-shut"]).Style(s.Width(unlockIcon), s.Height(unlockIcon))
			})
	})
}

// highlights outlines the frame that something goes into, what goes into a frame
// that is drawn, and what is locked and was clicked.
func (a *App) highlights(p *ui.Painter) {
	e, v := a.editor, a.editor.View()
	if frame := e.TargetFrame(); frame != nil {
		from, to := v.Pixel(geom.Point{frame.X, frame.Y}), v.Pixel(geom.Point{frame.X + frame.Width, frame.Y + frame.Height})
		p.StrokePath(frameOutline(from, to), 2, targetColor)
	}
	for _, box := range e.Enclosed() {
		a.border(p, box, targetColor)
	}
	if box, ok := e.Clicked(); ok {
		a.border(p, box, lockedColor, 8, 4)
	}
}
