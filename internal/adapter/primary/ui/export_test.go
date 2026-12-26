package ui

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// done waits for a PNG that is being made.
func (w *window) done(t *testing.T) {
	t.Helper()
	for end := time.Now().Add(time.Minute); w.app.image.busy.Peek(); {
		if time.Now().After(end) {
			t.Fatal("the PNG is never done")
		}
		time.Sleep(time.Millisecond)
		w.Frame()
	}
	w.Frame()
}

func (w *window) clicks(t *testing.T, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if err := w.Click(label); err != nil {
			t.Fatal(err)
		}
		w.Frame()
	}
}

// TestExportPNG saves a rectangle of 100 by 80 with room of 10 around it.
func TestExportPNG(t *testing.T) {
	f := typesetter(t)
	for _, tt := range []struct {
		name          string
		steps, clicks []string
		file          string
		width, height int
		embedded      bool
	}{
		{"plain", nil, []string{"Export to PNG"}, "drawing.png", 120, 100, false},
		{"twice as large", nil, []string{"2×", "Export to PNG"}, "drawing.png", 240, 200, false},
		{"three times", nil, []string{"3×", "Export to PNG"}, "drawing.png", 360, 300, false},
		{"back to one", nil, []string{"3×", "1×", "Export to PNG"}, "drawing.png", 120, 100, false},
		{"with the drawing", nil, []string{"Include drawing data", "Export to PNG"}, "drawing.xdraw.png", 120, 100, true},
		{"without it again", nil, []string{"Include drawing data", "Include drawing data", "Export to PNG"}, "drawing.png", 120, 100, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			for _, step := range []string{"key r", "drag 300,300 350,350 400,380", "ctrl+shift e"} {
				w.play(t, step)
			}
			w.clicks(t, tt.clicks...)
			w.done(t)
			if message := w.app.message.Peek(); message != "" {
				t.Errorf("it says %q", message)
			}
			if names := slices.Collect(maps.Keys(w.chooser.saved)); len(names) != 1 || names[0] != tt.file {
				t.Fatalf("saved %v, want %s", names, tt.file)
			}
			data := w.chooser.saved[tt.file]
			size, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil || size.Width != tt.width || size.Height != tt.height {
				t.Errorf("the picture has %d by %d pixels (%v), want %d by %d", size.Width, size.Height, err, tt.width, tt.height)
			}
			if got := bytes.Contains(data, []byte("tEXtapplication/vnd.xdraw+json")); got != tt.embedded {
				t.Errorf("the drawing is in it: %t, want %t", got, tt.embedded)
			}
			w.app.Keep()
			next := open(t, f, w.desk).app.image
			if next.scale.Peek() != w.app.image.scale.Peek() || next.embed.Peek() != tt.embedded {
				t.Errorf("the next start has scale %d and the drawing %t", next.scale.Peek(), next.embed.Peek())
			}
		})
	}
}

// slow is an exporter of which PNGs are large, or never done.
type slow struct {
	port.Exporter
	possible bool
	endless  bool
	asked    []port.ExportRequest
}

func (e *slow) PNG(ctx context.Context, _ []byte, r port.ExportRequest) ([]byte, error) {
	e.asked = append(e.asked, r)
	switch {
	case e.endless:
		<-ctx.Done()
		return nil, ctx.Err()
	case !r.Large:
		return nil, &port.TooLarge{Width: 60000, Height: 30000, Possible: e.possible}
	}
	return []byte("PNG"), &port.Incomplete{Err: errors.New("it lacks emojis")}
}

func TestExportLarge(t *testing.T) {
	f := typesetter(t)
	const anyway, atOne = "Export anyway", "Export at 1× (20000 × 10000)"
	for _, tt := range []struct {
		name     string
		possible bool
		scale    string
		shows    []string
		answer   string
		want     float64 // the scale it is made with; 0 for none
	}{
		{"anyway", true, "3×", []string{"Export a very large PNG?", "60000 × 30000 px", anyway, atOne}, anyway, 3},
		{"smaller", true, "3×", nil, atOne, 1},
		{"not at all", true, "3×", nil, "Cancel", 0},
		{"impossible", false, "3×", []string{"This PNG exceeds the size limit", atOne}, atOne, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := open(t, f, &desk{})
			e := &slow{possible: tt.possible}
			w.app.Exporter = e
			w.clicks(t, "Menu", "Export image...", tt.scale, "Export to PNG")
			w.done(t)
			for _, text := range tt.shows {
				if !w.HasText(text) {
					t.Errorf("it doesn't show %q", text)
				}
			}
			if w.HasText(anyway) != tt.possible {
				t.Errorf("it offers to go on: %t", !tt.possible)
			}
			w.shoot(t, "go-large-"+tt.name)
			w.clicks(t, tt.answer)
			w.done(t)
			if tt.want == 0 {
				if len(e.asked) != 1 || len(w.chooser.saved) != 0 {
					t.Error("it went on")
				}
				return
			}
			if last := e.asked[len(e.asked)-1]; len(e.asked) != 2 || last.Scale != tt.want || !last.Large {
				t.Errorf("it was made with %+v", last)
			}
			if string(w.chooser.saved["drawing.png"]) != "PNG" || !strings.Contains(w.app.message.Peek(), "emojis") {
				t.Errorf("saved %v and said %q", w.chooser.saved, w.app.message.Peek())
			}
		})
	}
}

func TestExportStops(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	w.app.Exporter = &slow{endless: true}
	w.clicks(t, "Menu", "Export image...", "Export to PNG")
	w.shoot(t, "go-exporting")
	w.clicks(t, "Cancel PNG export")
	w.done(t)
	if len(w.chooser.saved) != 0 || w.app.message.Peek() != "" || w.HasText("Cancel PNG export") {
		t.Errorf("saved %v and said %q", w.chooser.saved, w.app.message.Peek())
	}
}

func TestExportMenu(t *testing.T) {
	w := open(t, typesetter(t), &desk{})
	w.clicks(t, "Menu", "Export image...", "2×", "Include drawing data")
	w.shoot(t, "go-export")
	if u := w.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
