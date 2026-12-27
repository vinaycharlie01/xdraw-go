package mcp

import (
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging/logtest"
)

func TestToolLog(t *testing.T) {
	s, _ := connect(t)
	for _, tt := range []struct{ name, tool, want string }{
		{"done", "create_drawing", `level=DEBUG msg="tool done" tool=create_drawing took=`},
		{"failed", "open_drawing", `level=WARN msg="tool failed" tool=open_drawing error=`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			log := logtest.Capture(t)
			call(t, s, tt.tool, `{"drawing":"`+tt.name+`"}`)
			if got := log.String(); !strings.Contains(got, tt.want) {
				t.Errorf("logged %q, want %q", got, tt.want)
			}
		})
	}
}
