package postgres

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/vinaycharlie01/xdraw/backend/internal/adapter/secondary/blobstest"
	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

// schema returns the address of a new, empty schema in the test database.
func schema(t *testing.T) string {
	t.Helper()
	address := os.Getenv("TEST_DATABASE_URL")
	if address == "" {
		t.Skip("set TEST_DATABASE_URL to test with a database")
	}
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a postgres:// address")
	}
	conn, err := pgx.Connect(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	name := "test_" + strings.ToLower(rand.Text())
	if _, err := conn.Exec(t.Context(), "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background() // that of the test has ended
		if _, err := conn.Exec(ctx, "DROP SCHEMA "+name+" CASCADE"); err != nil {
			t.Error(err)
		}
		_ = conn.Close(ctx)
	})
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	return u.String()
}

func open(t *testing.T, address string) *Blobs {
	t.Helper()
	b, err := Open(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	return b
}

func TestBlobs(t *testing.T) {
	blobstest.Run(t, func(t *testing.T) port.Blobs { return open(t, schema(t)) })
}

// TestServersAtOnce starts several servers on an empty database.
func TestServersAtOnce(t *testing.T) {
	address := schema(t)
	const servers = 4
	var wg sync.WaitGroup
	for range servers {
		wg.Go(func() {
			b, err := Open(t.Context(), address)
			if err != nil {
				t.Error(err)
				return
			}
			_ = b.Close()
		})
	}
	wg.Wait()
}

func TestOpenFails(t *testing.T) {
	for _, c := range []struct{ name, url string }{
		{"not an address", "postgres://%zz"},
		{"no server", "postgres://127.0.0.1:1/none?connect_timeout=1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if b, err := Open(t.Context(), c.url); err == nil {
				_ = b.Close()
				t.Error("opened")
			}
		})
	}
}
