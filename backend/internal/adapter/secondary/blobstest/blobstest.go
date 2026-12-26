// Package blobstest has the tests that every implementation of port.Blobs must
// pass.
package blobstest

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

// Run tests the implementation that open returns. Each call of open must
// return an empty one.
func Run(t *testing.T, open func(t *testing.T) port.Blobs) {
	t.Run("put", func(t *testing.T) { testPut(t, open(t)) })
	t.Run("update", func(t *testing.T) { testUpdate(t, open(t)) })
	t.Run("updates at once", func(t *testing.T) { testUpdatesAtOnce(t, open(t)) })
}

func testPut(t *testing.T, b port.Blobs) {
	for _, c := range []struct {
		name, key string
		puts      []string
		want      string
		err       error
	}{
		{name: "nothing", key: "put/a", err: port.ErrNotFound},
		{name: "once", key: "put/b", puts: []string{"first"}, want: "first"},
		{name: "replaced", key: "put/c", puts: []string{"first", "second"}, want: "second"},
		{name: "empty", key: "put/d", puts: []string{""}},
		{name: "not text", key: "put/e", puts: []string{"\x00\xff"}, want: "\x00\xff"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, data := range c.puts {
				if err := b.Put(t.Context(), c.key, []byte(data)); err != nil {
					t.Fatal(err)
				}
			}
			expect(t, b, c.key, c.want, c.err)
		})
	}
}

func testUpdate(t *testing.T, b port.Blobs) {
	refused := errors.New("refused")
	for _, c := range []struct {
		name, key string
		old       []byte // stored before, unless it is nil
		err       error  // that the change returns
		want      string
		wantErr   error // of reading it afterwards
	}{
		{name: "new", key: "update/a", want: "new"},
		{name: "existing", key: "update/b", old: []byte("old"), want: "new"},
		{name: "refused new", key: "update/c", err: refused, wantErr: port.ErrNotFound},
		{name: "refused existing", key: "update/d", old: []byte("old"), err: refused, want: "old"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.old != nil {
				if err := b.Put(t.Context(), c.key, c.old); err != nil {
					t.Fatal(err)
				}
			}
			err := b.Update(t.Context(), c.key, func(old []byte) ([]byte, error) {
				if string(old) != string(c.old) || (old == nil) != (c.old == nil) {
					t.Errorf("changing %q, want %q", old, c.old)
				}
				return []byte("new"), c.err
			})
			if !errors.Is(err, c.err) {
				t.Errorf("error %v, want %v", err, c.err)
			}
			expect(t, b, c.key, c.want, c.wantErr)
		})
	}
}

// testUpdatesAtOnce checks that no update is lost.
func testUpdatesAtOnce(t *testing.T, b port.Blobs) {
	const times = 50
	var wg sync.WaitGroup
	for range times {
		wg.Go(func() {
			err := b.Update(t.Context(), "count", func(old []byte) ([]byte, error) {
				n, _ := strconv.Atoi(string(old)) // nothing yet is 0
				return []byte(strconv.Itoa(n + 1)), nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	expect(t, b, "count", strconv.Itoa(times), nil)
}

func expect(t *testing.T, b port.Blobs, key, want string, wantErr error) {
	t.Helper()
	got, err := b.Get(t.Context(), key)
	if string(got) != want || !errors.Is(err, wantErr) {
		t.Errorf("%s is %q, %v, want %q, %v", key, got, err, want, wantErr)
	}
}
