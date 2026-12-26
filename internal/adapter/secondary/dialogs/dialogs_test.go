package dialogs

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

var errDialog = errors.New("no dialogs here")

func TestOpen(t *testing.T) {
	there := filepath.Join(t.TempDir(), "a.xdraw")
	if err := os.WriteFile(there, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name  string
		paths []string
		fails error
		want  string
		err   error
	}{
		{name: "a file", paths: []string{there}, want: "{}"},
		{name: "closed", err: port.ErrCancelled},
		{name: "gone", paths: []string{there + "x"}, err: os.ErrNotExist},
		{name: "no dialog", fails: errDialog, err: errDialog},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := Dialogs{ask: func(mygo.FileFilter) ([]string, error) { return tt.paths, tt.fails }}
			name, data, err := d.Open(t.Context(), port.DrawingFile)
			if !errors.Is(err, tt.err) || string(data) != tt.want {
				t.Fatalf("%q, %v; want %q, %v", data, err, tt.want, tt.err)
			}
			if err == nil && name != "a.xdraw" {
				t.Errorf("name %q", name)
			}
		})
	}
}

func TestFilters(t *testing.T) {
	for _, tt := range []struct {
		name     string
		kind     port.FileKind
		shown    []string
		notShown string
	}{
		{"drawings", port.DrawingFile, []string{"xdraw", "excalidraw", "json", "png", "svg"}, "gif"},
		{"images", port.ImageFile, []string{"png", "jpg", "jpeg", "gif"}, "xdraw"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			d := Dialogs{ask: func(f mygo.FileFilter) ([]string, error) { got = f.Extensions; return nil, nil }}
			if _, _, err := d.Open(t.Context(), tt.kind); !errors.Is(err, port.ErrCancelled) {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.shown) || slices.Contains(got, tt.notShown) {
				t.Errorf("shows %v, want %v", got, tt.shown)
			}
		})
	}
}

func TestSave(t *testing.T) {
	for _, tt := range []struct {
		name, chosen, want string
		fails, err         error
	}{
		{name: "as named", chosen: "b.xdraw", want: "b.xdraw"},
		{name: "without an ending", chosen: "b", want: "b.xdraw"},
		{name: "another ending", chosen: "b.json", want: "b.json"},
		{name: "closed", err: port.ErrCancelled},
		{name: "no folder", chosen: "none/b.xdraw", err: os.ErrNotExist},
		{name: "no dialog", fails: errDialog, err: errDialog},
	} {
		t.Run(tt.name, func(t *testing.T) {
			folder := t.TempDir()
			d := Dialogs{askSave: func(name string) (string, error) {
				if name != "drawing.xdraw" {
					t.Errorf("suggests %q", name)
				}
				if tt.chosen == "" {
					return "", tt.fails
				}
				return filepath.Join(folder, tt.chosen), nil
			}}
			if err := d.Save(t.Context(), "drawing.xdraw", []byte("{}")); !errors.Is(err, tt.err) {
				t.Fatalf("error %v, want %v", err, tt.err)
			}
			if tt.err != nil {
				return
			}
			if data, err := os.ReadFile(filepath.Join(folder, tt.want)); err != nil || string(data) != "{}" {
				t.Errorf("%q, %v", data, err)
			}
		})
	}
}
