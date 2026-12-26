package service

import (
	"errors"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

func TestSaveDocument(t *testing.T) {
	const old = `{"a":1}`
	var invalid port.Invalid
	for _, c := range []struct {
		name, document, version, data string
		err                           error
	}{
		{"same version", "drawing", version([]byte(old)), `[]`, nil},
		{"any version", "drawing", port.AnyVersion, `[]`, nil},
		{"other version", "drawing", version([]byte("x")), `[]`, port.ErrConflict},
		{"expected none", "drawing", "", `[]`, port.ErrConflict},
		{"first", "library", "", `[]`, nil},
		{"unknown document", "other", "", `[]`, port.ErrInvalidID},
		{"settings as a whole", "settings", "", `{}`, port.ErrInvalidID},
		{"not JSON", "drawing", port.AnyVersion, `<`, notJSON},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := NewWorkspaces(fakeBlobs{})
			id := w.Create()
			if _, err := w.Save(t.Context(), id, "drawing", "", []byte(old)); err != nil {
				t.Fatal(err)
			}
			saved, err := w.Save(t.Context(), id, c.document, c.version, []byte(c.data))
			if !errors.Is(err, c.err) && !errors.As(err, &invalid) {
				t.Fatalf("error %v, want %v", err, c.err)
			}
			if c.err != nil {
				return
			}
			data, current, err := w.Document(t.Context(), id, c.document)
			if string(data) != c.data || current != saved || err != nil {
				t.Errorf("stored %q as %q, want %q; error %v", data, current, saved, err)
			}
		})
	}
}

func TestSet(t *testing.T) {
	for _, c := range []struct{ name, changes, want string }{
		{"add", `{"b":2}`, `{"a":1,"b":2}`},
		{"replace", `{"a":[2]}`, `{"a":[2]}`},
		{"not an object", `[]`, `{"a":1}`},
		{"null", `null`, `{"a":1}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := NewWorkspaces(fakeBlobs{})
			id := w.Create()
			if err := w.Set(t.Context(), id, []byte(`{"a":1}`)); err != nil {
				t.Fatal(err)
			}
			err := w.Set(t.Context(), id, []byte(c.changes))
			if refused := c.want == `{"a":1}`; (err != nil) != refused {
				t.Errorf("error %v", err)
			}
			if got, _, err := w.Document(t.Context(), id, "settings"); string(got) != c.want || err != nil {
				t.Errorf("settings %s, want %s; error %v", got, c.want, err)
			}
		})
	}
}

func TestWorkspacesAreApart(t *testing.T) {
	w := NewWorkspaces(fakeBlobs{})
	mine, other := w.Create(), w.Create()
	if err := w.SaveImage(t.Context(), mine, "f", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, workspace, image string
		err                    error
	}{
		{"mine", mine, "f", nil},
		{"of another workspace", other, "f", port.ErrNotFound},
		{"by a path", other, "../../" + mine + "/files/f", port.ErrInvalidID},
		{"short id", "x", "f", port.ErrInvalidID},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := w.Image(t.Context(), c.workspace, c.image); !errors.Is(err, c.err) {
				t.Errorf("error %v, want %v", err, c.err)
			}
		})
	}
}
