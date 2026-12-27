package web

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	maxLibrary = 16 << 20
	maxPreview = 4 << 20
)

type libraryView struct {
	port.Library
	Add string // address of the app that adds the library
}

// libraries shows the approved libraries.
func (s *server) libraries(w http.ResponseWriter, r *http.Request) {
	all, err := s.Libraries.Approved(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.showLibraries(w, r, all, false)
}

// library shows one, also while it waits for approval.
func (s *server) library(w http.ResponseWriter, r *http.Request) {
	l, err := s.Libraries.Library(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.showLibraries(w, r, []port.Library{l}, true)
}

func (s *server) showLibraries(w http.ResponseWriter, r *http.Request, all []port.Library, single bool) {
	q := r.URL.Query()
	app := s.appAddress(r, q.Get("referrer"))
	views := make([]libraryView, len(all))
	for i, l := range all {
		add := *app
		file := url.URL{Scheme: app.Scheme, Host: r.Host, Path: "/libraries/" + l.ID + "/file"}
		added := url.Values{"addLibrary": {file.String()}}
		if token := q.Get("token"); token != "" {
			added.Set("token", token)
		}
		views[i] = libraryView{Library: l, Add: add.String() + "#" + added.Encode()}
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", never)
	// it shares its origin with the drawings of the app: no scripts
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	err := librariesPage.Execute(w, map[string]any{
		"Libraries": views, "Single": single, "App": app.String(), "Target": q.Get("target"), "Dark": q.Get("theme") == "dark",
	})
	if err != nil {
		slog.Debug("page not sent", "error", err)
	}
}

// appAddress returns where the visitor came from, if that is an app which
// belongs to this server, and the app of the server otherwise.
func (s *server) appAddress(r *http.Request, referrer string) *url.URL {
	if u, err := url.Parse(referrer); err == nil && (u.Scheme == "http" || u.Scheme == "https") &&
		(u.Host == r.Host || slices.Contains(s.Origins, u.Scheme+"://"+u.Host)) {
		return &url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}
	}
	return &url.URL{Scheme: scheme(r), Host: r.Host, Path: "/"}
}

func (s *server) libraryFile(w http.ResponseWriter, r *http.Request) {
	data, err := s.Libraries.File(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="library.xdrawlib"`)
	writeAs(w, "application/json", "no-cache", data)
}

func (s *server) libraryPreview(w http.ResponseWriter, r *http.Request) {
	data, err := s.Libraries.Preview(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeAs(w, http.DetectContentType(data), "no-cache", data) // JPEG or PNG, see Submit
}

// submitLibrary takes the form of the "Publish library" dialog.
func (s *server) submitLibrary(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLibrary+maxPreview)
	err := r.ParseMultipartForm(maxLibrary + maxPreview) //nolint:gosec // limited above
	if tooLarge := (*http.MaxBytesError)(nil); err != nil && !errors.As(err, &tooLarge) {
		err = errors.Join(errRequest, err)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	submission := port.Submission{Library: port.Library{
		Name: r.PostFormValue("name"), Description: r.PostFormValue("description"), Author: r.PostFormValue("authorName"),
		GitHub: r.PostFormValue("githubHandle"), Twitter: r.PostFormValue("twitterHandle"), Website: r.PostFormValue("website"),
	}}
	for name, to := range map[string]*[]byte{"xdrawLib": &submission.File, "previewImage": &submission.Preview} {
		if *to, err = formFile(r, name); err != nil {
			s.fail(w, r, errors.Join(errRequest, err))
			return
		}
	}
	l, err := s.Libraries.Submit(r.Context(), submission)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	slog.Info("a library waits for approval", "id", l.ID, "name", l.Name)
	// absolute, since the app may be on another origin
	page := &url.URL{Scheme: s.appAddress(r, r.Header.Get("Origin")).Scheme, Host: r.Host, Path: "/libraries/" + l.ID}
	writeJSON(w, http.StatusOK, map[string]string{"url": page.String()})
}

func formFile(r *http.Request, name string) ([]byte, error) {
	f, _, err := r.FormFile(name)
	if err != nil {
		return nil, errors.New(strings.TrimSpace(name) + " is missing")
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}
