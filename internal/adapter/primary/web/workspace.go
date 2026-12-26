package web

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	workspaceCookie = "xdraw-workspace"
	// hostPrefix has browsers refuse the cookie from any host but this one.
	// Otherwise a page of another subdomain could give the browser a workspace
	// that it can read.
	hostPrefix    = "__Host-"
	workspacePath = "/api/v1/workspace"
	// workspaceAge is the longest that browsers keep a cookie.
	workspaceAge = 400 * 24 * 60 * 60
	maxSettings  = 256 << 10
	// maxImage is for an image of the largest size, as a data URL in JSON.
	maxImage = 8 << 20
)

var errNoWorkspace = errors.New("no workspace")

// cookiePlace returns the name and path of the cookie. Only with https can it
// have the prefix, which also needs the path to be the root. A cookie without
// the prefix is then ignored, as anyone could have set it.
func cookiePlace(r *http.Request) (name, path string) {
	if scheme(r) == "https" {
		return hostPrefix + workspaceCookie, "/"
	}
	return workspaceCookie, workspacePath
}

// openWorkspace gives the browser a workspace if it has none. Scripts can't
// read the cookie, and other sites can't make the browser send it.
func (s *server) openWorkspace(w http.ResponseWriter, r *http.Request) {
	id, err := s.workspace(r)
	if err != nil {
		id = s.Workspaces.Create()
	}
	name, path := cookiePlace(r)
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure whenever the browser uses https
		Name: name, Value: id, Path: path, MaxAge: workspaceAge,
		HttpOnly: true, Secure: scheme(r) == "https", SameSite: http.SameSiteStrictMode,
	})
	w.Header().Set("Cache-Control", never)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) workspace(r *http.Request) (string, error) {
	name, _ := cookiePlace(r)
	c, err := r.Cookie(name)
	if err != nil || !s.Workspaces.Valid(c.Value) {
		return "", errNoWorkspace
	}
	return c.Value, nil
}

// inWorkspace calls handle with the workspace of the browser.
func (s *server) inWorkspace(handle func(w http.ResponseWriter, r *http.Request, id string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := s.workspace(r)
		if err == nil {
			err = handle(w, r, id)
		}
		if err != nil {
			s.fail(w, r, err)
		}
	}
}

// writeDocument answers with JSON, unless the browser has this version.
func writeDocument(w http.ResponseWriter, r *http.Request, version string, data []byte) {
	tag := strconv.Quote(version)
	w.Header().Set("ETag", tag)
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeAs(w, "application/json", never, data)
}

func (s *server) document(w http.ResponseWriter, r *http.Request, id string) error {
	data, version, err := s.Workspaces.Document(r.Context(), id, r.PathValue("document"))
	if errors.Is(err, port.ErrNotFound) {
		// a new workspace isn't an error
		w.Header().Set("Cache-Control", never)
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	if err == nil {
		writeDocument(w, r, version, data)
	}
	return err
}

// requiredVersion returns the version that a request may replace: that in
// If-Match, or none for "If-None-Match: *".
func requiredVersion(r *http.Request) (string, error) {
	version := strings.Trim(r.Header.Get("If-Match"), `"`)
	if version == "" && r.Header.Get("If-None-Match") != "*" {
		return "", errors.Join(errRequest, errors.New("either If-Match or If-None-Match: * is required"))
	}
	return version, nil
}

func (s *server) saveDocument(w http.ResponseWriter, r *http.Request, id string) error {
	version, err := requiredVersion(r)
	if err != nil {
		return err
	}
	data, err := body(w, r, maxDrawing)
	if err != nil {
		return err
	}
	version, err = s.Workspaces.Save(r.Context(), id, r.PathValue("document"), version, data)
	if err != nil {
		return err
	}
	w.Header().Set("ETag", strconv.Quote(version))
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) changeSettings(w http.ResponseWriter, r *http.Request, id string) error {
	data, err := body(w, r, maxSettings)
	if err == nil {
		err = s.Workspaces.Set(r.Context(), id, data)
	}
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
	}
	return err
}

func (s *server) image(w http.ResponseWriter, r *http.Request, id string) error {
	data, err := s.Workspaces.Image(r.Context(), id, r.PathValue("id"))
	if err == nil {
		writeAs(w, "application/json", never, data)
	}
	return err
}

func (s *server) saveImage(w http.ResponseWriter, r *http.Request, id string) error {
	data, err := body(w, r, maxImage)
	if err == nil {
		err = s.Workspaces.SaveImage(r.Context(), id, r.PathValue("id"), data)
	}
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
	}
	return err
}
