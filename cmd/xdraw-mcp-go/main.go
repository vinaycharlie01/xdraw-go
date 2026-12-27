// Command xdraw-mcp-go lets an AI draw in .xdraw files. An app such as Claude
// starts it, and talks to it over standard input and output. This file is the
// composition root: it is the only place that knows which adapters stand behind
// the ports.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	mathrand "math/rand/v2"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	mcpadapter "github.com/vinaycharlie01/xdraw-go/internal/adapter/primary/mcp"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/disk"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	fontfiles "github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/raster"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/service"
)

func main() {
	folder := flag.String("folder", "", "the `folder` with the drawings; nothing outside of it is read or written")
	verbose := flag.Bool("v", false, "log each tool that is used")
	flag.Usage = func() {
		_, _ = fmt.Fprint(flag.CommandLine.Output(), "Usage: xdraw-mcp-go -folder <folder>\n\nAn MCP server that draws in .xdraw files, for apps such as Claude to start.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *folder == "" || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	logging.Setup(os.Stderr, *verbose) // standard output is for the messages
	if err := run(*folder); err != nil {
		slog.Error("the server stopped", "error", err)
		os.Exit(1)
	}
}

func run(folder string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	folder, err := filepath.Abs(folder)
	if err != nil {
		return fmt.Errorf("find the folder: %w", err)
	}
	files, err := disk.Open(folder)
	if err != nil {
		return err
	}
	defer func() { _ = files.Close() }() // the program ends
	f, err := fonts.New(fontfiles.Files)
	if err != nil {
		return err
	}
	source := editor.Source{
		ID:     rand.Text,
		Random: func() float64 { return float64(mathrand.Int32()) }, //nolint:gosec // how a shape wobbles
		Now:    time.Now,
	}
	drawings := service.NewDrawings(files, service.NewExporter(f, raster.New(f), time.Now), source, f)
	server := mcpadapter.NewServer(drawings, mcpadapter.Options{Version: version(), Folder: folder})
	slog.Info("started", "version", version(), "folder", folder)
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
