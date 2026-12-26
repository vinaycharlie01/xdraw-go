package web

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/disk"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
	"github.com/vinaycharlie01/xdraw-go/internal/service"
)

type fakeExporter struct {
	got port.ExportRequest
	err error
}

func (f *fakeExporter) SVG(_ context.Context, _ []byte, r port.ExportRequest) (string, error) {
	f.got = r
	return "<svg/>", f.err
}

func (f *fakeExporter) PNG(context.Context, []byte, port.ExportRequest) ([]byte, error) {
	return nil, nil
}

type client struct {
	t *testing.T
	h http.Handler
}

func (c client) do(method, url, body string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(c.t.Context(), method, url, strings.NewReader(body))
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	return w
}

// request is a row of the tables below.
type request struct {
	name, method, url, body string
	headers                 []string // names and values
	status                  int
	want                    string // part of the answer
}

func (c client) expect(r request) *httptest.ResponseRecorder {
	c.t.Helper()
	w := c.do(r.method, r.url, r.body, r.headers...)
	if w.Code != r.status || !strings.Contains(w.Body.String(), r.want) {
		c.t.Errorf("answer %d %.200q, want %d %q", w.Code, w.Body, r.status, r.want)
	}
	return w
}

func newClient(t *testing.T) (client, *fakeExporter) {
	t.Helper()
	c, x, _ := newClientWithAI(t, nil)
	return c, x
}

// newClientWithAI also returns the libraries of the server.
func newClientWithAI(t *testing.T, ai port.AI) (client, *fakeExporter, port.Libraries) {
	t.Helper()
	blobs, err := disk.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = blobs.Close() })
	x := &fakeExporter{}
	libraries := service.NewLibraries(blobs, time.Now)
	h, err := New(Config{
		Storage: service.NewStorage(blobs), Workspaces: service.NewWorkspaces(blobs), Exporter: x, Libraries: libraries, AI: ai, Relay: http.NotFoundHandler(),
		App: fstest.MapFS{
			"index.html":     {Data: []byte("the app")},
			"assets/a.js":    {Data: []byte("script")},
			"assets/b.js":    {Data: []byte("script")},
			"assets/b.js.br": {Data: []byte("small script")},
			"fonts/f.woff2":  {Data: []byte("font")},
		},
		Origins: []string{"http://friend.test"},
		Log:     slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	return client{t, h}, x, libraries
}

// TestRequests sends each request to a new server.
func TestRequests(t *testing.T) {
	const (
		post   = "/api/v2/post/"
		scene  = "/api/v1/rooms/a_B-1/scene"
		file   = "/api/v1/files/rooms/r/f"
		export = "/api/v1/export/svg"
	)
	for _, r := range []request{
		{name: "share", method: "POST", url: post, body: "drawing", status: 200, want: `{"id":"`},
		{name: "share nothing", method: "POST", url: post, status: 400, want: "BadRequestError"},
		{name: "share too much", method: "POST", url: post, body: strings.Repeat("x", maxDrawing+1), status: 413, want: "RequestTooLargeError"},
		{name: "unknown share", method: "GET", url: "/api/v2/none", status: 404, want: "NotFoundError"},
		{name: "share outside of the folder", method: "GET", url: "/api/v2/..%2f..%2fetc", status: 404, want: "NotFoundError"},

		{name: "empty room", method: "GET", url: scene, status: 404},
		{name: "scene without version", method: "PUT", url: scene, body: "1", status: 400, want: "If-Match"},
		{name: "new scene", method: "PUT", url: scene, body: "1", headers: []string{"If-None-Match", "*"}, status: 204},
		{name: "scene that is gone", method: "PUT", url: scene, body: "1", headers: []string{"If-Match", `"old"`}, status: 412, want: "ConflictError"},

		{name: "unknown file", method: "GET", url: file, status: 404},
		{name: "largest file", method: "PUT", url: file, body: strings.Repeat("x", maxFile), status: 204},
		{name: "too large file", method: "PUT", url: file, body: strings.Repeat("x", maxFile+1), status: 413},
		{name: "file of something else", method: "PUT", url: "/api/v1/files/others/r/f", body: "x", status: 404},
		{name: "file with an extension", method: "PUT", url: file + ".txt", body: "x", status: 404},

		{name: "export", method: "POST", url: export, body: "{}", status: 200, want: "<svg/>"},
		{name: "export, not a boolean", method: "POST", url: export + "?dark=x", body: "{}", status: 400, want: "must be"},
		{name: "export, not a number", method: "POST", url: export + "?scale=NaN", body: "{}", status: 400, want: "must be"},
		{name: "export, negative", method: "POST", url: export + "?width=-1", body: "{}", status: 400, want: "must be"},
		{name: "export, too large", method: "POST", url: export + "?side=1e9", body: "{}", status: 400, want: "must be"},

		{name: "app folder", method: "GET", url: "/assets", status: 404},
		{name: "app folder with slash", method: "GET", url: "/assets/", status: 404},
		{name: "unknown page", method: "GET", url: "/none", status: 404},
		{name: "unknown interface", method: "GET", url: "/api/none", status: 404},
		{name: "post to the app", method: "POST", url: "/", body: "x", status: 405},
		{name: "headers of the app", method: "HEAD", url: "/", status: 200},
		{name: "preflight", method: "OPTIONS", url: scene, headers: []string{"Origin", "http://friend.test", "Access-Control-Request-Method", "PUT"}, status: 204},
	} {
		t.Run(r.name, func(t *testing.T) {
			c, _ := newClient(t)
			c.expect(r)
		})
	}
}

func TestShare(t *testing.T) {
	c, _ := newClient(t)
	w := c.expect(request{method: "POST", url: "/api/v2/post/", body: "drawing", status: 200})
	id := strings.Split(w.Body.String(), `"`)[3]
	c.expect(request{method: "GET", url: "/api/v2/" + id, status: 200, want: "drawing"})
}

func TestReplaceScene(t *testing.T) {
	const url = "/api/v1/rooms/r/scene"
	for _, r := range []struct {
		name, header, value string // the version of the scene, if the value is empty
		status              int
		want                string // in the room afterwards
	}{
		{"same version", "If-Match", "", 204, "new"},
		{"other version", "If-Match", `"other"`, 412, "old"},
		{"expected none", "If-None-Match", "*", 412, "old"},
	} {
		t.Run(r.name, func(t *testing.T) {
			c, _ := newClient(t)
			c.expect(request{method: "PUT", url: url, body: "old", headers: []string{"If-None-Match", "*"}, status: 204})
			w := c.expect(request{method: "GET", url: url, status: 200, want: "old"})
			if r.value == "" {
				r.value = w.Header().Get("ETag")
			}
			c.expect(request{method: "PUT", url: url, body: "new", headers: []string{r.header, r.value}, status: r.status})
			c.expect(request{method: "GET", url: url, status: 200, want: r.want})
		})
	}
}

func TestFiles(t *testing.T) {
	for _, url := range []string{"/api/v1/files/rooms/r/f", "/api/v1/files/shareLinks/s/f"} {
		t.Run(url, func(t *testing.T) {
			c, _ := newClient(t)
			c.expect(request{method: "PUT", url: url, body: "image", status: 204})
			c.expect(request{method: "GET", url: url, status: 200, want: "image"})
		})
	}
}

func TestExportTooMuch(t *testing.T) {
	c, x := newClient(t)
	x.err = &port.Incomplete{Err: rough.ErrTooMuch}
	c.expect(request{method: "POST", url: "/api/v1/export/svg", body: "{}", status: 400, want: "too many lines"})
	if x.got.Work != maxWork {
		t.Errorf("the limit is %d", x.got.Work)
	}
}

func TestReplaceSharedFile(t *testing.T) {
	const url = "/api/v1/files/shareLinks/s/f"
	c, _ := newClient(t)
	c.expect(request{method: "PUT", url: url, body: "image", status: 204})
	c.expect(request{method: "PUT", url: url, body: "junk", status: 409, want: "ConflictError"})
	c.expect(request{method: "GET", url: url, status: 200, want: "image"})
}

func TestExportOptions(t *testing.T) {
	c, x := newClient(t)
	w := c.expect(request{method: "POST", url: "/api/v1/export/svg?dark=true&scale=2&padding=0&frame=f", body: "{}", status: 200})
	if !strings.HasPrefix(w.Header().Get("Content-Security-Policy"), "sandbox;") {
		t.Error("the image can act as a page")
	}
	if !x.got.Dark || x.got.Scale != 2 || x.got.Padding == nil || *x.got.Padding != 0 || x.got.Frame != "f" {
		t.Errorf("request %+v", x.got)
	}
}

func TestApp(t *testing.T) {
	for _, r := range []struct{ url, want, cache string }{
		{"/", "the app", "no-cache"},
		{"/index.html", "the app", "no-cache"},
		{"/assets/a.js", "script", forever},
		{"/fonts/f.woff2", "font", forever},
	} {
		t.Run(r.url, func(t *testing.T) {
			c, _ := newClient(t)
			w := c.expect(request{method: "GET", url: r.url, status: 200, want: r.want})
			if got := w.Header().Get("Cache-Control"); got != r.cache {
				t.Errorf("cached %q, want %q", got, r.cache)
			}
		})
	}
}

func TestOrigins(t *testing.T) {
	for _, r := range []struct{ name, origin, want string }{
		{"allowed", "http://friend.test", "http://friend.test"},
		{"other", "http://other.test", ""},
	} {
		t.Run(r.name, func(t *testing.T) {
			c, _ := newClient(t)
			if got := c.do("GET", "/healthz", "", "Origin", r.origin).Header().Get("Access-Control-Allow-Origin"); got != r.want {
				t.Errorf("told %q, want %q", got, r.want)
			}
		})
	}
}
