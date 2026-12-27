// Package logtest lets tests read what is logged.
package logtest

import (
	"bytes"
	"log"
	"log/slog"
	"sync"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging"
)

// Log is what was logged. It can be read while others still write.
type Log struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (l *Log) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.data.Write(p)
}

func (l *Log) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.data.String()
}

// Capture takes the log, debug messages included, until the test ends. The log
// is one for the whole program, so such tests can't run in parallel.
func Capture(t *testing.T) *Log {
	t.Helper()
	logger, output, flags := slog.Default(), log.Writer(), log.Flags()
	t.Cleanup(func() {
		slog.SetDefault(logger)
		log.SetOutput(output) // SetDefault changes these two, but not back
		log.SetFlags(flags)
	})
	l := &Log{}
	logging.Setup(l, true)
	return l
}
