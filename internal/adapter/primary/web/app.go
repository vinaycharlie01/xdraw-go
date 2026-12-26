package web

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
)

// compressed are the kinds of files that get smaller by it.
var compressed = map[string]string{
	".css":         "text/css; charset=utf-8",
	".html":        "text/html; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".svg":         "image/svg+xml",
	".wasm":        "application/wasm",
	".webmanifest": "application/manifest+json",
}

// app serves a built web app with the caching each file allows.
func app(files fs.FS) http.Handler {
	var zipped sync.Map // by name; the files don't change while it runs
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		info, err := fs.Stat(files, name)
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-cache") // ask every time whether it changed
		if strings.HasPrefix(name, "assets/") || strings.HasSuffix(name, ".woff2") {
			h.Set("Cache-Control", forever) // another version has another name
		}
		kind, compress := compressed[path.Ext(name)]
		if !compress {
			http.ServeFileFS(w, r, files, name) //nolint:gosec // cleaned above, and fs.FS refuses to leave its root
			return
		}
		h.Set("Content-Type", kind)
		h.Set("Vary", "Accept-Encoding")
		accepted := r.Header.Get("Accept-Encoding")
		if accepts(accepted, "br") {
			// made by the build, for it takes too long to do here
			if small, err := fs.ReadFile(files, name+".br"); err == nil {
				h.Set("Content-Encoding", "br")
				http.ServeContent(w, r, "", info.ModTime(), bytes.NewReader(small))
				return
			}
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if accepts(accepted, "gzip") {
			small, ok := zipped.Load(name)
			if !ok {
				small, _ = zipped.LoadOrStore(name, zip(data))
			}
			data = small.([]byte) //nolint:forcetypeassert // nothing else is stored
			h.Set("Content-Encoding", "gzip")
		}
		http.ServeContent(w, r, "", info.ModTime(), bytes.NewReader(data))
	})
}

// accepts tells whether the browser takes the encoding. "br;q=0" refuses it.
func accepts(header, encoding string) bool {
	for part := range strings.SplitSeq(header, ",") {
		name, quality, _ := strings.Cut(part, ";")
		if strings.TrimSpace(name) == encoding {
			refused := strings.TrimRight(strings.TrimSpace(quality), "0") // q=0, q=0.0
			return refused != "q=" && refused != "q=0."
		}
	}
	return false
}

func zip(data []byte) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	_, _ = z.Write(data) // a buffer doesn't fail
	_ = z.Close()
	return b.Bytes()
}
