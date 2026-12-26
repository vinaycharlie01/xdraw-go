package drawing

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
)

// This ports encodePngMetadata of image.ts: a PNG can hold the drawing that it
// shows, for the app to open it again.

// mimeType is the name of a drawing in a PNG.
const mimeType = "application/vnd.xdraw+json"

// pngEnd is the last chunk of every PNG.
const pngEnd = "\x00\x00\x00\x00IEND\xaeB`\x82"

// Embed puts the file of a drawing into a PNG, before its end.
func Embed(png, file []byte) ([]byte, error) {
	start, whole := bytes.CutSuffix(png, []byte(pngEnd))
	if !whole {
		return nil, errors.New("put the drawing into the PNG: it has no end")
	}
	var packed bytes.Buffer
	z := zlib.NewWriter(&packed)
	if _, err := z.Write(file); err != nil {
		return nil, fmt.Errorf("put the drawing into the PNG: %w", err)
	}
	if err := z.Close(); err != nil {
		return nil, fmt.Errorf("put the drawing into the PNG: %w", err)
	}
	// a chunk is its length, kind and content, and a checksum of the last two
	chunk := []byte("tEXt" + mimeType + "\x00" + `{"version":"1","encoding":"bstring","compressed":true,"encoded":"`)
	for _, b := range packed.Bytes() {
		// each byte is a character of its own, in Latin-1, inside of JSON
		switch {
		case b == '"' || b == '\\':
			chunk = append(chunk, '\\', b)
		case b < ' ':
			chunk = fmt.Appendf(chunk, `\u%04x`, b)
		default:
			chunk = append(chunk, b)
		}
	}
	chunk = append(chunk, `"}`...)
	size := binary.BigEndian.AppendUint32(nil, uint32(len(chunk)-len("tEXt"))) //nolint:gosec // drawings are far smaller
	sum := binary.BigEndian.AppendUint32(nil, crc32.ChecksumIEEE(chunk))
	return bytes.Join([][]byte{start, size, chunk, sum, []byte(pngEnd)}, nil), nil
}
