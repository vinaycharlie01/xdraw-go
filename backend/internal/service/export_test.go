package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/export"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

type fakeFonts struct {
	paritytest.Ruler
	err error
}

func (f fakeFonts) Faces([]*element.Element) ([]string, error) {
	return []string{"@font-face { fake }"}, f.err
}

const box = `{"type":"xdraw","elements":[{"id":"a","type":"rectangle","width":10,"height":10}]}`

func TestSVG(t *testing.T) {
	broken := errors.New("broken")
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for name, c := range map[string]struct {
		ctx     context.Context
		file    string
		request port.ExportRequest
		fonts   fakeFonts
		font    bool
		err     error
	}{
		"with fonts":    {file: box, font: true},
		"without fonts": {file: box, request: port.ExportRequest{NoFonts: true}, fonts: fakeFonts{err: broken}},
		"broken fonts":  {file: box, fonts: fakeFonts{err: broken}, err: broken},
		"not a drawing": {file: "x", err: drawing.ErrNotDrawing},
		"no such frame": {file: box, request: port.ExportRequest{Options: export.Options{Frame: "a"}}, err: export.ErrNoFrame},
		"user gave up":  {ctx: cancelled, file: box, err: context.Canceled},
	} {
		t.Run(name, func(t *testing.T) {
			if c.ctx == nil {
				c.ctx = t.Context()
			}
			svg, err := NewExporter(c.fonts, time.Now).SVG(c.ctx, []byte(c.file), c.request)
			if !errors.Is(err, c.err) {
				t.Fatalf("error %v, want %v", err, c.err)
			}
			if c.err != nil {
				return
			}
			if !strings.HasPrefix(svg, "<svg ") || strings.Contains(svg, "@font-face { fake }") != c.font {
				t.Errorf("image %s", svg)
			}
		})
	}
}
