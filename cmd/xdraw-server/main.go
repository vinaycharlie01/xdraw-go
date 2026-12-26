// Command xdraw-server serves the Xdraw web app, and is the backend
// for everything it keeps, its live collaboration, libraries and AI features.
// This file is the composition root: it is the only place that knows which adapters stand behind the ports.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/primary/socketio"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/primary/web"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/claude"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/disk"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts"
	fontfiles "github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/fonts/files"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/postgres"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/raster"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
	"github.com/vinaycharlie01/xdraw-go/internal/service"
)

const (
	headerTimeout   = 10 * time.Second
	requestTimeout  = 2 * time.Minute
	shutdownTimeout = 10 * time.Second

	// databaseVariable is not a flag, because the address has a password and
	// everyone on the computer can see the flags of a program.
	databaseVariable = "DATABASE_URL"
	// keyVariable isn't a flag either, for the same reason.
	keyVariable = "ANTHROPIC_API_KEY"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "xdraw-server:", err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", "127.0.0.1:3002", "`address` to listen on; :3002 to be reachable from other computers")
	data := flag.String("data", "data", "`folder` for drawings, images and all else that is kept; not used with DATABASE_URL")
	appFolder := flag.String("app", "", "`folder` of the built web app; without it, only the backend runs")
	allow := flag.String("allow-origins", "", "comma-separated `origins` of other sites that may use the backend")
	aiLimit := flag.Int("ai-limit", 100, "`requests` a day that one address can make to the AI features")
	approve := flag.String("approve-library", "", "show the submitted library with this `id` to everyone, and exit")
	remove := flag.String("remove-library", "", "remove the library with this `id`, and exit")
	verbose := flag.Bool("v", false, "log connections")
	flag.Usage = func() {
		_, _ = fmt.Fprintf(flag.CommandLine.Output(), "Usage: xdraw-server [options]\n\n"+
			"Data is kept in a folder, or in PostgreSQL if %s is set to its\npostgres:// address. The AI features use Claude, and need %s.\n\n", databaseVariable, keyVariable)
		flag.PrintDefaults()
	}
	flag.Parse()

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	var app fs.FS
	if *appFolder != "" {
		if _, err := os.Stat(filepath.Join(*appFolder, "index.html")); err != nil {
			return fmt.Errorf("the web app isn't built: %w", err)
		}
		app = os.DirFS(*appFolder)
	}
	var origins []string
	for origin := range strings.SplitSeq(*allow, ",") {
		if origin = strings.TrimSuffix(strings.TrimSpace(origin), "/"); origin != "" {
			origins = append(origins, origin)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	blobs, err := openBlobs(ctx, *data, log)
	if err != nil {
		return err
	}
	defer func() { _ = blobs.Close() }()
	libraries := service.NewLibraries(blobs, time.Now)
	switch {
	case *approve != "":
		return libraries.Approve(ctx, *approve)
	case *remove != "":
		return libraries.Remove(ctx, *remove)
	}
	f, err := fonts.New(fontfiles.Files)
	if err != nil {
		return err
	}
	var ai port.AI
	if key := os.Getenv(keyVariable); key != "" {
		ai = service.NewAI(claude.New(key), *aiLimit, time.Now)
	} else {
		log.Info("the AI features are off", "missing", keyVariable)
	}
	handler, err := web.New(web.Config{
		Storage:    service.NewStorage(blobs),
		Workspaces: service.NewWorkspaces(blobs),
		Exporter:   service.NewExporter(f, raster.New(f), time.Now),
		Libraries:  libraries,
		AI:         ai,
		Relay:      socketio.New(service.NewRelay(), origins, log),
		App:        app,
		Origins:    origins,
		Log:        log,
	})
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: headerTimeout,
		ReadTimeout:       requestTimeout,
		WriteTimeout:      requestTimeout,
		IdleTimeout:       requestTimeout,
	}
	// ends the open WebSockets, which Shutdown doesn't know of
	connections, disconnect := context.WithCancel(context.Background())
	defer disconnect()
	srv.BaseContext = func(net.Listener) context.Context { return connections }
	srv.RegisterOnShutdown(disconnect)

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("listening", "address", *addr, "app", *appFolder)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	stop()
	deadline, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(deadline); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

type blobStore interface {
	port.Blobs
	io.Closer
}

// openBlobs uses the database if there is one, and the folder otherwise.
func openBlobs(ctx context.Context, folder string, log *slog.Logger) (blobStore, error) {
	if url := os.Getenv(databaseVariable); url != "" {
		log.Info("keeping data in PostgreSQL")
		return postgres.Open(ctx, url)
	}
	log.Info("keeping data in files", "folder", folder)
	return disk.Open(folder)
}
