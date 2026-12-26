package port

import (
	"context"
	"errors"
	"iter"
)

// Errors of the AI ports.
var (
	// ErrQuota is returned to a client that used up its requests of the day.
	ErrQuota = errors.New("no requests left today")
	// ErrBusy is returned when the model takes no more requests for now.
	ErrBusy = errors.New("the model is busy")
)

// Invalid is the error for input that is to be corrected. It says what is
// wrong, to the person who made it.
type Invalid string

func (e Invalid) Error() string { return string(e) }

// AI is the incoming port for the AI features of the web app.
type AI interface {
	// Diagram continues a conversation about a diagram with its Mermaid code.
	Diagram(ctx context.Context, client string, conversation []ChatMessage) (Answer, error)
	// Page turns the picture of a wireframe into an HTML page.
	Page(ctx context.Context, client string, w Wireframe) (Answer, error)
}

// Answer is what a client gets. The numbers are also set for ErrQuota.
type Answer struct {
	Limit, Remaining int // requests of the client a day
	Text             iter.Seq2[string, error]
}

// Wireframe is a drawing of a page.
type Wireframe struct {
	Texts string // what is written in it
	Image string // as a data URL
	Dark  bool
}

// ChatMessage is a part of a conversation with a model.
type ChatMessage struct {
	Assistant bool // written by the model
	Text      string
	Image     *Image
}

// Image is a picture for a model.
type Image struct {
	Type string // such as "image/png"
	Data string // in base64
}

// Prompt is what a model answers.
type Prompt struct {
	System   string
	Messages []ChatMessage
}

// Model is the outgoing port to a language model.
type Model interface {
	// Stream returns the answer piece by piece. It ends after an error.
	Stream(ctx context.Context, p Prompt) iter.Seq2[string, error]
}
