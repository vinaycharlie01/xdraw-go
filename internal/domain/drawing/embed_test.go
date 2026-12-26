package drawing

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"strings"
	"testing"
)

// TestEmbed reads the drawing as decodePngMetadata of the old app does.
func TestEmbed(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewGray(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]string{
		"small": `{"type":"xdraw"}`, "empty": "", "letters": `{"text":"ä \"漢字\" 😀 \\ \u0000"}`,
		"long": strings.Repeat(`{"id":"a1","x":0.123},`, 5000),
	} {
		t.Run(name, func(t *testing.T) {
			out, err := Embed(picture.Bytes(), []byte(file))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := png.Decode(bytes.NewReader(out)); err != nil {
				t.Fatalf("it is no PNG any more: %v", err)
			}
			var kinds []string
			var content string
			for at := 8; at < len(out); {
				size := int(binary.BigEndian.Uint32(out[at:]))
				body := out[at+4 : at+8+size]
				if sum := binary.BigEndian.Uint32(out[at+8+size:]); sum != crc32.ChecksumIEEE(body) {
					t.Errorf("the checksum of %s is %x", body[:4], sum)
				}
				kinds = append(kinds, string(body[:4]))
				if string(body[:4]) == "tEXt" {
					content = string(body[4:])
				}
				at += 12 + size
			}
			if got := strings.Join(kinds, " "); got != "IHDR IDAT tEXt IEND" {
				t.Errorf("the chunks are %s", got)
			}
			keyword, value, _ := strings.Cut(content, "\x00")
			if keyword != "application/vnd.xdraw+json" || strings.Contains(value, "\x00") {
				t.Fatalf("the text is %q", content)
			}
			var latin []rune
			for _, b := range []byte(value) {
				latin = append(latin, rune(b))
			}
			var in struct {
				Version, Encoding, Encoded string
				Compressed                 bool
			}
			if err := json.Unmarshal([]byte(string(latin)), &in); err != nil {
				t.Fatal(err)
			}
			if in.Version != "1" || in.Encoding != "bstring" || !in.Compressed {
				t.Errorf("it says %q, %q, %t", in.Version, in.Encoding, in.Compressed)
			}
			var packed []byte
			for _, r := range in.Encoded {
				packed = append(packed, byte(r))
			}
			z, err := zlib.NewReader(bytes.NewReader(packed))
			if err != nil {
				t.Fatal(err)
			}
			if back, err := io.ReadAll(z); err != nil || string(back) != file {
				t.Errorf("read %.80q (%v), want %.80q", back, err, file)
			}
		})
	}
	if _, err := Embed(picture.Bytes()[:picture.Len()-1], nil); err == nil {
		t.Error("it put a drawing into a PNG that ends early")
	}
}
