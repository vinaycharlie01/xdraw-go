// Package port holds the interfaces between the use cases and the outside.
package port

import (
	"context"
	"fmt"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
)

// Exporter is the incoming port for turning drawings into images.
type Exporter interface {
	// SVG draws an .xdraw file. The image is usable even when err is an
	// *Incomplete.
	SVG(ctx context.Context, file []byte, r ExportRequest) (string, error)
	// PNG is SVG as pixels. It can also fail with a *TooLarge.
	PNG(ctx context.Context, file []byte, r ExportRequest) ([]byte, error)
}

// ExportRequest says how an image should look.
type ExportRequest struct {
	export.Options
	// NoFonts leaves the fonts out: the image is smaller, but looks right
	// only where they are installed.
	NoFonts bool
	// Embed keeps the drawing in a PNG, for Xdraw to open it again.
	Embed bool
	// Large allows a PNG of any size that is possible.
	Large bool
}

// TooLarge is the error for a PNG with more pixels than one would expect.
type TooLarge struct {
	Width, Height int
	Possible      bool // with ExportRequest.Large
}

func (e *TooLarge) Error() string {
	return fmt.Sprintf("an image of %d by %d pixels is too large; use a smaller scale", e.Width, e.Height)
}

// Incomplete is the error for an image that some elements are missing from.
type Incomplete struct{ Err error }

func (e *Incomplete) Error() string { return "the image isn't complete: " + e.Err.Error() }

// Unwrap returns the reasons.
func (e *Incomplete) Unwrap() error { return e.Err }

// Rasterizer is the outgoing port for turning vectors into pixels.
type Rasterizer interface {
	// PNG draws an SVG that Exporter wrote. The image is usable even when err is
	// an *Incomplete. A very large one is a *TooLarge, unless large is set.
	PNG(ctx context.Context, svg string, large bool) ([]byte, error)
}

// Fonts is the outgoing port to the fonts.
type Fonts interface {
	text.Measurer
	// Faces returns the @font-face rules for the text of the elements.
	Faces(elements []*element.Element) ([]string, error)
}
