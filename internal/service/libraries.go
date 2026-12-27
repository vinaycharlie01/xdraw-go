package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	libraryIndex = "libraries/index"
	// maxWaiting keeps a flood of submissions from filling the index.
	maxWaiting = 500
	maxLine    = 200
	maxText    = 2000
)

// Libraries implements port.Libraries. The index holds everything but the
// files, so that one read is enough to list them.
type Libraries struct {
	blobs port.Blobs
	now   func() time.Time
}

var _ port.Libraries = (*Libraries)(nil)

// NewLibraries returns the libraries that are kept in blobs.
func NewLibraries(blobs port.Blobs, now func() time.Time) *Libraries {
	return &Libraries{blobs: blobs, now: now}
}

func libraryFile(id string) string    { return "libraries/files/" + id }
func libraryPreview(id string) string { return "libraries/previews/" + id }

// Submit stores a library until it is approved.
func (l *Libraries) Submit(ctx context.Context, s port.Submission) (port.Library, error) {
	if err := check(&s); err != nil {
		return port.Library{}, err
	}
	all, err := l.all(ctx)
	if err != nil {
		return port.Library{}, err
	}
	waiting := 0
	for _, other := range all {
		if !other.Approved {
			waiting++
		}
	}
	if waiting >= maxWaiting {
		return port.Library{}, port.Invalid("Too many libraries are waiting for approval. Try again later.")
	}
	s.ID, s.Submitted, s.Approved = rand.Text(), l.now().UTC(), false
	if err := l.blobs.Put(ctx, libraryFile(s.ID), s.File); err != nil {
		return port.Library{}, err
	}
	if err := l.blobs.Put(ctx, libraryPreview(s.ID), s.Preview); err != nil {
		return port.Library{}, err
	}
	return s.Library, l.change(ctx, func(all []port.Library) ([]port.Library, error) {
		return append(all, s.Library), nil
	})
}

// check also counts the items.
func check(s *port.Submission) error {
	for _, field := range []struct {
		name     string
		value    *string
		required bool
		most     int
	}{
		{"name", &s.Name, true, maxLine},
		{"author", &s.Author, true, maxLine},
		{"description", &s.Description, true, maxText},
		{"GitHub username", &s.GitHub, false, maxLine},
		{"Twitter username", &s.Twitter, false, maxLine},
		{"website", &s.Website, false, maxText},
	} {
		*field.value = strings.TrimSpace(*field.value)
		switch {
		case field.required && *field.value == "":
			return port.Invalid("The " + field.name + " is missing.")
		case utf8.RuneCountInString(*field.value) > field.most:
			return port.Invalid("The " + field.name + " is too long.")
		}
	}
	s.GitHub, s.Twitter = strings.TrimPrefix(s.GitHub, "@"), strings.TrimPrefix(s.Twitter, "@")
	if s.GitHub != "" && !validID(s.GitHub) || s.Twitter != "" && !validID(s.Twitter) {
		return port.Invalid("The usernames may only have letters, digits, - and _.")
	}
	if s.Website != "" {
		u, err := url.Parse(s.Website)
		if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" {
			return port.Invalid("The website must be an address that starts with https://.")
		}
	}
	if t := http.DetectContentType(s.Preview); t != "image/jpeg" && t != "image/png" {
		return port.Invalid("The preview must be a JPEG or PNG image.")
	}
	// "excalidrawlib" is the type of libraries from before the rename to xdraw.
	var file struct {
		Type         string            `json:"type"`
		LibraryItems []json.RawMessage `json:"libraryItems"`
		Library      []json.RawMessage `json:"library"` // version 1
	}
	if err := json.Unmarshal(s.File, &file); err != nil || (file.Type != "xdrawlib" && file.Type != "excalidrawlib") {
		return port.Invalid("The file isn't an Xdraw library.")
	}
	if s.Items = len(file.LibraryItems) + len(file.Library); s.Items == 0 {
		return port.Invalid("The library is empty.")
	}
	return nil
}

// change replaces the index.
func (l *Libraries) change(ctx context.Context, change func([]port.Library) ([]port.Library, error)) error {
	return l.blobs.Update(ctx, libraryIndex, func(old []byte) ([]byte, error) {
		var all []port.Library
		if old != nil {
			if err := json.Unmarshal(old, &all); err != nil {
				return nil, err
			}
		}
		all, err := change(all)
		if err != nil {
			return nil, err
		}
		return json.Marshal(all)
	})
}

func (l *Libraries) all(ctx context.Context) ([]port.Library, error) {
	data, err := l.blobs.Get(ctx, libraryIndex)
	if errors.Is(err, port.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all []port.Library
	return all, json.Unmarshal(data, &all)
}

// Approved returns the libraries for everyone.
func (l *Libraries) Approved(ctx context.Context) ([]port.Library, error) {
	all, err := l.all(ctx)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(x port.Library) bool { return !x.Approved })
	slices.Reverse(all) // they are added at the end
	return all, nil
}

func find(all []port.Library, id string) (int, error) {
	i := slices.IndexFunc(all, func(x port.Library) bool { return x.ID == id })
	if i < 0 {
		return 0, port.ErrNotFound
	}
	return i, nil
}

// Library returns a library, approved or not.
func (l *Libraries) Library(ctx context.Context, id string) (port.Library, error) {
	all, err := l.all(ctx)
	if err != nil {
		return port.Library{}, err
	}
	i, err := find(all, id)
	if err != nil {
		return port.Library{}, err
	}
	return all[i], nil
}

// File returns the shapes.
func (l *Libraries) File(ctx context.Context, id string) ([]byte, error) {
	if _, err := l.Library(ctx, id); err != nil {
		return nil, err
	}
	return l.blobs.Get(ctx, libraryFile(id))
}

// Preview returns the picture of the shapes.
func (l *Libraries) Preview(ctx context.Context, id string) ([]byte, error) {
	if _, err := l.Library(ctx, id); err != nil {
		return nil, err
	}
	return l.blobs.Get(ctx, libraryPreview(id))
}

// Approve shows a library to everyone.
func (l *Libraries) Approve(ctx context.Context, id string) error {
	err := l.change(ctx, func(all []port.Library) ([]port.Library, error) {
		i, err := find(all, id)
		if err != nil {
			return nil, err
		}
		all[i].Approved = true
		return all, nil
	})
	if err == nil {
		slog.Info("a library was approved", "id", id)
	}
	return err
}

// Remove takes a library back, approved or not.
func (l *Libraries) Remove(ctx context.Context, id string) error {
	err := l.change(ctx, func(all []port.Library) ([]port.Library, error) {
		i, err := find(all, id)
		if err != nil {
			return nil, err
		}
		return slices.Delete(all, i, i+1), nil
	})
	if err != nil {
		return err
	}
	slog.Info("a library was removed", "id", id)
	// nothing can be deleted from the storage, but it can be emptied
	return errors.Join(l.blobs.Put(ctx, libraryFile(id), nil), l.blobs.Put(ctx, libraryPreview(id), nil))
}
