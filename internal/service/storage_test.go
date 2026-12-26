package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// fakeBlobs keeps data in memory.
type fakeBlobs map[string]string

func (f fakeBlobs) Get(_ context.Context, key string) ([]byte, error) {
	data, ok := f[key]
	if !ok {
		return nil, port.ErrNotFound
	}
	return []byte(data), nil
}

func (f fakeBlobs) Put(_ context.Context, key string, data []byte) error {
	f[key] = string(data)
	return nil
}

func (f fakeBlobs) Update(ctx context.Context, key string, change func([]byte) ([]byte, error)) error {
	old, _ := f.Get(ctx, key) // nil if there is none
	data, err := change(old)
	if err != nil {
		return err
	}
	return f.Put(ctx, key, data)
}

func TestShareIsFound(t *testing.T) {
	s := NewStorage(fakeBlobs{})
	a, errA := s.Share(t.Context(), []byte("a"))
	b, errB := s.Share(t.Context(), []byte("b"))
	if errA != nil || errB != nil || a == b {
		t.Fatalf("shared as %q, %v and %q, %v", a, errA, b, errB)
	}
	if got, err := s.Shared(t.Context(), a); err != nil || string(got) != "a" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestIDs(t *testing.T) {
	for _, c := range []struct {
		name, id string
		err      error
	}{
		{"letters, digits, _ and -", "aZ09_-", port.ErrNotFound},
		{"longest", strings.Repeat("a", maxIDLength), port.ErrNotFound},
		{"too long", strings.Repeat("a", maxIDLength+1), port.ErrInvalidID},
		{"empty", "", port.ErrInvalidID},
		{"other folder", "../a", port.ErrInvalidID},
		{"with a dot", "a.b", port.ErrInvalidID},
		{"not ASCII", "é", port.ErrInvalidID},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := NewStorage(fakeBlobs{})
			_, shared := s.Shared(t.Context(), c.id)
			_, _, scene := s.Scene(t.Context(), c.id)
			_, owner := s.File(t.Context(), port.FileRef{Owner: port.RoomFile, OwnerID: c.id, ID: "a"})
			_, file := s.File(t.Context(), port.FileRef{Owner: port.ShareFile, OwnerID: "a", ID: c.id})
			for what, err := range map[string]error{"share": shared, "scene": scene, "owner": owner, "file": file} {
				if !errors.Is(err, c.err) {
					t.Errorf("%s: error %v, want %v", what, err, c.err)
				}
			}
		})
	}
}

func TestSaveScene(t *testing.T) {
	const stored = "stored"
	for _, c := range []struct {
		name, room, version, drawing string
		ok                           bool
		err                          error // if it is a known one
	}{
		{name: "new", room: "new", drawing: "a", ok: true},
		{name: "new, but expected", room: "new", version: version([]byte("a")), drawing: "b", err: port.ErrConflict},
		{name: "same version", room: "old", version: version([]byte(stored)), drawing: "a", ok: true},
		{name: "other version", room: "old", version: version([]byte("a")), drawing: "b", err: port.ErrConflict},
		{name: "unexpected", room: "old", drawing: "a", err: port.ErrConflict},
		{name: "invalid room", room: "a/b", drawing: "a", err: port.ErrInvalidID},
		{name: "empty drawing", room: "new"},
	} {
		t.Run(c.name, func(t *testing.T) {
			blobs := fakeBlobs{"scenes/old": stored}
			s := NewStorage(blobs)
			saved, err := s.SaveScene(t.Context(), c.room, c.version, []byte(c.drawing))
			if (err == nil) != c.ok || c.err != nil && !errors.Is(err, c.err) {
				t.Fatalf("error %v, want %v", err, c.err)
			}
			if !c.ok {
				if len(blobs) != 1 || blobs["scenes/old"] != stored {
					t.Errorf("changed to %v", blobs)
				}
				return
			}
			got, v, err := s.Scene(t.Context(), c.room)
			if err != nil || string(got) != c.drawing || v != saved {
				t.Errorf("got %q, %q, %v, want version %q", got, v, err, saved)
			}
		})
	}
}

func TestFiles(t *testing.T) {
	for _, c := range []struct {
		name string
		ref  port.FileRef
		err  error
	}{
		{"of a room", port.FileRef{Owner: port.RoomFile, OwnerID: "a", ID: "b"}, nil},
		{"of a shared drawing", port.FileRef{Owner: port.ShareFile, OwnerID: "a", ID: "b"}, nil},
		{"of something else", port.FileRef{Owner: "others", OwnerID: "a", ID: "b"}, port.ErrInvalidID},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := NewStorage(fakeBlobs{})
			if err := s.SaveFile(t.Context(), c.ref, []byte("image")); !errors.Is(err, c.err) {
				t.Fatalf("error %v, want %v", err, c.err)
			}
			if c.err != nil {
				return
			}
			if got, err := s.File(t.Context(), c.ref); err != nil || string(got) != "image" {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
}

// TestReplaceFile has another image under the same id.
func TestReplaceFile(t *testing.T) {
	for _, c := range []struct {
		name, data, want string
		owner            port.FileOwner
		err              error
	}{
		{"of a room", "other", "other", port.RoomFile, nil},
		{"of a shared drawing", "other", "image", port.ShareFile, port.ErrStored},
		{"the same again", "image", "image", port.ShareFile, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, ref := NewStorage(fakeBlobs{}), port.FileRef{Owner: c.owner, OwnerID: "a", ID: "b"}
			if err := s.SaveFile(t.Context(), ref, []byte("image")); err != nil {
				t.Fatal(err)
			}
			if err := s.SaveFile(t.Context(), ref, []byte(c.data)); !errors.Is(err, c.err) {
				t.Errorf("error %v, want %v", err, c.err)
			}
			if got, err := s.File(t.Context(), ref); err != nil || string(got) != c.want {
				t.Errorf("got %q, %v; want %q", got, err, c.want)
			}
		})
	}
}
