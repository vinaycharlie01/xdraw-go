package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// Storage implements port.Storage.
type Storage struct{ blobs port.Blobs }

var _ port.Storage = (*Storage)(nil)

// NewStorage returns a storage that keeps its data in blobs.
func NewStorage(blobs port.Blobs) *Storage { return &Storage{blobs: blobs} }

const maxIDLength = 128

// validID reports whether the web app would make or accept such an id. It also
// keeps ids from leaving their place in the storage.
func validID(id string) bool {
	if id == "" || len(id) > maxIDLength {
		return false
	}
	for _, c := range []byte(id) {
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_'
		if !ok {
			return false
		}
	}
	return true
}

func version(data []byte) string {
	if data == nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Share stores a drawing under a new id.
func (s *Storage) Share(ctx context.Context, drawing []byte) (string, error) {
	id := rand.Text()
	return id, s.blobs.Put(ctx, "shares/"+id, drawing)
}

// Shared returns a shared drawing.
func (s *Storage) Shared(ctx context.Context, id string) ([]byte, error) {
	if !validID(id) {
		return nil, port.ErrInvalidID
	}
	return s.blobs.Get(ctx, "shares/"+id)
}

// Scene returns the drawing of a room.
func (s *Storage) Scene(ctx context.Context, room string) ([]byte, string, error) {
	if !validID(room) {
		return nil, "", port.ErrInvalidID
	}
	data, err := s.blobs.Get(ctx, "scenes/"+room)
	if err != nil {
		return nil, "", err
	}
	return data, version(data), nil
}

// SaveScene replaces the drawing of a room.
func (s *Storage) SaveScene(ctx context.Context, room, old string, drawing []byte) (string, error) {
	switch {
	case !validID(room):
		return "", port.ErrInvalidID
	case len(drawing) == 0:
		return "", errors.New("empty drawing")
	}
	err := s.blobs.Update(ctx, "scenes/"+room, func(current []byte) ([]byte, error) {
		if version(current) != old {
			return nil, port.ErrConflict
		}
		return drawing, nil
	})
	if err != nil {
		return "", err
	}
	return version(drawing), nil
}

func fileKey(f port.FileRef) (string, error) {
	if f.Owner != port.RoomFile && f.Owner != port.ShareFile || !validID(f.OwnerID) || !validID(f.ID) {
		return "", port.ErrInvalidID
	}
	return "files/" + string(f.Owner) + "/" + f.OwnerID + "/" + f.ID, nil
}

// SaveFile stores an image. One of a shared drawing stays as it is: whoever has
// the link knows its id, and is only meant to look at it. A room is for all of
// its members to change.
func (s *Storage) SaveFile(ctx context.Context, f port.FileRef, data []byte) error {
	key, err := fileKey(f)
	if err != nil {
		return err
	}
	if f.Owner == port.RoomFile {
		return s.blobs.Put(ctx, key, data)
	}
	return s.blobs.Update(ctx, key, func(current []byte) ([]byte, error) {
		if current != nil && !bytes.Equal(current, data) {
			return nil, port.ErrStored
		}
		return data, nil
	})
}

// File returns an image.
func (s *Storage) File(ctx context.Context, f port.FileRef) ([]byte, error) {
	key, err := fileKey(f)
	if err != nil {
		return nil, err
	}
	return s.blobs.Get(ctx, key)
}
