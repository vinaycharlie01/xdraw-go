// Package disk keeps data in files.
package disk

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"hash/maphash"
	"io/fs"
	"os"
	"path"
	"sync"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

const (
	folderMode = 0o750
	fileMode   = 0o640
	// lockCount is how many keys can be updated at once.
	lockCount = 64
)

// Blobs implements port.Blobs with a file per key. Only one process may use a
// folder at a time.
type Blobs struct {
	root  *os.Root
	seed  maphash.Seed
	locks [lockCount]sync.Mutex
}

var _ port.Blobs = (*Blobs)(nil)

// Open uses a folder, which it makes if needed.
func Open(folder string) (*Blobs, error) {
	if err := os.MkdirAll(folder, folderMode); err != nil {
		return nil, fmt.Errorf("make data folder: %w", err)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open data folder: %w", err)
	}
	return &Blobs{root: root, seed: maphash.MakeSeed()}, nil
}

// Close stops using the folder.
func (b *Blobs) Close() error { return b.root.Close() }

// Get reads a file.
func (b *Blobs) Get(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := b.root.ReadFile(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, port.ErrNotFound
	}
	return data, err
}

// Put writes a file, so that readers see the old content or the new one but
// nothing in between, also after a crash.
func (b *Blobs) Put(ctx context.Context, key string, data []byte) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.root.MkdirAll(path.Dir(key), folderMode); err != nil {
		return err
	}
	temporary := key + "." + rand.Text() + ".tmp" // no key has a dot in it
	f, err := b.root.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = b.root.Remove(temporary)
		}
	}()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return b.root.Rename(temporary, key)
}

// Update changes a file.
func (b *Blobs) Update(ctx context.Context, key string, change func([]byte) ([]byte, error)) error {
	lock := &b.locks[maphash.String(b.seed, key)%lockCount]
	lock.Lock()
	defer lock.Unlock()
	old, err := b.Get(ctx, key)
	if err != nil && !errors.Is(err, port.ErrNotFound) {
		return err
	}
	data, err := change(old)
	if err != nil {
		return err
	}
	return b.Put(ctx, key, data)
}
