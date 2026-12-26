// Package cli is the command line.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/drawing"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/export"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const usage = `Usage: xdraw export [flags] <file>

Turns a drawing into an SVG image, or a PNG if the file to write ends in .png.
Use - as the file to read standard input.

Flags:
`

// ErrUsage is returned for a command line that makes no sense, after saying
// what is wrong with it.
var ErrUsage = errors.New("wrong usage")

// CLI runs commands.
type CLI struct {
	Exporter       port.Exporter
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

// length is a flag for a size that is unset by default.
type length struct{ value **float64 }

func (l length) String() string { return "" }

func (l length) Set(s string) error {
	x, err := strconv.ParseFloat(s, 64)
	if err != nil || !(x >= 0) || x > 1e6 {
		return errors.New("expected a number from 0 to 1000000")
	}
	*l.value = &x
	return nil
}

// Run runs the command in args, without the name of the program.
func (c *CLI) Run(ctx context.Context, args []string) error {
	var r port.ExportRequest
	var side, maxSide, scale *float64
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	flags.SetOutput(c.Stderr)
	flags.Usage = func() {
		_, _ = io.WriteString(c.Stderr, usage)
		flags.PrintDefaults()
	}
	out := flags.String("o", "-", "`file` to write the image to; - for standard output")
	flags.BoolVar(&r.Dark, "dark", false, "use dark colors")
	flags.StringVar(&r.Background, "background", "", "`color` behind the drawing (default: the drawing's own)")
	flags.BoolVar(&r.NoBackground, "transparent", false, "leave the background out")
	flags.StringVar(&r.Frame, "frame", "", "show only the frame with this `id`")
	flags.BoolVar(&r.NoFonts, "no-fonts", false, "don't put the fonts into the image")
	flags.Var(length{&r.Padding}, "padding", "room around the drawing in `pixels` (default 10)")
	flags.Var(length{&scale}, "scale", "enlarge the image by this `factor`")
	flags.Var(length{&r.Width}, "width", "width of the image in `pixels`")
	flags.Var(length{&r.Height}, "height", "height of the image in `pixels`")
	flags.Var(length{&side}, "side", "length of the longer side in `pixels`")
	flags.Var(length{&maxSide}, "max-side", "shrink the image if its longer side is above this, in `pixels`")

	if len(args) == 0 || args[0] != "export" {
		flags.Usage()
		if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "-help" || args[0] == "--help") {
			return nil
		}
		return ErrUsage
	}
	switch err := flags.Parse(args[1:]); {
	case errors.Is(err, flag.ErrHelp):
		return nil
	case err != nil:
		return ErrUsage
	case flags.NArg() != 1:
		_, _ = fmt.Fprintf(c.Stderr, "expected one drawing after the flags, got %d\n", flags.NArg())
		return ErrUsage
	}
	r.Side, r.MaxSide, r.Scale = value(side), value(maxSide), value(scale)

	return c.export(ctx, flags.Arg(0), *out, r)
}

func value(x *float64) float64 {
	if x == nil {
		return 0
	}
	return *x
}

func (c *CLI) export(ctx context.Context, in, out string, r port.ExportRequest) error {
	file, err := c.read(in)
	if err != nil {
		return fmt.Errorf("read drawing: %w", err)
	}
	image, err := c.image(ctx, file, out, r)
	var incomplete *port.Incomplete
	switch {
	case errors.As(err, &incomplete):
		_, _ = fmt.Fprintln(c.Stderr, "warning:", err)
	case errors.Is(err, drawing.ErrNotDrawing):
		return fmt.Errorf("%s: %w", in, err)
	case errors.Is(err, export.ErrNoFrame):
		return fmt.Errorf("frame %q: %w", r.Frame, err)
	case err != nil:
		return err
	}
	if out == "-" {
		_, err = c.Stdout.Write(image)
	} else {
		err = os.WriteFile(out, image, 0o644) //nolint:gosec // an image people share
	}
	if err != nil {
		return fmt.Errorf("write image: %w", err)
	}
	return nil
}

func (c *CLI) image(ctx context.Context, file []byte, out string, r port.ExportRequest) ([]byte, error) {
	if strings.EqualFold(filepath.Ext(out), ".png") {
		return c.Exporter.PNG(ctx, file, r)
	}
	svg, err := c.Exporter.SVG(ctx, file, r)
	return []byte(svg), err
}

func (c *CLI) read(name string) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(c.Stdin)
	}
	return os.ReadFile(name) //nolint:gosec // the user names the file
}
