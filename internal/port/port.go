// Package port holds the interfaces between the use cases and the outside.
package port

import (
	"context"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
)

// Exporter is the incoming port for turning drawings into images.
type Exporter interface {
	// SVG draws an .xdraw file. The image is usable even when err is an
	// *Incomplete.
	SVG(ctx context.Context, file []byte, r ExportRequest) (string, error)
	// PNG is SVG as pixels.
	PNG(ctx context.Context, file []byte, r ExportRequest) ([]byte, error)
}

// ExportRequest says how an image should look.
type ExportRequest struct {
	export.Options
	// NoFonts leaves the fonts out: the image is smaller, but looks right
	// only where they are installed.
	NoFonts bool
}

// Incomplete is the error for an image that some elements are missing from.
type Incomplete struct{ Err error }

func (e *Incomplete) Error() string { return "the image isn't complete: " + e.Err.Error() }

// Unwrap returns the reasons.
func (e *Incomplete) Unwrap() error { return e.Err }

// Rasterizer is the outgoing port for turning vectors into pixels.
type Rasterizer interface {
	// PNG draws an SVG that Exporter wrote. The image is usable even when err is
	// an *Incomplete.
	PNG(ctx context.Context, svg string) ([]byte, error)
}

// Fonts is the outgoing port to the fonts.
type Fonts interface {
	text.Measurer
	// Faces returns the @font-face rules for the text of the elements.
	Faces(elements []*element.Element) ([]string, error)
}
