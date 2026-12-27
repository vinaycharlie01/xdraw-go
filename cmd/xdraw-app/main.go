// Command xdraw-app is the desktop app. This file is its composition root.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	mygoui "github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/primary/ui"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/dialogs"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/disk"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	fontfiles "github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/raster"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/locale"
	"github.com/vinaycharlie01/xdraw-go/internal/service"
)

const windowWidth, windowHeight = 1280, 800

func main() {
	folder := flag.String("data", "", "folder to keep the drawing in (default: xdraw in the user's configuration folder)")
	verbose := flag.Bool("v", false, "log details")
	flag.Parse()
	logging.Setup(os.Stderr, *verbose)
	if err := run(*folder); err != nil {
		slog.Error("the app stopped", "error", err)
		os.Exit(1)
	}
}

func run(folder string) (err error) {
	if folder == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("find a place for the drawing (or give one with -data): %w", err)
		}
		folder = filepath.Join(config, "xdraw")
	}
	blobs, err := disk.Open(folder)
	if err != nil {
		return err
	}
	slog.Info("keeping the drawing", "folder", folder)
	defer func() {
		if closing := blobs.Close(); err == nil {
			err = closing
		}
	}()
	texts, err := locale.English()
	if err != nil {
		return err
	}
	typesetter, err := fonts.New(fontfiles.Files)
	if err != nil {
		return err
	}
	app, err := ui.New(ui.Config{
		Texts: texts, Fonts: typesetter, Desk: service.NewDesk(blobs), Chooser: dialogs.New(),
		Exporter:   service.NewExporter(typesetter, raster.New(typesetter), time.Now),
		Source:     source(),
		Mac:        runtime.GOOS == "darwin",
		Appearance: func(theme string) { mygo.Theme.SetSource(mygo.ThemeSource(theme)) },
		Later:      func(d time.Duration, fn func()) { time.AfterFunc(d, func() { mygo.RunOnMain(fn) }) },
	})
	if err != nil {
		return err
	}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { app.Keep() })
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Xdraw", Width: windowWidth, Height: windowHeight, Content: mygoui.View(app.View)})
	})
	return mygo.App.Run()
}

// source gives new elements their ids and the seeds of their strokes.
func source() editor.Source {
	const idLength, maxSeed = 21, 1 << 31
	const letters = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_-"
	return editor.Source{
		ID: func() string {
			id := make([]byte, idLength)
			for i := range id {
				id[i] = letters[rand.IntN(len(letters))] //nolint:gosec // names, not secrets
			}
			return string(id)
		},
		Random: func() float64 { return float64(rand.IntN(maxSeed)) }, //nolint:gosec // looks, not secrets
		Now:    time.Now,
	}
}
