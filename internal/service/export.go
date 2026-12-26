// Package service holds the use cases.
package service

import (
	"cmp"
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// Exporter implements port.Exporter.
type Exporter struct {
	fonts  port.Fonts
	pixels port.Rasterizer
	now    func() time.Time
}

var _ port.Exporter = (*Exporter)(nil)

// NewExporter returns an exporter that uses the fonts, pixels for PNG images,
// and now for the date.
func NewExporter(fonts port.Fonts, pixels port.Rasterizer, now func() time.Time) *Exporter {
	return &Exporter{fonts: fonts, pixels: pixels, now: now}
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

// PNG draws an .xdraw file as pixels.
func (s *Exporter) PNG(ctx context.Context, file []byte, r port.ExportRequest) ([]byte, error) {
	r.NoFonts = true // the letters are drawn
	svg, err := s.SVG(ctx, file, r)
	if svg == "" {
		return nil, err
	}
	data, missing := s.pixels.PNG(ctx, svg, r.Large)
	if data == nil {
		return nil, fmt.Errorf("export: %w", missing)
	}
	if r.Embed {
		var failed error
		if data, failed = drawing.Embed(data, file); failed != nil {
			return nil, fmt.Errorf("export: %w", failed)
		}
	}
	return data, cmp.Or(err, missing)
}
