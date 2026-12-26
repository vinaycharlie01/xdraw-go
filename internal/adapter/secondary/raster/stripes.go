package raster

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"image"
	"math"
	"runtime"
	"sync"
)

// This does what tiledPng.ts does: a large image is drawn in stripes, and each
// is compressed before the next ones, so that only a few are in memory.

const (
	// largePixels is how large an image gets without asking.
	largePixels = 1_000_000_000
	// maxPixels and maxEdge are how large it can get at all.
	maxPixels = 1 << 31
	maxEdge   = 1 << 20
	// stripePixels is how much is drawn at once. It takes four bytes for each.
	stripePixels = 4 << 20
	// maxAtOnce is how many stripes are drawn side by side.
	maxAtOnce = 8
)

// encode makes a PNG of an image that draw makes part by part, from several
// goroutines. Each part is also compressed by itself, which takes longer than
// drawing it, and the pieces are put behind each other.
func (r *Rasterizer) encode(ctx context.Context, width, height int, draw func(part *image.RGBA) error) ([]byte, error) {
	rows := max(r.stripe/width, 1)
	pieces := make([]piece, min((height+rows-1)/rows, runtime.GOMAXPROCS(0), maxAtOnce))
	out := []byte("\x89PNG\r\n\x1a\n")
	header := binary.BigEndian.AppendUint32(nil, uint32(width))                  //nolint:gosec // at most maxEdge
	header = binary.BigEndian.AppendUint32(header, uint32(height))               //nolint:gosec // at most maxEdge
	out = appendChunk(out, "IHDR", append(header, bitDepth, withAlpha, 0, 0, 0)) // compressed and filtered as always, not interlaced
	sum := adler32.New()
	for top := 0; top < height; {
		var wait sync.WaitGroup
		n := 0
		for ; n < len(pieces) && top < height; n++ {
			p, part := &pieces[n], image.Rect(0, top, width, min(top+rows, height))
			top = part.Max.Y
			wait.Go(func() { p.err = p.make(part, part.Max.Y == height, draw) })
		}
		wait.Wait()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for i := range pieces[:n] {
			p := &pieces[i]
			if p.err != nil {
				return nil, p.err
			}
			_, _ = sum.Write(p.lines) // it never fails
			data := p.packed.Bytes()
			if len(out) == signatureAndHeader {
				data = append([]byte(zlibHeader), data...)
			}
			if i == n-1 && top == height {
				data = sum.Sum(data)
			}
			out = appendChunk(out, "IDAT", data)
		}
	}
	return appendChunk(out, "IEND", nil), nil
}

const (
	bitDepth  = 8 // of each color
	withAlpha = 6 // the kind of PNG with red, green, blue and alpha
	// signatureAndHeader is the length of what comes before the pixels.
	signatureAndHeader = 8 + 12 + 13
	// zlibHeader says that what follows is compressed the default way.
	zlibHeader = "\x78\x9c"
	filterSub  = 1 // a row has the differences to the pixels on the left
	filterUp   = 2 // or to those above
)

func appendChunk(out []byte, kind string, data []byte) []byte {
	out = binary.BigEndian.AppendUint32(out, uint32(len(data))) //nolint:gosec // a stripe is far smaller
	start := len(out)
	out = append(append(out, kind...), data...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[start:]))
}

// piece is a stripe of an image. Its memory is used for one after the other.
type piece struct {
	pixels []byte
	lines  []byte // the rows as differences, each after the number of its filter
	packed bytes.Buffer
	err    error
}

func (p *piece) make(part image.Rectangle, last bool, draw func(part *image.RGBA) error) error {
	stride, rows := 4*part.Dx(), part.Dy()
	if p.pixels == nil {
		p.pixels, p.lines = make([]byte, stride*rows), make([]byte, (stride+1)*rows)
	}
	p.pixels, p.lines = p.pixels[:stride*rows], p.lines[:(stride+1)*rows]
	clear(p.pixels)
	if err := draw(&image.RGBA{Pix: p.pixels, Stride: stride, Rect: part}); err != nil {
		return err
	}
	separate(p.pixels)
	for y := range rows {
		row, line := p.pixels[y*stride:][:stride], p.lines[y*(stride+1):][:stride+1]
		if y == 0 { // what is above is in another piece
			line[0] = filterSub
			copy(line[1:5], row)
			for i := 4; i < stride; i++ {
				line[1+i] = row[i] - row[i-4]
			}
			continue
		}
		line[0] = filterUp
		above, to := p.pixels[(y-1)*stride:][:stride], line[1:][:stride]
		for i, v := range row {
			to[i] = v - above[i]
		}
	}
	p.packed.Reset()
	w, err := flate.NewWriter(&p.packed, flate.DefaultCompression)
	if err != nil {
		return fmt.Errorf("write the PNG: %w", err)
	}
	if _, err := w.Write(p.lines); err != nil {
		return fmt.Errorf("write the PNG: %w", err)
	}
	end := w.Flush // so that the next piece can follow
	if last {
		end = w.Close
	}
	if err := end(); err != nil {
		return fmt.Errorf("write the PNG: %w", err)
	}
	return nil
}

// separate takes the alpha out of the colors, as a PNG wants them.
func separate(pixels []byte) {
	for i := 0; i < len(pixels); i += 4 {
		pix := pixels[i:][:4]
		a := uint32(pix[3])
		if a == 0 || a == math.MaxUint8 {
			continue
		}
		for k, v := range pix[:3] {
			pix[k] = uint8(min((uint32(v)*math.MaxUint8+a/2)/a, math.MaxUint8)) //nolint:gosec // it is at most 255
		}
	}
}

// notes are what the stripes find out.
type notes struct{ all sync.Map }

func (n *notes) add(what string) { n.all.Store(what, true) }

func (n *notes) has(what string) bool {
	_, ok := n.all.Load(what)
	return ok
}

// album has the pictures of a drawing, which all stripes need.
type album struct {
	mu       sync.Mutex
	pictures map[*node]image.Image // nil if it can't be read
}

func (a *album) of(n *node) image.Image {
	a.mu.Lock()
	defer a.mu.Unlock()
	picture, seen := a.pictures[n]
	if !seen {
		if a.pictures == nil {
			a.pictures = map[*node]image.Image{}
		}
		picture = decode(n.attrs["href"])
		a.pictures[n] = picture
	}
	return picture
}
