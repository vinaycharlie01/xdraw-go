package port

import (
	"context"
	"time"
)

// Library is a published collection of shapes.
type Library struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	GitHub      string    `json:"github,omitempty"`
	Twitter     string    `json:"twitter,omitempty"`
	Website     string    `json:"website,omitempty"`
	Items       int       `json:"items"`
	Submitted   time.Time `json:"submitted"`
	Approved    bool      `json:"approved"`
}

// Submission is a library that someone wants to publish. The server sets what
// isn't about its content.
type Submission struct {
	Library
	File    []byte // .xdrawlib
	Preview []byte // JPEG or PNG
}

// Libraries is the incoming port for the libraries of shapes. Everyone sees
// the approved ones; the others are only found by their id.
type Libraries interface {
	Submit(ctx context.Context, s Submission) (Library, error)
	// Approved returns the approved libraries, the newest first.
	Approved(ctx context.Context) ([]Library, error)
	Library(ctx context.Context, id string) (Library, error)
	File(ctx context.Context, id string) ([]byte, error)
	Preview(ctx context.Context, id string) ([]byte, error)
	Approve(ctx context.Context, id string) error
	Remove(ctx context.Context, id string) error
}
