package service

import (
	"context"
	"crypto/rand"
	"encoding/json"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// Workspaces implements port.Workspaces.
type Workspaces struct{ blobs port.Blobs }

var _ port.Workspaces = (*Workspaces)(nil)

// NewWorkspaces returns workspaces that keep their data in blobs.
func NewWorkspaces(blobs port.Blobs) *Workspaces { return &Workspaces{blobs: blobs} }

const (
	settings  = "settings"
	notJSON   = port.Invalid("This isn't JSON.")
	idLength  = 26 // of rand.Text
	workspace = "workspaces/"
	// maxSettings is for all of them together, as each change adds to them.
	maxSettings = 256 << 10
	tooMany     = port.Invalid("These are too many settings.")
)

// replaceable are the documents that are saved as a whole.
var replaceable = map[string]bool{"drawing": true, "library": true, "chats": true}

// Create returns a new id. There is nothing to store yet.
func (*Workspaces) Create() string { return rand.Text() }

// Valid reports whether Create could have returned the id.
func (*Workspaces) Valid(id string) bool { return len(id) == idLength && validID(id) }

func (w *Workspaces) key(id, name string) (string, error) {
	if !w.Valid(id) || !replaceable[name] && name != settings {
		return "", port.ErrInvalidID
	}
	return workspace + id + "/" + name, nil
}

// Document returns a document.
func (w *Workspaces) Document(ctx context.Context, id, name string) ([]byte, string, error) {
	key, err := w.key(id, name)
	if err != nil {
		return nil, "", err
	}
	data, err := w.blobs.Get(ctx, key)
	return data, version(data), err
}

// Save replaces a document.
func (w *Workspaces) Save(ctx context.Context, id, name, old string, data []byte) (string, error) {
	key, err := w.key(id, name)
	switch {
	case err != nil:
		return "", err
	case !replaceable[name]:
		return "", port.ErrInvalidID
	case !json.Valid(data):
		return "", notJSON
	}
	return version(data), w.blobs.Update(ctx, key, func(current []byte) ([]byte, error) {
		if old != port.AnyVersion && version(current) != old {
			return nil, port.ErrConflict
		}
		return data, nil
	})
}

// Set changes some of the settings.
func (w *Workspaces) Set(ctx context.Context, id string, changes []byte) error {
	key, err := w.key(id, settings)
	if err != nil {
		return err
	}
	return w.blobs.Update(ctx, key, func(current []byte) ([]byte, error) {
		all := map[string]json.RawMessage{}
		if current != nil {
			if err := json.Unmarshal(current, &all); err != nil {
				return nil, err
			}
		}
		if err := json.Unmarshal(changes, &all); err != nil || all == nil {
			return nil, notJSON
		}
		data, err := json.Marshal(all)
		if err == nil && len(data) > max(maxSettings, len(current)) {
			return nil, tooMany
		}
		return data, err
	})
}

func (w *Workspaces) imageKey(id, image string) (string, error) {
	if !w.Valid(id) || !validID(image) {
		return "", port.ErrInvalidID
	}
	return workspace + id + "/files/" + image, nil
}

// Image returns an image.
func (w *Workspaces) Image(ctx context.Context, id, image string) ([]byte, error) {
	key, err := w.imageKey(id, image)
	if err != nil {
		return nil, err
	}
	return w.blobs.Get(ctx, key)
}

// SaveImage stores an image.
func (w *Workspaces) SaveImage(ctx context.Context, id, image string, data []byte) error {
	key, err := w.imageKey(id, image)
	switch {
	case err != nil:
		return err
	case !json.Valid(data):
		return notJSON
	}
	return w.blobs.Put(ctx, key, data)
}
