package service

import (
	"context"
	"fmt"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

const deskKey = "drawing.xdraw"

// Desk implements port.Desk.
type Desk struct{ blobs port.Blobs }

var _ port.Desk = (*Desk)(nil)

// NewDesk returns a desk that keeps the drawing in blobs.
func NewDesk(blobs port.Blobs) *Desk { return &Desk{blobs: blobs} }

// Drawing returns the last drawing.
func (d *Desk) Drawing(ctx context.Context) ([]byte, error) {
	data, err := d.blobs.Get(ctx, deskKey)
	if err != nil {
		return nil, fmt.Errorf("last drawing: %w", err)
	}
	return data, nil
}

// SaveDrawing replaces the last drawing.
func (d *Desk) SaveDrawing(ctx context.Context, data []byte) error {
	if err := d.blobs.Put(ctx, deskKey, data); err != nil {
		return fmt.Errorf("keep drawing: %w", err)
	}
	return nil
}
