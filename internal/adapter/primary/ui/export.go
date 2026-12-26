package ui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// What the desk keeps the choices for a PNG as.
const (
	scaleSetting = "exportScale"
	embedSetting = "exportEmbedScene"
)

// maxScale is the largest of the scales to choose from.
const maxScale = 3

// imaging is what a PNG is made with, and how that goes.
type imaging struct {
	scale *ui.Signal[int]
	embed *ui.Signal[bool]
	busy  *ui.Signal[bool]
	stop  context.CancelFunc
	large *port.TooLarge // what is asked about
	wide  int            // the scale it would have
}

// newImaging returns what was chosen last. The first scale is 1.
func newImaging(desk port.Desk) (*imaging, error) {
	kept := map[string]int{}
	for _, name := range []string{scaleSetting, embedSetting} {
		value, err := desk.Setting(context.Background(), name)
		if err != nil && !errors.Is(err, port.ErrNotFound) {
			return nil, err
		}
		kept[name], _ = strconv.Atoi(value) // what isn't a number is as good as nothing
	}
	return &imaging{
		scale: ui.NewSignal(min(max(kept[scaleSetting], 1), maxScale)), embed: ui.NewSignal(kept[embedSetting] == 1),
		busy: ui.NewSignal(false),
	}, nil
}

func (a *App) setScale(scale int) {
	a.image.scale.Set(scale)
	a.fail(a.Desk.SaveSetting(context.Background(), scaleSetting, strconv.Itoa(scale)))
}

func (a *App) toggleEmbed() {
	value := "1"
	if a.image.embed.Peek() {
		value = "0"
	}
	a.image.embed.Set(value == "1")
	a.fail(a.Desk.SaveSetting(context.Background(), embedSetting, value))
}

// exportMenu has the kinds of images, and how a PNG is made.
func (a *App) exportMenu() {
	say := a.Texts.Text
	ui.Show(func() bool { return a.menu.Get() == exportMenu }, func() {
		const lines = 2 // about a PNG
		const below = themeRow + 8 + lines*itemStep + 6
		ui.Box().Style(islandLook, s.Left(16), s.Top(menuTop), s.Width(menuWidth), s.Height(below+8+itemStep+7)).Children(func() {
			var scales []choice[int]
			for n := 1; n <= maxScale; n++ {
				scales = append(scales, choice[int]{"", strconv.Itoa(n) + "×", n})
			}
			radios(say("imageExportDialog.label.scale"), 8, a.image.scale.Get, a.setScale, scales)
			ui.Box().Style(at(0, themeRow, menuWidth, 8+lines*itemStep)).Children(func() {
				a.items(
					item{"", say("imageExportDialog.label.embedScene"), "", a.toggleEmbed, a.image.embed.Get},
					item{"export", say("imageExportDialog.title.exportToPng"), "", func() { a.exportPNG(a.image.scale.Peek(), false) }, nil},
				)
			})
			ui.Box().Style(at(8, below, menuWidth-16, 1), s.Background(hoverFill))
			ui.Box().Style(at(0, below, menuWidth, 8+itemStep)).Children(func() {
				a.items(item{"export", say("imageExportDialog.title.exportToSvg"), "", a.exportSVG, nil})
			})
		})
	})
	ui.Show(func() bool { return a.menu.Get() == largeMenu }, a.askLarge)
}

// askLarge asks before a PNG is made that is so large that it is hardly meant.
func (a *App) askLarge() {
	const width = 380
	say, large, scale := a.Texts.Text, a.image.large, a.image.wide
	title, message := "imageExportDialog.largePng.title", "imageExportDialog.largePng.message"
	if !large.Possible {
		title, message = "imageExportDialog.largePng.overLimit", "imageExportDialog.largePng.reduce"
	}
	answer := func(label string, click func()) {
		ui.ButtonBase().Label(label).OnClick(click).
			Style(s.Height(itemHeight), s.Padding(0, 12), s.Radius(8), s.BorderWidth(1), s.BorderColor(hoverFill), s.Hover(s.Background(hoverFill)), s.Cursor(s.CursorPointer)).
			Children(func() { ui.Text(label) })
	}
	centered(menuTop+40, 260, func() {
		ui.Column().Style(s.Width(width), s.Padding(20), s.Gap(12), s.Background(island), s.Radius(8), islandShade).Children(func() {
			ui.Text(say(title)).Style(s.FontSize(16), s.FontWeight(s.Bold))
			ui.Text(fmt.Sprintf("%d × %d px", large.Width, large.Height)).Style(s.FontWeight(s.Bold))
			if large.Possible || scale > 1 {
				ui.Text(say(message))
			}
			ui.Column().Style(s.Gap(8)).Children(func() {
				if scale > 1 {
					one := func(n int) string { return strconv.Itoa(int(math.Round(float64(n) / float64(scale)))) }
					answer(say("imageExportDialog.largePng.atOne", "width", one(large.Width), "height", one(large.Height)),
						func() { a.exportPNG(1, true) })
				}
				if large.Possible {
					answer(say("imageExportDialog.largePng.proceed"), func() { a.exportPNG(scale, true) })
				}
				answer(say("buttons.cancel"), func() { a.toggle(largeMenu) })
			})
		})
	})
}

// exporting shows that a PNG is being made, and stops it when it is clicked.
func (a *App) exporting() {
	ui.Show(a.image.busy.Get, func() {
		label := a.Texts.Text("imageExportDialog.cancelPng")
		ui.Row().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(72), s.Justify(s.Center)).Children(func() {
			ui.ButtonBase().Label(label).OnClick(func() { a.image.stop() }).
				Style(s.Background(island), s.Radius(8), islandShade, s.Padding(12, 16), s.Cursor(s.CursorPointer)).
				Children(func() { ui.Text(label) })
		})
	})
}

func (a *App) exportSVG() {
	a.toggle(exportMenu)
	data, err := a.editor.Save()
	if err != nil {
		a.fail(err)
		return
	}
	svg, err := a.Exporter.SVG(context.Background(), data, port.ExportRequest{})
	a.saveImage("drawing.svg", []byte(svg), err)
}

// exportPNG draws beside the thread of the window, as it can take long.
func (a *App) exportPNG(scale int, large bool) {
	a.menu.Set("")
	a.canvas.Focus()
	if a.image.busy.Peek() {
		return
	}
	file, err := a.editor.Save()
	if err != nil {
		a.fail(err)
		return
	}
	r := port.ExportRequest{Options: export.Options{Size: export.Size{Scale: float64(scale)}}, Embed: a.image.embed.Peek(), Large: large}
	name := "drawing.png"
	if r.Embed {
		name = "drawing.xdraw.png"
	}
	ctx, stop := context.WithCancel(context.Background())
	a.image.stop = stop
	a.image.busy.Set(true)
	go func() {
		defer stop()
		data, err := a.Exporter.PNG(ctx, file, r)
		a.context.Post(func() {
			a.image.busy.Set(false)
			if tooLarge, ok := errors.AsType[*port.TooLarge](err); ok {
				a.image.large, a.image.wide = tooLarge, scale
				a.menu.Set(largeMenu)
				return
			}
			a.saveImage(name, data, err)
		})
	}()
}

// saveImage asks where to save an image, also one that lacks something, and
// says what that is.
func (a *App) saveImage(name string, data []byte, err error) {
	if _, usable := errors.AsType[*port.Incomplete](err); err != nil && !usable {
		if !errors.Is(err, context.Canceled) {
			a.fail(err)
		}
		return
	}
	if saving := a.Chooser.Save(context.Background(), name, data); saving != nil {
		err = saving
	}
	a.fail(err)
}
