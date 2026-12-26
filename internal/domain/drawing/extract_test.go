package drawing

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func picture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "pictures", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestExtract reads pictures that the old app and Excalidraw exported. Those
// of Excalidraw are the ones that the old app was tested with.
func TestExtract(t *testing.T) {
	for _, tt := range []struct{ file, text string }{
		{"xdraw.png", `ä 漢 😀 "q"`},
		{"xdraw.svg", `ä 漢 😀 "q"`},
		{"smiley_embedded_v2.png", "😀"},
		{"smiley_embedded_v2.svg", "😀"},
		{"test_embedded_v1.png", "test"},
		{"test_embedded_v1.svg", "test"},
	} {
		t.Run(tt.file, func(t *testing.T) {
			whole := picture(t, tt.file)
			file, err := Extract(whole)
			if err != nil {
				t.Fatal(err)
			}
			d, err := Read(file, func() string { return "new" })
			if err != nil {
				t.Fatal(err)
			}
			if len(d.Elements) != 1 || d.Elements[0].Text != tt.text {
				t.Errorf("read %+v, want the text %q", d.Elements, tt.text)
			}
			cut := len(whole) / 2
			if end := bytes.Index(whole, []byte("payload-end")); end > 0 {
				cut = end // an SVG has the drawing before the picture
			}
			if _, err := Extract(whole[:cut]); !errors.Is(err, ErrNoDrawing) {
				t.Errorf("without the end: %v", err)
			}
		})
	}
}

func TestExtractOthers(t *testing.T) {
	const drawn = `{"type":"xdraw","elements":[]}`
	svg := func(version, payload string) []byte {
		return []byte(`<svg><!-- payload-type:application/vnd.xdraw+json -->` + version + `<!-- payload-start -->` + payload + `<!-- payload-end --></svg>`)
	}
	var plain bytes.Buffer
	if err := png.Encode(&plain, image.NewGray(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	embedded, err := Embed(plain.Bytes(), []byte(drawn))
	if err != nil {
		t.Fatal(err)
	}
	// another program put its name before the drawing
	named := embedded
	at := bytes.Index(named, []byte("IDAT")) - 4
	named = bytes.Join([][]byte{named[:at], []byte("\x00\x00\x00\x03tEXta\x00b\x00\x00\x00\x00"), named[at:]}, nil)
	damaged := bytes.Clone(embedded)
	damaged[bytes.Index(damaged, []byte(`"encoded"`))+15] ^= 1
	const v2 = "<!-- payload-version:2 -->"
	for _, tt := range []struct {
		name string
		data []byte
		want string // nothing if there is no drawing in it
	}{
		{"a drawing itself", []byte(drawn), drawn},
		{"something else", []byte("hello"), "hello"},
		{"nothing", nil, ""},
		{"what Embed wrote", embedded, drawn},
		{"a text before it", named, drawn},
		{"not compressed", svg(v2, "eyJlbmNvZGluZyI6ImJzdHJpbmciLCJlbmNvZGVkIjoie30ifQ=="), "{}"},
		{"spaces and no padding", svg(v2, " \n eyJlbmNvZGluZyI6ImJzdHJp\r\n bmciLCJlbmNvZGVkIjoie30ifQ \t"), "{}"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Extract(tt.data)
			if err != nil || string(got) != tt.want {
				t.Errorf("%q, %v; want %q", got, err, tt.want)
			}
		})
	}
	for _, tt := range []struct {
		name string
		data []byte
	}{
		{"a plain PNG", plain.Bytes()},
		{"a PNG of the old app's tests", picture(t, "smiley.png")},
		{"a plain SVG", picture(t, "plain.svg")},
		{"only the start of a PNG", []byte(pngStart)},
		{"a chunk that is longer than the file", []byte(pngStart + "\xff\xff\xff\xfftEXt1234567890")},
		{"a damaged PNG", damaged},
		{"an SVG with nothing in it", svg(v2, " ")},
		{"an SVG with something else in it", svg(v2, "!!!!")},
		{"an SVG with other JSON", svg(v2, "e30=")},
		{"an SVG without an end", []byte(`<svg><!-- payload-type:application/vnd.xdraw+json --><!-- payload-start -->e30=`)},
		{"an unknown encoding", svg(v2, "eyJlbmNvZGluZyI6IngiLCJlbmNvZGVkIjoie30ifQ==")},
		{"not packed after all", svg(v2, "eyJlbmNvZGluZyI6ImJzdHJpbmciLCJjb21wcmVzc2VkIjp0cnVlLCJlbmNvZGVkIjoie30ifQ==")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Extract(tt.data); !errors.Is(err, ErrNoDrawing) {
				t.Errorf("%q, %v; want no drawing", got, err)
			}
		})
	}
}

// TestExtractLimit unpacks no more than it should.
func TestExtractLimit(t *testing.T) {
	var plain bytes.Buffer
	if err := png.Encode(&plain, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	const size = 100_000
	bomb, err := Embed(plain.Bytes(), []byte(strings.Repeat(" ", size)))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := extract(bomb, size); err != nil || len(got) != size {
		t.Errorf("%d bytes, %v; want %d", len(got), err, size)
	}
	if _, err := extract(bomb, size-1); !errors.Is(err, ErrNoDrawing) {
		t.Errorf("one byte too many: %v", err)
	}
}

func FuzzExtract(f *testing.F) {
	for _, name := range []string{"xdraw.png", "test_embedded_v1.svg"} {
		data, err := os.ReadFile(filepath.Join("testdata", "pictures", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Fuzz(func(_ *testing.T, data []byte) { _, _ = extract(data, 1<<20) }) // it must not crash
}
