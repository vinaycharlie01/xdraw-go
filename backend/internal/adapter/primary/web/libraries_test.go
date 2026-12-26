package web

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/url"
	"strings"
	"testing"
)

const pngFile = "\x89PNG\r\n\x1a\n"

// form returns a submission as the web app sends it, without the field that
// is left out.
func form(t *testing.T, leftOut string) (body, contentType string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for _, f := range []struct{ name, value string }{
		{"xdrawLib", `{"type":"xdrawlib","libraryItems":[{}]}`},
		{"previewImage", pngFile},
		{"name", "<b>Clouds"}, {"authorName", "Ada"}, {"description", "All kinds"}, {"website", "https://ada.test"},
	} {
		if f.name == leftOut {
			continue
		}
		var err error
		if f.name == "xdrawLib" || f.name == "previewImage" {
			part, errPart := w.CreateFormFile(f.name, "blob")
			if errPart != nil {
				t.Fatal(errPart)
			}
			_, err = part.Write([]byte(f.value))
		} else {
			err = w.WriteField(f.name, f.value)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String(), w.FormDataContentType()
}

func TestSubmitLibrary(t *testing.T) {
	for _, r := range []struct {
		name, leftOut, contentType, origin string
		status                             int
		want                               string
	}{
		{name: "complete", status: 200, want: `{"url":"http://example.com/libraries/`},
		{name: "from the app on https", origin: "https://example.com", status: 200, want: `{"url":"https://example.com/libraries/`},
		{name: "without name", leftOut: "name", status: 400, want: "The name is missing."},
		{name: "without file", leftOut: "xdrawLib", status: 400, want: "xdrawLib is missing"},
		{name: "not a form", contentType: "text/plain", status: 400, want: "BadRequestError"},
		{name: "from another site", origin: "http://other.test", status: 403},
	} {
		t.Run(r.name, func(t *testing.T) {
			c, _ := newClient(t)
			body, contentType := form(t, r.leftOut)
			if r.contentType != "" {
				contentType = r.contentType
			}
			headers := []string{"Content-Type", contentType}
			if r.origin != "" {
				headers = append(headers, "Origin", r.origin)
			}
			c.expect(request{method: "POST", url: "/api/v1/libraries/submit", body: body, headers: headers, status: r.status, want: r.want})
		})
	}
}

func TestLibraryPages(t *testing.T) {
	c, _, libraries := newClientWithAI(t, nil)
	body, contentType := form(t, "")
	var submitted struct{ URL string }
	w := c.expect(request{method: "POST", url: "/api/v1/libraries/submit", body: body, headers: []string{"Content-Type", contentType}, status: 200})
	if err := json.Unmarshal(w.Body.Bytes(), &submitted); err != nil {
		t.Fatal(err)
	}
	page := strings.TrimPrefix(submitted.URL, "http://example.com")
	id := strings.TrimPrefix(page, "/libraries/")

	c.expect(request{method: "GET", url: "/libraries", status: 200, want: "There are none yet."})
	c.expect(request{method: "GET", url: page, status: 200, want: "Waiting for approval"})
	if err := libraries.Approve(t.Context(), id); err != nil {
		t.Fatal(err)
	}

	file := url.QueryEscape("http://example.com/libraries/" + id + "/file")
	for _, r := range []struct{ name, url, want, not string }{
		{"list", "/libraries", "&lt;b&gt;Clouds", "<b>Clouds"},
		{"approved", page, "by <a href=\"https://ada.test\"", "Waiting"},
		{"file", page + "/file", "xdrawlib", ""},
		{"preview", page + "/preview", pngFile, ""},
		{"back to the app", "/libraries?referrer=http://example.com/&token=me&target=tab", `href="http://example.com/#addLibrary=` + file + `&amp;token=me" target="tab"`, ""},
		{"back to an allowed site", "/libraries?referrer=http://friend.test/draw", `href="http://friend.test/draw#addLibrary=`, ""},
		{"back to another site", "/libraries?referrer=http://other.test/", `href="http://example.com/#addLibrary=`, "other.test"},
		{"back to a script", "/libraries?referrer=javascript:alert(1)", `href="http://example.com/#addLibrary=`, "javascript"},
	} {
		t.Run(r.name, func(t *testing.T) {
			c := client{t, c.h}
			w := c.expect(request{method: "GET", url: r.url, status: 200, want: r.want})
			if r.not != "" && strings.Contains(w.Body.String(), r.not) {
				t.Errorf("%q is in %s", r.not, w.Body)
			}
			if strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") && !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
				t.Error("the page may run scripts")
			}
		})
	}
	c.expect(request{method: "GET", url: "/libraries/none", status: 404})
	c.expect(request{method: "GET", url: "/libraries/none/file", status: 404})
}
