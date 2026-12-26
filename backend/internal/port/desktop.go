package port

import (
	"context"
	"errors"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/text"
)

// ErrCancelled is returned when the user closed a dialog without an answer.
var ErrCancelled = errors.New("cancelled")

// Typesetter draws text with the fonts Xdraw comes with.
type Typesetter interface {
	text.Measurer
	// Draw draws a line that starts at 0, 0, which is on its baseline.
	Draw(line string, f font.Font, pen text.Pen)
	// TrueType returns the files of a font.
	TrueType(family font.Family) ([][]byte, error)
}

// Desk keeps the drawing that is on the canvas from one start to the next.
type Desk interface {
	// Drawing returns the last drawing, or ErrNotFound.
	Drawing(ctx context.Context) ([]byte, error)
	SaveDrawing(ctx context.Context, data []byte) error
}

// Chooser lets the user choose files. It returns ErrCancelled if they don't.
type Chooser interface {
	// Open returns the content of a drawing or image.
	Open(ctx context.Context) (name string, data []byte, err error)
	// Save asks where to, and suggests a name.
	Save(ctx context.Context, name string, data []byte) error
}
