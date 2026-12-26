package service

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/rough"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// TestWorkOfAll draws shapes that are fine alone.
func TestWorkOfAll(t *testing.T) {
	var all []string
	for i := range 50 {
		all = append(all, fmt.Sprintf(`{"id":"e%d","type":"rectangle","width":500,"height":500,"strokeWidth":1,"backgroundColor":"#ff0000","fillStyle":"hachure"}`, i))
	}
	file := []byte(`{"type":"xdraw","elements":[` + strings.Join(all, ",") + `]}`)
	for _, tt := range []struct {
		name string
		work int
		much bool
	}{{"no limit together", 0, false}, {"enough", 1_000_000, false}, {"too little", 10_000, true}} {
		t.Run(tt.name, func(t *testing.T) {
			x := NewExporter(nil, nil, time.Now)
			svg, err := x.SVG(t.Context(), file, port.ExportRequest{Options: export.Options{Work: tt.work}, NoFonts: true})
			if errors.Is(err, rough.ErrTooMuch) != tt.much || !tt.much && strings.Count(svg, "<g") < len(all) {
				t.Errorf("%d bytes, %v", len(svg), err)
			}
		})
	}
}
