package web

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/logging/logtest"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

func TestRequestLog(t *testing.T) {
	for _, tt := range []struct {
		name, method, url, body string
		export                  error
		want                    []string
	}{
		{"fine", "POST", "/api/v2/post/", "drawing", nil, []string{"level=DEBUG msg=request method=POST", `route="POST /api/v2/post/{$}" status=200 took=`}},
		{"not found", "GET", "/api/v2/secret", "", nil, []string{`route="GET /api/v2/{id}" status=404`}},
		{"in a room", "GET", "/api/v1/rooms/secret/scene", "", nil, []string{`route="GET /api/v1/rooms/{room}/scene" status=404`}},
		{"no route", "GET", "/api/secret", "", nil, []string{"route=/api/ status=404"}},
		{"incomplete image", "POST", "/api/v1/export/svg", "{}", &port.Incomplete{}, []string{"level=WARN msg=\"an exported image is incomplete\"", "status=200"}},
		{"broken disk", "POST", "/api/v1/export/svg", "{}", &fs.PathError{Op: "openat", Path: "workspaces/secret/drawing", Err: syscall.EIO},
			[]string{`level=ERROR msg="request failed" method=POST route="POST /api/v1/export/svg" error="openat: input/output error"`, "status=500"}},
		{"broken rename", "POST", "/api/v1/export/svg", "{}", &os.LinkError{Op: "renameat", Old: "secret.tmp", New: "secret", Err: syscall.ENOSPC},
			[]string{`error="renameat: no space left on device"`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, x := newClient(t)
			x.err = tt.export
			log := logtest.Capture(t)
			c.do(tt.method, tt.url, tt.body)
			got := log.String()
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("logged %q, want %q", got, want)
				}
			}
			if strings.Contains(got, "secret") {
				t.Errorf("logged what is secret: %q", got)
			}
		})
	}
}

// TestLogKeepsConnection checks that handlers still reach what is under the
// writer that remembers the status.
func TestLogKeepsConnection(t *testing.T) {
	var flushed error
	h := logRequests(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		flushed = http.NewResponseController(w).Flush()
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))
	if flushed != nil || !w.Flushed {
		t.Errorf("flushed: %v, %v", w.Flushed, flushed)
	}
}
