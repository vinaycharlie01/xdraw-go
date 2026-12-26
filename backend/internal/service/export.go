// Package service holds the use cases.
package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/export"
	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

// Exporter implements port.Exporter.
type Exporter struct {
	fonts port.Fonts
	now   func() time.Time
}

var _ port.Exporter = (*Exporter)(nil)

// NewExporter returns an exporter that uses the fonts, and now for the date.
func NewExporter(fonts port.Fonts, now func() time.Time) *Exporter {
	return &Exporter{fonts: fonts, now: now}
}

// SVG draws an .xdraw file.
func (s *Exporter) SVG(ctx context.Context, file []byte, r port.ExportRequest) (string, error) {
	d, err := drawing.Read(file, rand.Text)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	o := r.Options
	if o.Now.IsZero() {
		o.Now = s.now()
	}
	if !r.NoFonts {
		if o.FontFaces, err = s.fonts.Faces(d.Elements); err != nil {
			return "", err
		}
	}
	svg, err := export.SVG(d, o, s.fonts)
	switch {
	case svg == "":
		return "", fmt.Errorf("export: %w", err)
	case err != nil:
		return svg, &port.Incomplete{Err: err}
	}
	return svg, nil
}
