package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

type fakeExporter struct {
	file string
	got  port.ExportRequest
	err  error
}

func (f *fakeExporter) SVG(_ context.Context, file []byte, r port.ExportRequest) (string, error) {
	f.file, f.got = string(file), r
	return "<svg/>", f.err
}

func (f *fakeExporter) PNG(_ context.Context, file []byte, r port.ExportRequest) ([]byte, error) {
	f.file, f.got = string(file), r
	return []byte("pixels"), f.err
}

func TestRun(t *testing.T) {
	broken := errors.New("broken")
	for name, c := range map[string]struct {
		args        []string
		exportErr   error
		err         error
		out, stderr string
	}{
		"nothing":        {err: ErrUsage, stderr: "Usage:"},
		"help":           {args: []string{"help"}, stderr: "Usage:"},
		"help on flags":  {args: []string{"export", "-h"}, stderr: "Usage:"},
		"unknown":        {args: []string{"import"}, err: ErrUsage, stderr: "Usage:"},
		"no file":        {args: []string{"export"}, err: ErrUsage, stderr: "expected one drawing"},
		"negative width": {args: []string{"export", "-width", "-1", "-"}, err: ErrUsage, stderr: "expected a number"},
		"not a number":   {args: []string{"export", "-width", "NaN", "-"}, err: ErrUsage, stderr: "expected a number"},
		"missing file":   {args: []string{"export", "/no/such/file"}, err: os.ErrNotExist},
		"stdin":          {args: []string{"export", "-"}, out: "<svg/>"},
		"fails":          {args: []string{"export", "-"}, exportErr: broken, err: broken},
		"incomplete":     {args: []string{"export", "-"}, exportErr: &port.Incomplete{Err: broken}, out: "<svg/>", stderr: "warning:"},
	} {
		t.Run(name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			x := &fakeExporter{err: c.exportErr}
			err := (&CLI{x, strings.NewReader("drawing"), &out, &stderr}).Run(t.Context(), c.args)
			if !errors.Is(err, c.err) {
				t.Fatalf("error %v, want %v", err, c.err)
			}
			if out.String() != c.out || !strings.Contains(stderr.String(), c.stderr) {
				t.Errorf("printed %q and %q, want %q and %q", &out, &stderr, c.out, c.stderr)
			}
			if c.out != "" && x.file != "drawing" {
				t.Errorf("exported %q", x.file)
			}
		})
	}
}

func TestFlags(t *testing.T) {
	out := filepath.Join(t.TempDir(), "a.svg")
	x := &fakeExporter{}
	c := CLI{Exporter: x, Stdin: strings.NewReader(""), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
	err := c.Run(t.Context(), strings.Fields("export -o "+out+
		" -dark -transparent -background red -frame f -no-fonts -padding 0 -scale 2 -width 3 -max-side 4 -"))
	if err != nil {
		t.Fatal(err)
	}
	r := x.got
	if !r.Dark || !r.NoBackground || r.Background != "red" || r.Frame != "f" || !r.NoFonts ||
		r.Padding == nil || *r.Padding != 0 || r.Scale != 2 || r.Width == nil || *r.Width != 3 || r.Height != nil || r.MaxSide != 4 {
		t.Errorf("request %+v", r)
	}
	if svg, err := os.ReadFile(out); err != nil || string(svg) != "<svg/>" { //nolint:gosec // in the test's own folder
		t.Errorf("file %q, %v", svg, err)
	}
}

func TestRunPNG(t *testing.T) {
	out := filepath.Join(t.TempDir(), "a.PNG")
	c := CLI{Exporter: &fakeExporter{}, Stdin: strings.NewReader(""), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
	if err := c.Run(t.Context(), []string{"export", "-o", out, "-"}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(out); err != nil || string(data) != "pixels" {
		t.Errorf("wrote %q, %v", data, err)
	}
}
