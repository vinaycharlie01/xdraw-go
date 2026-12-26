package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

const (
	png     = "\x89PNG\r\n\x1a\n"
	oneItem = `{"type":"xdrawlib","version":2,"libraryItems":[{}]}`
)

func submission() port.Submission {
	return port.Submission{
		Library: port.Library{Name: "Clouds", Author: "Ada", Description: "All kinds"},
		File:    []byte(oneItem), Preview: []byte(png),
	}
}

func TestSubmit(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*port.Submission)
		want   string // part of the error; none if empty
	}{
		{"minimal", func(*port.Submission) {}, ""},
		{"version 1", func(s *port.Submission) { s.File = []byte(`{"type":"xdrawlib","library":[[]]}`) }, ""},
		{"from before the rename", func(s *port.Submission) { s.File = []byte(`{"type":"excalidrawlib","version":2,"libraryItems":[{}]}`) }, ""},
		{"with links", func(s *port.Submission) { s.GitHub, s.Twitter, s.Website = "@ada", "ada_l", "https://ada.test" }, ""},
		{"no name", func(s *port.Submission) { s.Name = " " }, "name is missing"},
		{"no author", func(s *port.Submission) { s.Author = "" }, "author is missing"},
		{"no description", func(s *port.Submission) { s.Description = "" }, "description is missing"},
		{"long name", func(s *port.Submission) { s.Name = strings.Repeat("é", maxLine+1) }, "too long"},
		{"username with a path", func(s *port.Submission) { s.GitHub = "ada/../x" }, "usernames"},
		{"script as website", func(s *port.Submission) { s.Website = "javascript:alert(1)" }, "https://"},
		{"page as preview", func(s *port.Submission) { s.Preview = []byte("<html>") }, "JPEG or PNG"},
		{"not JSON", func(s *port.Submission) { s.File = []byte("x") }, "isn't an Xdraw library"},
		{"a drawing", func(s *port.Submission) { s.File = []byte(`{"type":"xdraw"}`) }, "isn't an Xdraw library"},
		{"empty library", func(s *port.Submission) { s.File = []byte(`{"type":"xdrawlib"}`) }, "empty"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := submission()
			// not for the client to decide
			s.ID, s.Approved = "mine", true
			c.change(&s)
			got, err := NewLibraries(fakeBlobs{}, time.Now).Submit(t.Context(), s)
			var invalid port.Invalid
			switch {
			case c.want != "":
				if !errors.As(err, &invalid) || !strings.Contains(err.Error(), c.want) {
					t.Errorf("error %v, want %q", err, c.want)
				}
			case err != nil:
				t.Error(err)
			case got.ID == "mine" || got.Approved || got.Items != 1:
				t.Errorf("stored %+v", got)
			}
		})
	}
}

func TestApproval(t *testing.T) {
	for _, c := range []struct {
		name     string
		do       func(l *Libraries, id string) error
		listed   int
		existing error // of asking for it by its id
	}{
		{"waiting", func(*Libraries, string) error { return nil }, 0, nil},
		{"approved", func(l *Libraries, id string) error { return l.Approve(t.Context(), id) }, 1, nil},
		{"removed", func(l *Libraries, id string) error {
			return errors.Join(l.Approve(t.Context(), id), l.Remove(t.Context(), id))
		}, 0, port.ErrNotFound},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := NewLibraries(fakeBlobs{}, time.Now)
			s, err := l.Submit(t.Context(), submission())
			if err != nil {
				t.Fatal(err)
			}
			if err := c.do(l, s.ID); err != nil {
				t.Fatal(err)
			}
			if all, err := l.Approved(t.Context()); err != nil || len(all) != c.listed {
				t.Errorf("listed %v, error %v", all, err)
			}
			_, errFile := l.File(t.Context(), s.ID)
			_, errPreview := l.Preview(t.Context(), s.ID)
			if !errors.Is(errFile, c.existing) || !errors.Is(errPreview, c.existing) {
				t.Errorf("errors %v, %v, want %v", errFile, errPreview, c.existing)
			}
		})
	}
}

func TestUnknownLibrary(t *testing.T) {
	l := NewLibraries(fakeBlobs{}, time.Now)
	for name, do := range map[string]func() error{
		"approve": func() error { return l.Approve(t.Context(), "x") },
		"remove":  func() error { return l.Remove(t.Context(), "x") },
		"read":    func() error { _, err := l.File(t.Context(), "../x"); return err },
	} {
		t.Run(name, func(t *testing.T) {
			if err := do(); !errors.Is(err, port.ErrNotFound) {
				t.Errorf("error %v", err)
			}
		})
	}
}

func TestTooManyWaiting(t *testing.T) {
	blobs := fakeBlobs{libraryIndex: "[" + strings.Repeat("{},", maxWaiting-1) + "{}]"}
	if _, err := NewLibraries(blobs, time.Now).Submit(t.Context(), submission()); err == nil || len(blobs) != 1 {
		t.Errorf("error %v, stored %d", err, len(blobs))
	}
}
