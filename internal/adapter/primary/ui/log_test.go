package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging/logtest"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

func TestFailLog(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	for _, tt := range []struct {
		name string
		err  error
		want string // "" for nothing
	}{
		{"error", errors.New("disk full"), `level=WARN msg="something went wrong" error="disk full"`},
		{"cancelled", fmt.Errorf("open: %w", port.ErrCancelled), ""},
		{"nothing", nil, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			log := logtest.Capture(t)
			w.app.fail(tt.err)
			if got := log.String(); !strings.Contains(got, tt.want) || tt.want == "" && got != "" {
				t.Errorf("logged %q, want %q", got, tt.want)
			}
		})
	}
}
