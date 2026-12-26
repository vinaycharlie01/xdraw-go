package service

import (
	"context"
	"errors"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/adapter/secondary/disk"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

func TestDesk(t *testing.T) {
	stopped, stop := context.WithCancel(t.Context())
	stop()
	for _, tt := range []struct {
		name  string
		saved []string
		ctx   context.Context //nolint:containedctx // what the case is about
		want  string
		err   error
	}{
		{"nothing yet", nil, t.Context(), "", port.ErrNotFound},
		{"the last drawing", []string{"a", "b"}, t.Context(), "b", nil},
		{"stopped", []string{"a"}, stopped, "", context.Canceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			blobs, err := disk.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := blobs.Close(); err != nil {
					t.Error(err)
				}
			})
			d := NewDesk(blobs)
			for _, data := range tt.saved {
				if err := d.SaveDrawing(t.Context(), []byte(data)); err != nil {
					t.Fatal(err)
				}
			}
			if got, err := d.Drawing(tt.ctx); string(got) != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("%q, %v; want %q, %v", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestDeskSettings(t *testing.T) {
	stopped, stop := context.WithCancel(t.Context())
	stop()
	blobs, err := disk.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := blobs.Close(); err != nil {
			t.Error(err)
		}
	})
	d := NewDesk(blobs)
	for _, kept := range [][2]string{{"theme", "dark"}, {"theme", "system"}, {"language", "de"}} {
		if err := d.SaveSetting(t.Context(), kept[0], kept[1]); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name string
		ctx  context.Context //nolint:containedctx // what the case is about
		want string
		err  error
	}{
		{"theme", t.Context(), "system", nil},
		{"language", t.Context(), "de", nil},
		{"size", t.Context(), "", port.ErrNotFound},
		{"theme", stopped, "", context.Canceled},
	} {
		if got, err := d.Setting(tt.ctx, tt.name); got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("%s: %q, %v; want %q, %v", tt.name, got, err, tt.want, tt.err)
		}
	}
	if err := d.SaveSetting(stopped, "theme", "light"); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped: %v", err)
	}
	if _, err := d.Drawing(t.Context()); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("a setting became the drawing: %v", err)
	}
}
