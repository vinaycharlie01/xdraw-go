package logging_test

import (
	"log"
	"log/slog"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging"
	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging/logtest"
)

func TestSetup(t *testing.T) {
	for _, tt := range []struct {
		name    string
		verbose bool
		write   func()
		want    string // "" for nothing
	}{
		{"info", false, func() { slog.Info("saved", "file", "a b") }, `level=INFO msg=saved file="a b"`},
		{"no debug", false, func() { slog.Debug("details") }, ""},
		{"debug", true, func() { slog.Debug("details") }, "level=DEBUG msg=details"},
		{"package log", false, func() { log.Print("from a library") }, `level=INFO msg="from a library"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			written := logtest.Capture(t)
			logging.Setup(written, tt.verbose)
			tt.write()
			if got := written.String(); !strings.Contains(got, tt.want) || tt.want == "" && got != "" {
				t.Errorf("wrote %q, want %q", got, tt.want)
			}
		})
	}
}
