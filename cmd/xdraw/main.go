// Command xdraw turns drawings into images. This file is the composition
// root: it is the only place that knows which adapters stand behind the ports.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/primary/cli"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	fontfiles "github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/raster"
	"github.com/vinaycharlie01/xdraw-go/internal/service"
)

func main() {
	logging.Setup(os.Stderr, false)
	if err := run(); err != nil {
		if errors.Is(err, cli.ErrUsage) {
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "xdraw:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	f, err := fonts.New(fontfiles.Files)
	if err != nil {
		return err
	}
	c := cli.CLI{
		Exporter: service.NewExporter(f, raster.New(f), time.Now),
		Stdin:    os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
	}
	return c.Run(ctx, os.Args[1:])
}
