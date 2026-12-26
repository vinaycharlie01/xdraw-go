package service

import (
	"context"
	"fmt"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	deskKey    = "drawing.xdraw"
	settingKey = "setting-" // and the name of the setting
)

// Desk implements port.Desk.
type Desk struct{ blobs port.Blobs }

var _ port.Desk = (*Desk)(nil)

// NewDesk returns a desk that keeps the drawing and the settings in blobs.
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

// Setting returns what was chosen last.
func (d *Desk) Setting(ctx context.Context, name string) (string, error) {
	value, err := d.blobs.Get(ctx, settingKey+name)
	if err != nil {
		return "", fmt.Errorf("setting %s: %w", name, err)
	}
	return string(value), nil
}

// SaveSetting keeps a choice.
func (d *Desk) SaveSetting(ctx context.Context, name, value string) error {
	if err := d.blobs.Put(ctx, settingKey+name, []byte(value)); err != nil {
		return fmt.Errorf("keep setting %s: %w", name, err)
	}
	return nil
}
