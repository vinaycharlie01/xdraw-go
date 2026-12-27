// Package web serves the React app, and over HTTP what it keeps on the server.
package web

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"
	"strconv"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	// maxDrawing is the size of the largest drawing.
	maxDrawing = 16 << 20
	// maxWork is how much of rough.Work an export may take: a few seconds.
	maxWork = 8_000_000
	// maxFile is FILE_UPLOAD_MAX_BYTES of the web app.
	maxFile = 4 << 20
)

// Config is what the server is made of.
type Config struct {
	Storage    port.Storage
	Workspaces port.Workspaces
	Exporter   port.Exporter
	Libraries  port.Libraries
	AI         port.AI      // nil if it isn't set up
	Relay      http.Handler // for /socket.io/
	App        fs.FS        // the built React app; nil for none
	Origins    []string     // other origins whose pages may use the server
}

type server struct{ Config }

// New returns the handler for everything. The origins must be valid.
func New(c Config) (http.Handler, error) {
	s := &server{c}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok\n") })
	mux.Handle("/socket.io/", c.Relay)

	mux.HandleFunc("POST /api/v2/post/{$}", s.share)
	mux.HandleFunc("GET /api/v2/{id}", s.shared)
	mux.HandleFunc("GET /api/v1/rooms/{room}/scene", s.scene)
	mux.HandleFunc("PUT /api/v1/rooms/{room}/scene", s.saveScene)
	mux.HandleFunc("GET /api/v1/files/{owner}/{ownerID}/{id}", s.file)
	mux.HandleFunc("PUT /api/v1/files/{owner}/{ownerID}/{id}", s.saveFile)
	mux.HandleFunc("POST /api/v1/export/svg", s.svg)
	mux.HandleFunc("GET /libraries", s.libraries)
	mux.HandleFunc("GET /libraries/{id}", s.library)
	mux.HandleFunc("GET /libraries/{id}/file", s.libraryFile)
	mux.HandleFunc("GET /libraries/{id}/preview", s.libraryPreview)

	// other sites must not use these through the browsers of their visitors
	sameSite := http.NewCrossOriginProtection()
	for _, origin := range c.Origins {
		if err := sameSite.AddTrustedOrigin(origin); err != nil {
			return nil, err
		}
	}
	for pattern, handle := range map[string]http.HandlerFunc{
		"POST /api/v1/libraries/submit":                      s.submitLibrary,
		"POST /api/v1/ai/text-to-diagram/chat-streaming":     s.diagram,
		"POST /api/v1/ai/diagram-to-code/generate-streaming": s.page,

		"POST " + workspacePath:                s.openWorkspace,
		"GET " + workspacePath + "/{document}": s.inWorkspace(s.document),
		"PUT " + workspacePath + "/{document}": s.inWorkspace(s.saveDocument),
		"PATCH " + workspacePath + "/settings": s.inWorkspace(s.changeSettings),
		"GET " + workspacePath + "/files/{id}": s.inWorkspace(s.image),
		"PUT " + workspacePath + "/files/{id}": s.inWorkspace(s.saveImage),
	} {
		mux.Handle(pattern, sameSite.Handler(handle))
	}
	mux.HandleFunc("/api/", http.NotFound)
	if c.App != nil {
		mux.Handle("/", app(c.App))
	}
	return logRequests(s.allowOrigins(mux)), nil
}

// scheme returns how the browser reaches the server, maybe through a proxy.
func scheme(r *http.Request) string {
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		return "https"
	}
	return "http"
}

// allowOrigins sets the headers for pages of other origins.
func (s *server) allowOrigins(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "origin")
		if len(s.Origins) > 0 {
			h.Add("Vary", "Origin")
		}
		if origin := r.Header.Get("Origin"); origin != "" && slices.Contains(s.Origins, origin) {
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true") // for the workspace
			h.Set("Access-Control-Expose-Headers", "ETag, X-Ratelimit-Limit, X-Ratelimit-Remaining")
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				h.Set("Access-Control-Allow-Methods", "GET, PATCH, POST, PUT")
				h.Set("Access-Control-Allow-Headers", "Content-Type, If-Match, If-None-Match")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// fail answers with an error, in the shape the web app looks for.
func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, class := http.StatusInternalServerError, "InternalError"
	message := "Something went wrong on the server."
	var tooLarge *http.MaxBytesError
	var invalid port.Invalid
	switch {
	case errors.As(err, &tooLarge):
		status, class = http.StatusRequestEntityTooLarge, "RequestTooLargeError"
		message = "The limit is " + strconv.FormatInt(tooLarge.Limit>>20, 10) + " MiB."
	case errors.Is(err, port.ErrNotFound), errors.Is(err, port.ErrInvalidID):
		status, class, message = http.StatusNotFound, "NotFoundError", "There is nothing at this address."
	case errors.Is(err, errNoWorkspace):
		status, class, message = http.StatusUnauthorized, "WorkspaceError", "This browser has no workspace yet."
	case errors.Is(err, port.ErrConflict):
		status, class, message = http.StatusPreconditionFailed, "ConflictError", "The drawing was changed meanwhile."
	case errors.As(err, &invalid):
		status, class, message = http.StatusBadRequest, "BadRequestError", invalid.Error()
	case errors.Is(err, rough.ErrTooMuch):
		status, class, message = http.StatusBadRequest, "BadRequestError", "The drawing takes too many lines to draw. Make it smaller or use solid fills."
	case errors.Is(err, port.ErrStored):
		status, class, message = http.StatusConflict, "ConflictError", "An image of a shared drawing can't be changed."
	case errors.Is(err, errRequest), errors.Is(err, drawing.ErrNotDrawing), errors.Is(err, export.ErrNoFrame):
		status, class, message = http.StatusBadRequest, "BadRequestError", err.Error()
	case r.Context().Err() != nil:
		return // nobody is left to answer
	default:
		slog.Error("request failed", "method", r.Method, "route", r.Pattern, "error", withoutPath(err))
	}
	writeJSON(w, status, map[string]string{"error_class": class, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client is gone if it fails
}

var errRequest = errors.New("bad request")

func body(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	switch tooLarge := (*http.MaxBytesError)(nil); {
	case errors.As(err, &tooLarge):
		return nil, err
	case err != nil, len(data) == 0:
		return nil, errors.Join(errRequest, errors.New("the body is empty or was cut off"))
	}
	return data, nil
}

// writeData answers with encrypted data.
func writeData(w http.ResponseWriter, cache string, data []byte) {
	writeAs(w, "application/octet-stream", cache, data)
}

func writeAs(w http.ResponseWriter, kind, cache string, data []byte) {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", cache)
	_, _ = w.Write(data) //nolint:gosec // never a page: see the content types and nosniff
}

const (
	forever = "public, max-age=31536000"
	never   = "no-store"
)

func (s *server) share(w http.ResponseWriter, r *http.Request) {
	data, err := body(w, r, maxDrawing)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := s.Storage.Share(r.Context(), data)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

func (s *server) shared(w http.ResponseWriter, r *http.Request) {
	data, err := s.Storage.Shared(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeData(w, forever, data)
}

func (s *server) scene(w http.ResponseWriter, r *http.Request) {
	data, version, err := s.Storage.Scene(r.Context(), r.PathValue("room"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("ETag", strconv.Quote(version))
	writeData(w, never, data)
}

// saveScene needs If-Match with the version that is replaced, or
// "If-None-Match: *" for a new room.
func (s *server) saveScene(w http.ResponseWriter, r *http.Request) {
	version, err := requiredVersion(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data, err := body(w, r, maxDrawing)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	version, err = s.Storage.SaveScene(r.Context(), r.PathValue("room"), version, data)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("ETag", strconv.Quote(version))
	w.WriteHeader(http.StatusNoContent)
}

func fileRef(r *http.Request) port.FileRef {
	return port.FileRef{
		Owner: port.FileOwner(r.PathValue("owner")), OwnerID: r.PathValue("ownerID"), ID: r.PathValue("id"),
	}
}

func (s *server) file(w http.ResponseWriter, r *http.Request) {
	data, err := s.Storage.File(r.Context(), fileRef(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeData(w, forever, data)
}

func (s *server) saveFile(w http.ResponseWriter, r *http.Request) {
	data, err := body(w, r, maxFile)
	if err == nil {
		err = s.Storage.SaveFile(r.Context(), fileRef(r), data)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// svg turns the .xdraw file in the body into an image.
func (s *server) svg(w http.ResponseWriter, r *http.Request) {
	request, err := exportRequest(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data, err := body(w, r, maxDrawing)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	request.Work = maxWork
	svg, err := s.Exporter.SVG(r.Context(), data, request)
	if incomplete := (*port.Incomplete)(nil); err != nil && (!errors.As(err, &incomplete) || errors.Is(err, rough.ErrTooMuch)) {
		s.fail(w, r, err)
		return
	}
	if err != nil {
		slog.Warn("an exported image is incomplete", "error", err)
	}
	h := w.Header()
	h.Set("Content-Type", "image/svg+xml; charset=utf-8")
	h.Set("Cache-Control", never)
	// the drawing is anybody's: it must not act as a page of this server
	h.Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:")
	_, _ = io.WriteString(w, svg)
}

func exportRequest(r *http.Request) (port.ExportRequest, error) {
	q := r.URL.Query()
	var e port.ExportRequest
	e.Background, e.Frame = q.Get("background"), q.Get("frame")
	for name, to := range map[string]*bool{"dark": &e.Dark, "transparent": &e.NoBackground, "noFonts": &e.NoFonts} {
		if q.Has(name) {
			on, err := strconv.ParseBool(q.Get(name))
			if err != nil {
				return e, errors.Join(errRequest, errors.New(name+" must be true or false"))
			}
			*to = on
		}
	}
	const most = 1e6
	for name, set := range map[string]func(float64){
		"padding": func(x float64) { e.Padding = &x },
		"width":   func(x float64) { e.Width = &x },
		"height":  func(x float64) { e.Height = &x },
		"scale":   func(x float64) { e.Scale = x },
		"side":    func(x float64) { e.Side = x },
		"maxSide": func(x float64) { e.MaxSide = x },
	} {
		if q.Has(name) {
			x, err := strconv.ParseFloat(q.Get(name), 64)
			if err != nil || !(x >= 0) || x > most {
				return e, errors.Join(errRequest, errors.New(name+" must be a number from 0 to 1000000"))
			}
			set(x)
		}
	}
	return e, nil
}
