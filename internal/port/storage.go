package port

import (
	"context"
	"errors"
)

// Errors of the storage ports.
var (
	// ErrNotFound is returned for something that was never stored.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned when someone else changed what is being changed.
	ErrConflict = errors.New("changed by someone else meanwhile")
	// ErrStored is returned for other data under the id of what never changes.
	ErrStored = errors.New("already stored")
	// ErrInvalidID is returned for an id that no client makes.
	ErrInvalidID = errors.New("invalid id")
)

// Storage is the incoming port for what the web app keeps on the server.
// Everything in it is encrypted by the browser: the server never has the keys.
type Storage interface {
	// Share stores a drawing for good, and returns the id to read it by.
	Share(ctx context.Context, drawing []byte) (id string, err error)
	// Shared returns a drawing by its id.
	Shared(ctx context.Context, id string) ([]byte, error)
	// Scene returns the drawing of a room and its version.
	Scene(ctx context.Context, room string) (drawing []byte, version string, err error)
	// SaveScene replaces the drawing of a room if it still has the version, or
	// if there is none and the version is empty. It returns the new version.
	SaveScene(ctx context.Context, room, version string, drawing []byte) (string, error)
	// SaveFile stores an image.
	SaveFile(ctx context.Context, f FileRef, data []byte) error
	// File returns an image.
	File(ctx context.Context, f FileRef) ([]byte, error)
}

// FileOwner says what an image belongs to.
type FileOwner string

// Owners of images. The values are part of the addresses the web app uses.
const (
	RoomFile  FileOwner = "rooms"
	ShareFile FileOwner = "shareLinks"
)

// FileRef names an image.
type FileRef struct {
	Owner   FileOwner
	OwnerID string // of the room or shared drawing
	ID      string
}

// Blobs is the outgoing port to where data is kept. Keys are made of letters,
// digits, "_" and "-", with "/" between parts.
type Blobs interface {
	// Get returns the data, or ErrNotFound.
	Get(ctx context.Context, key string) ([]byte, error)
	// Put stores the data, in place of what was there.
	Put(ctx context.Context, key string, data []byte) error
	// Update stores what change returns for the current data, which is nil when
	// there is none. Updates of the same key take turns.
	Update(ctx context.Context, key string, change func(old []byte) ([]byte, error)) error
}
