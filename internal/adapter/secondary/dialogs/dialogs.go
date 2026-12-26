// Package dialogs lets the user choose files with the dialogs of the system.
package dialogs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	fileMode = 0o600
	// maxSize is how large a file may be.
	maxSize = 512 << 20
)

// filters are the files that are shown to choose from.
var filters = map[port.FileKind]mygo.FileFilter{
	port.DrawingFile: {Name: "Drawings", Extensions: []string{"xdraw", "excalidraw", "json", "png", "svg"}},
	port.ImageFile:   {Name: "Images", Extensions: []string{"png", "jpg", "jpeg", "gif"}},
}

// ErrTooLarge is the error for a file that nothing could show.
var ErrTooLarge = errors.New("the file is larger than 512 MB")

// Dialogs implements port.Chooser. ask and askSave show the dialogs, and
// return no path if the user closed them.
type Dialogs struct {
	ask     func(mygo.FileFilter) ([]string, error)
	askSave func(name string) (string, error)
}

var _ port.Chooser = (*Dialogs)(nil)

// New returns the dialogs of the system.
func New() *Dialogs {
	return &Dialogs{
		ask: func(filter mygo.FileFilter) ([]string, error) {
			return mygo.Dialog.Open(mygo.OpenDialogOptions{Filters: []mygo.FileFilter{filter}})
		},
		askSave: func(name string) (string, error) {
			return mygo.Dialog.Save(mygo.SaveDialogOptions{DefaultPath: name})
		},
	}
}

// Open reads the file the user chooses.
func (d *Dialogs) Open(_ context.Context, kind port.FileKind) (string, []byte, error) {
	paths, err := d.ask(filters[kind])
	if err != nil {
		return "", nil, fmt.Errorf("choose a file: %w", err)
	}
	if len(paths) == 0 {
		return "", nil, port.ErrCancelled
	}
	data, err := read(paths[0])
	if err != nil {
		return "", nil, err
	}
	return filepath.Base(paths[0]), data, nil
}

func read(path string) (data []byte, err error) {
	file, err := os.Open(path) //nolint:gosec // the user chose it
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	data, err = io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	if len(data) > maxSize {
		return nil, ErrTooLarge
	}
	return data, nil
}

// Save writes where the user chooses. The name gets its ending if they left
// it out.
func (d *Dialogs) Save(_ context.Context, name string, data []byte) error {
	path, err := d.askSave(name)
	if err != nil {
		return fmt.Errorf("choose a file: %w", err)
	}
	if path == "" {
		return port.ErrCancelled
	}
	if filepath.Ext(path) == "" && !strings.HasSuffix(path, ".") {
		path += filepath.Ext(name)
	}
	if err := os.WriteFile(path, data, fileMode); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	return nil
}
