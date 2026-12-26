package ui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/tool"
)

const (
	tipShown, tipFades = 700 * time.Millisecond, 100 * time.Millisecond
	// tipRests is how long a tool picked by its letter isn't shown again.
	tipRests           = 30 * time.Second
	tipGap, tipPadding = 16, 6
)

var arrowIcons = map[editor.ArrowType]string{
	editor.Sharp: "arrow-sharp", editor.Round: "arrow-round", editor.Elbow: "arrow-elbow",
}

// tip shows an icon beside the pointer after a key picked a type of line, as
// nothing else there does. It ports CursorHint.tsx.
type tip struct {
	icon  *ui.Signal[string] // "" hides it
	fades *ui.Signal[bool]
	at    *ui.Signal[geom.Point] // the pointer
	shown time.Time
	count int
}

func newTip() tip {
	return tip{icon: ui.NewSignal(""), fades: ui.NewSignal(false), at: ui.NewSignal(geom.Point{})}
}

// picked shows what a key changed about the tool.
func (a *App) picked(key string, before tool.Type, arrow editor.ArrowType) {
	now := a.editor.Tools().Active.Type
	digit := len(key) == 1 && '0' <= key[0] && key[0] <= '9'
	switch {
	case now != tool.Arrow && now != tool.Line:
	case now == before && a.editor.ArrowType() == arrow:
	case now != before && !digit && a.Source.Now().Sub(a.tip.shown) < tipRests:
	case now == tool.Line:
		a.showTip("line")
	default:
		a.showTip(arrowIcons[a.editor.ArrowType()])
	}
}

func (a *App) showTip(icon string) {
	if a.at == (geom.Point{}) { // nobody knows where the pointer is
		return
	}
	a.tip.shown = a.Source.Now()
	a.tip.count++
	a.tip.icon.Set(icon)
	a.tip.fades.Set(false)
	if a.Later == nil {
		return
	}
	count := a.tip.count
	then := func(after time.Duration, do func()) {
		a.Later(after, func() {
			if a.tip.count == count {
				do()
			}
		})
	}
	then(tipShown, func() { a.tip.fades.Set(true) })
	then(tipShown+tipFades, func() { a.tip.icon.Set("") })
}

func (a *App) tooltip() {
	const size = iconSize + 2*tipPadding
	place := func(axis int) func() float32 {
		return func() float32 {
			window := a.context.Size().Get()
			return beside(float32(a.tip.at.Get()[axis]), size, [2]float32{window.Width, window.Height}[axis])
		}
	}
	ui.DynamicOn(a.tip.icon.Get, func(icon string) {
		if icon == "" {
			return
		}
		seen := ui.AnimateTo(func() float32 {
			if a.tip.fades.Get() {
				return 0
			}
			return 1
		}, ui.Animation{Duration: tipFades})
		ui.Box().PassThrough(true).Label("cursor hint").Style(s.Position(s.Absolute), s.Left(place(0)), s.Top(place(1)), s.Width(size), s.Height(size),
			s.Padding(tipPadding), s.Background(s.Hex("#232329")), s.Radius(6), islandShade, s.Opacity(seen.Get)).
			Children(func() {
				ui.Icon(icons[icon]).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(s.Hex("#e3e3e8")))
			})
	})
}

// beside is where something next to the pointer is, along an axis: on its other
// side when there is no room.
func beside(at, size, room float32) float32 {
	to := at + tipGap
	if to+size > room {
		to = at - tipGap - size
	}
	return min(max(to, 0), max(room-size, 0))
}
