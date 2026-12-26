package disk

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/adapter/secondary/blobstest"
	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

func open(t *testing.T, folder string) *Blobs {
	t.Helper()
	b, err := Open(folder)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	return b
}

func TestBlobs(t *testing.T) {
	blobstest.Run(t, func(t *testing.T) port.Blobs { return open(t, t.TempDir()) })
}

func TestReopen(t *testing.T) {
	folder := t.TempDir()
	if err := open(t, folder).Put(t.Context(), "a/b", []byte("kept")); err != nil {
		t.Fatal(err)
	}
	if got, err := open(t, folder).Get(t.Context(), "a/b"); err != nil || string(got) != "kept" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestOutsideOfFolder(t *testing.T) {
	b := open(t, t.TempDir())
	for _, key := range []string{"../out", "a/../../out", "/out"} {
		t.Run(key, func(t *testing.T) {
			if err := b.Put(t.Context(), key, nil); err == nil {
				t.Error("written")
			}
		})
	}
}
