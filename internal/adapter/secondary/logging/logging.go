// Package logging decides where the log goes and what it looks like. Only main
// uses it, once. All other code calls slog itself, as in slog.Info.
package logging

import (
	"io"
	"log/slog"
)

// Setup has slog, and the older package log, write lines of text to w. Debug
// messages are left out unless verbose is set.
func Setup(w io.Writer, verbose bool) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
}
