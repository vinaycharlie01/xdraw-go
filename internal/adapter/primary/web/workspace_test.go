package web

import (
	"net/http"
	"strings"
	"testing"
)

const drawingURL = workspacePath + "/drawing"

// openWorkspace returns the cookie of a new workspace.
func openWorkspace(c client, headers ...string) *http.Cookie {
	c.t.Helper()
	cookies := c.expect(request{method: "POST", url: workspacePath, headers: headers, status: 204}).Result().Cookies()
	if len(cookies) != 1 {
		c.t.Fatalf("cookies %v", cookies)
	}
	return cookies[0]
}

func TestWorkspaceCookie(t *testing.T) {
	c, _ := newClient(t)
	first := openWorkspace(c)
	if !first.HttpOnly || first.SameSite != http.SameSiteStrictMode || first.Secure || first.Path != workspacePath {
		t.Errorf("cookie %+v", first)
	}
	for _, r := range []struct {
		name, header, value string
		same, secure        bool
	}{
		{"again", "Cookie", first.String(), true, false},
		{"made up", "Cookie", workspaceCookie + "=../x", false, false},
		{"https", "X-Forwarded-Proto", "https", false, true},
	} {
		t.Run(r.name, func(t *testing.T) {
			got := openWorkspace(client{t, c.h}, r.header, r.value)
			if (got.Value == first.Value) != r.same || got.Secure != r.secure {
				t.Errorf("cookie %+v", got)
			}
		})
	}
}

// TestPlantedWorkspace is what a page of another subdomain can do: set a cookie
// for the whole domain, with a workspace that it can read. Browsers let no
// other host set one whose name starts with __Host-.
func TestPlantedWorkspace(t *testing.T) {
	const https = "X-Forwarded-Proto"
	c, _ := newClient(t)
	planted := "xdraw-workspace=" + openWorkspace(c).Value
	mine := openWorkspace(c, https, "https")
	if mine.Name != "__Host-xdraw-workspace" || mine.Path != "/" || mine.Domain != "" || !mine.Secure || !mine.HttpOnly || mine.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie %+v", mine)
	}
	kept := mine.Name + "=" + mine.Value
	if got := openWorkspace(c, https, "https", "Cookie", planted); strings.HasSuffix(planted, got.Value) {
		t.Error("the planted workspace is opened")
	}
	for _, cookies := range []string{kept, planted + "; " + kept, kept + "; " + planted} {
		if got := openWorkspace(c, https, "https", "Cookie", cookies); got.Value != mine.Value {
			t.Errorf("with %s it is another workspace", cookies)
		}
	}
	for _, r := range []request{
		{name: "planted", method: "GET", headers: []string{https, "https", "Cookie", planted}, status: 401},
		{name: "own", method: "GET", headers: []string{https, "https", "Cookie", kept}, status: 204},
		{name: "own without https", method: "GET", headers: []string{"Cookie", kept}, status: 401},
	} {
		t.Run(r.name, func(t *testing.T) {
			r.url = drawingURL
			client{t, c.h}.expect(r)
		})
	}
}

func TestWorkspace(t *testing.T) {
	const (
		settings = workspacePath + "/settings"
		image    = workspacePath + "/files/f"
	)
	c, _ := newClient(t)
	cookie := openWorkspace(c).String()
	created := c.expect(request{method: "PUT", url: drawingURL, body: "[1]", headers: []string{"Cookie", cookie, "If-None-Match", "*"}, status: 204})
	version := created.Header().Get("ETag")
	// in this order
	for _, r := range []request{
		{name: "read", method: "GET", url: drawingURL, status: 200, want: "[1]"},
		{name: "read the same version", method: "GET", url: drawingURL, headers: []string{"If-None-Match", version}, status: 304},
		{name: "nothing yet", method: "GET", url: workspacePath + "/chats", status: 204},
		{name: "save without version", method: "PUT", url: drawingURL, body: "[]", status: 400, want: "If-Match"},
		{name: "save over another version", method: "PUT", url: drawingURL, body: "[]", headers: []string{"If-Match", `"x"`}, status: 412},
		{name: "save", method: "PUT", url: drawingURL, body: "[2]", headers: []string{"If-Match", version}, status: 204},
		{name: "save over anything", method: "PUT", url: drawingURL, body: "[3]", headers: []string{"If-Match", "*"}, status: 204},
		{name: "not JSON", method: "PUT", url: drawingURL, body: "<", headers: []string{"If-Match", "*"}, status: 400, want: "JSON"},
		{name: "too large", method: "PUT", url: drawingURL, body: strings.Repeat("1", maxDrawing+1), headers: []string{"If-Match", "*"}, status: 413},
		{name: "unknown document", method: "GET", url: workspacePath + "/other", status: 404},
		{name: "set", method: "PATCH", url: settings, body: `{"theme":"dark"}`, status: 204},
		{name: "settings", method: "GET", url: settings, status: 200, want: `{"theme":"dark"}`},
		{name: "unknown image", method: "GET", url: image, status: 404},
		{name: "save an image", method: "PUT", url: image, body: `{"id":"f"}`, status: 204},
		{name: "image", method: "GET", url: image, status: 200, want: `{"id":"f"}`},
		{name: "from another site", method: "PUT", url: image, body: "{}", headers: []string{"Sec-Fetch-Site", "cross-site"}, status: 403},
	} {
		t.Run(r.name, func(t *testing.T) {
			c := client{t, c.h}
			r.headers = append(r.headers, "Cookie", cookie)
			c.expect(r)
			if r.status == 200 {
				r.headers, r.status, r.want = nil, 401, "WorkspaceError"
				c.expect(r)
			}
		})
	}
}

func TestCompression(t *testing.T) {
	c, _ := newClient(t)
	for _, r := range []struct{ url, accept, want string }{
		{"/", "gzip, br", "gzip"},
		{"/assets/a.js", "gzip", "gzip"},
		{"/assets/a.js", "", ""},
		{"/assets/b.js", "gzip, deflate, br", "br"},
		{"/assets/b.js", "br;q=0.5", "br"},
		{"/assets/b.js", "gzip, br;q=0", "gzip"},
		{"/assets/b.js", "", ""},
		{"/fonts/f.woff2", "gzip, br", ""},
	} {
		t.Run(r.url+" "+r.accept, func(t *testing.T) {
			w := client{t, c.h}.expect(request{method: "GET", url: r.url, headers: []string{"Accept-Encoding", r.accept}, status: 200})
			if got := w.Header().Get("Content-Encoding"); got != r.want {
				t.Errorf("encoding %q, want %q", got, r.want)
			}
		})
	}
}
