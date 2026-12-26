package export

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

// config is what the original calls the options.
type config struct {
	Theme                 string
	CanvasBackgroundColor any
	Padding               *float64
	Scale                 float64
	MaxWidthOrHeight      float64
	WidthOrHeight         float64
	Width, Height, X, Y   *float64
	Origin, Fit, Position string
	ReuseImages           *bool
	Frame                 string
	Frames                *struct{ Name, Outline, Clip bool }
}

func (c config) options(now float64) Options {
	o := Options{
		Size: Size{
			Padding: c.Padding, Scale: c.Scale, Side: c.WidthOrHeight, MaxSide: c.MaxWidthOrHeight,
			Width: c.Width, Height: c.Height, X: c.X, Y: c.Y,
			FromContent: c.Origin == "content", TopLeft: c.Position == "topLeft",
			Fit: map[string]Fit{"none": FitNone, "contain": FitContain}[c.Fit],
		},
		Dark:       c.Theme == "dark",
		Frame:      c.Frame,
		CopyImages: c.ReuseImages != nil && !*c.ReuseImages,
		Now:        time.UnixMilli(int64(now)).UTC(),
	}
	o.Background, _ = c.CanvasBackgroundColor.(string)
	o.NoBackground = c.CanvasBackgroundColor == false
	if c.Frames != nil {
		o.NoFrameNames, o.NoFrameOutlines, o.NoFrameClip = !c.Frames.Name, !c.Frames.Outline, !c.Frames.Clip
	}
	return o
}

var pathData = regexp.MustCompile(` d="[^"]*"`)

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		d, err := drawing.Read(c.In[0], func() string { return "new" })
		if err != nil {
			t.Fatal(err)
		}
		svg, err := SVG(d, paritytest.Arg[config](t, c, 1).options(paritytest.Arg[float64](t, c, 2)), paritytest.Ruler{})
		if errors.Is(err, ErrNoFrame) {
			return err.Error()
		}
		return pathData.ReplaceAllStringFunc(svg, func(m string) string {
			return ` d="` + paritytest.Digest(m[4:len(m)-1]) + `"`
		})
	})
}
