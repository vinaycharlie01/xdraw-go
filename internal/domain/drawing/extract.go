package drawing

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
)

// This ports decodePngMetadata of image.ts and decodeSvgBase64Payload of
// encode.ts: the drawing that an exported picture holds.

// ErrNoDrawing is returned for a picture without a drawing in it, or with one
// that is damaged.
var ErrNoDrawing = errors.New("the picture holds no drawing")

// legacyMimeType is the name of a drawing in the pictures of Excalidraw.
const legacyMimeType = "application/vnd.excalidraw+json"

const pngStart = "\x89PNG\r\n\x1a\n"

// maxUnpacked is how large a drawing may get. A small file can unpack to far
// more than there is memory for.
const maxUnpacked = 512 << 20

// Extract returns the file of the drawing that a PNG or an SVG holds. What is
// no picture is returned as it is.
func Extract(data []byte) ([]byte, error) { return extract(data, maxUnpacked) }

func extract(data []byte, limit int64) ([]byte, error) {
	switch {
	case bytes.HasPrefix(data, []byte(pngStart)):
		text, err := pngText(data)
		if err != nil {
			return nil, err
		}
		return decode(utf8Of(text), limit)
	case isSVG(data):
		text, err := svgText(data)
		if err != nil {
			return nil, err
		}
		return decode(text, limit)
	}
	return data, nil
}

// isSVG reports whether it is markup. No drawing starts like that.
func isSVG(data []byte) bool {
	data = bytes.TrimPrefix(data, []byte("\ufeff"))
	return bytes.HasPrefix(bytes.TrimSpace(data), []byte("<"))
}

// pngText returns the text that a PNG has under the name of a drawing.
func pngText(png []byte) ([]byte, error) {
	const around = 12 // the length, kind and checksum of a chunk
	for rest := png[len(pngStart):]; len(rest) >= around; {
		size := int64(binary.BigEndian.Uint32(rest))
		if size > int64(len(rest)-around) {
			break
		}
		chunk, sum := rest[4:8+size], rest[8+size:]
		rest = sum[4:]
		text, found := bytes.CutPrefix(chunk, []byte("tEXt"))
		if !found {
			continue
		}
		name, value, _ := bytes.Cut(text, []byte{0})
		if string(name) != mimeType && string(name) != legacyMimeType {
			continue // other programs leave texts as well
		}
		if binary.BigEndian.Uint32(sum) != crc32.ChecksumIEEE(chunk) {
			return nil, fmt.Errorf("%w: its checksum is wrong", ErrNoDrawing)
		}
		return value, nil
	}
	return nil, ErrNoDrawing
}

// svgText returns the text between the marks for a drawing in an SVG.
func svgText(svg []byte) ([]byte, error) {
	if !bytes.Contains(svg, []byte("payload-type:"+mimeType)) && !bytes.Contains(svg, []byte("payload-type:"+legacyMimeType)) {
		return nil, ErrNoDrawing
	}
	_, after, _ := bytes.Cut(svg, []byte("<!-- payload-start -->"))
	payload, _, whole := bytes.Cut(after, []byte("<!-- payload-end -->"))
	if !whole {
		return nil, ErrNoDrawing
	}
	// like atob, which cares neither for spaces nor for the padding
	plain := strings.TrimRight(strings.Join(strings.Fields(string(payload)), ""), "=")
	text, err := base64.RawStdEncoding.DecodeString(plain)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoDrawing, err)
	}
	// the first version has UTF-8 in it, the later ones a byte per character
	_, version, found := bytes.Cut(svg, []byte("<!-- payload-version:"))
	if !found || bytes.HasPrefix(version, []byte("1 ")) {
		return text, nil
	}
	return utf8Of(text), nil
}

// utf8Of converts Latin-1, where each byte is a character.
func utf8Of(latin []byte) []byte {
	out := make([]byte, 0, len(latin)+len(latin)/2)
	for _, b := range latin {
		out = append(out, string(rune(b))...)
	}
	return out
}

// decode returns the drawing that is packed into JSON, or that JSON if it is
// the drawing itself, as in the first versions.
func decode(text []byte, limit int64) ([]byte, error) {
	var in struct {
		Type       string  `json:"type"`
		Encoding   string  `json:"encoding"`
		Compressed bool    `json:"compressed"`
		Encoded    *string `json:"encoded"`
	}
	if err := json.Unmarshal(text, &in); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoDrawing, err)
	}
	switch {
	case in.Encoded == nil && isDrawing(in.Type):
		return text, nil
	case in.Encoded == nil || in.Encoding != "bstring":
		return nil, fmt.Errorf("%w: its encoding is %q", ErrNoDrawing, in.Encoding)
	}
	packed := make([]byte, 0, len(*in.Encoded))
	for _, r := range *in.Encoded {
		if r > 0xff {
			return nil, fmt.Errorf("%w: %q is no byte", ErrNoDrawing, r)
		}
		packed = append(packed, byte(r)) //nolint:gosec // checked above
	}
	if !in.Compressed {
		return packed, nil
	}
	return unpack(packed, limit)
}

func unpack(packed []byte, limit int64) ([]byte, error) {
	z, err := zlib.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoDrawing, err)
	}
	out, err := io.ReadAll(io.LimitReader(z, limit+1))
	switch {
	case err != nil:
		return nil, fmt.Errorf("%w: %w", ErrNoDrawing, err)
	case int64(len(out)) > limit:
		return nil, fmt.Errorf("%w: it is larger than %d MB", ErrNoDrawing, limit>>20)
	}
	return out, nil
}
