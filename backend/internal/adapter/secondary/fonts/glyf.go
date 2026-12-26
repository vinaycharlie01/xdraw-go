package fonts

import (
	"encoding/binary"
	"math"
)

// flags of a point in a glyf table, and of a part of a composite glyph
const (
	onCurve      = 1 << 0
	overlap      = 1 << 6
	wordArgs     = 1 << 0
	haveScale    = 1 << 3
	moreParts    = 1 << 5
	haveXYScale  = 1 << 6
	have2x2      = 1 << 7
	instructions = 1 << 8
)

// glyphs is a rebuilt glyf table.
type glyphs struct {
	glyf, loca []byte
	left       []int16 // where each glyph starts, for the hmtx table
}

// rebuild undoes the transformation of the glyf table that WOFF2 makes, as
// https://www.w3.org/TR/WOFF2/#glyf_table_format describes it.
func rebuild(data []byte) (glyphs, error) {
	r := reader{data: data}
	r.take(2)
	options := binary.BigEndian.Uint16(r.take(2))
	count := int(binary.BigEndian.Uint16(r.take(2)))
	r.take(2) // the format of loca; the long one is always used here
	var sizes [7]int
	for i := range sizes {
		sizes[i] = int(binary.BigEndian.Uint32(r.take(4)))
	}
	var streams [7]reader
	for i, size := range sizes {
		if size > len(r.data) {
			return glyphs{}, errWOFF2
		}
		streams[i].data = r.take(size)
	}
	contours, points, flags, coordinates, parts, boxes, code := &streams[0], &streams[1], &streams[2], &streams[3], &streams[4], &streams[5], &streams[6]
	bitmap := boxes.take((count + 31) / 32 * 4)
	var overlaps []byte
	if options&1 != 0 {
		overlaps = r.take((count + 7) / 8)
	}

	out := glyphs{left: make([]int16, count), loca: make([]byte, 0, 4*(count+1))}
	for i := range count {
		out.loca = binary.BigEndian.AppendUint32(out.loca, uint32(len(out.glyf))) //nolint:gosec // below maxFontSize
		n := int16(binary.BigEndian.Uint16(contours.take(2)))                     //nolint:gosec // a signed number
		hasBox := bitmap[i/8]&(0x80>>(i%8)) != 0
		switch {
		case n == 0:
		case n < 0:
			box := boxes.take(8)
			out.glyf = binary.BigEndian.AppendUint16(out.glyf, math.MaxUint16)
			out.glyf = append(out.glyf, box...)
			out.left[i] = int16(binary.BigEndian.Uint16(box)) //nolint:gosec // a signed number
			var instructed bool
			out.glyf, instructed = composite(out.glyf, parts)
			if instructed {
				size := coordinates.number255()
				out.glyf = binary.BigEndian.AppendUint16(out.glyf, uint16(size)) //nolint:gosec // read from 16 bits
				out.glyf = append(out.glyf, code.take(size)...)
			}
		default:
			ends := make([]int, n)
			total := 0
			for c := range ends {
				total += points.number255()
				ends[c] = total - 1
			}
			var box []byte
			if hasBox {
				box = boxes.take(8)
			}
			overlapping := overlaps != nil && overlaps[i/8]&(0x80>>(i%8)) != 0
			out.glyf, out.left[i] = simple(out.glyf, ends, total, flags, coordinates, code, box, overlapping)
		}
		for len(out.glyf)%4 != 0 {
			out.glyf = append(out.glyf, 0)
		}
	}
	out.loca = binary.BigEndian.AppendUint32(out.loca, uint32(len(out.glyf))) //nolint:gosec // as above
	for _, s := range streams {
		if s.failed {
			return glyphs{}, errWOFF2
		}
	}
	return out, nil
}

func composite(glyf []byte, parts *reader) (out []byte, instructed bool) {
	for {
		head := parts.take(4)
		glyf = append(glyf, head...)
		flags := binary.BigEndian.Uint16(head)
		size := 2
		if flags&wordArgs != 0 {
			size = 4
		}
		switch {
		case flags&haveScale != 0:
			size += 2
		case flags&haveXYScale != 0:
			size += 4
		case flags&have2x2 != 0:
			size += 8
		}
		glyf = append(glyf, parts.take(size)...)
		instructed = instructed || flags&instructions != 0
		if flags&moreParts == 0 || parts.failed {
			return glyf, instructed
		}
	}
}

// simple rebuilds a glyph of points. The flags and coordinates aren't packed
// again.
func simple(glyf []byte, ends []int, total int, flags, coordinates, code *reader, box []byte, overlapping bool) ([]byte, int16) {
	type point struct {
		dx, dy int
		on     bool
	}
	all := make([]point, 0, min(total, len(flags.data)))
	x, y := 0, 0
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, math.MinInt, math.MinInt
	for range min(total, len(flags.data)) {
		flag := flags.byte()
		dx, dy := triplet(int(flag&0x7f), coordinates)
		all = append(all, point{dx, dy, flag&0x80 == 0})
		x, y = x+dx, y+dy
		minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
	}
	size := coordinates.number255()
	put := func(v int) { glyf = binary.BigEndian.AppendUint16(glyf, uint16(v)) } //nolint:gosec // coordinates have 16 bits
	put(len(ends))
	left := int16(minX) //nolint:gosec // as above
	if box != nil {
		glyf = append(glyf, box...)
		left = int16(binary.BigEndian.Uint16(box)) //nolint:gosec // a signed number
	} else {
		for _, v := range [4]int{minX, minY, maxX, maxY} {
			put(v)
		}
	}
	for _, end := range ends {
		put(end)
	}
	put(size)
	glyf = append(glyf, code.take(size)...)
	for i, p := range all {
		var flag byte
		if p.on {
			flag = onCurve
		}
		if i == 0 && overlapping {
			flag |= overlap
		}
		glyf = append(glyf, flag)
	}
	for _, p := range all {
		put(p.dx)
	}
	for _, p := range all {
		put(p.dy)
	}
	return glyf, left
}

// triplet reads how far a point is from the one before.
func triplet(flag int, r *reader) (dx, dy int) {
	sign := func(positive int, v int) int {
		if positive&1 != 0 {
			return v
		}
		return -v
	}
	switch {
	case flag < 10:
		return 0, sign(flag, (flag&14)<<7+int(r.byte()))
	case flag < 20:
		return sign(flag, ((flag-10)&14)<<7+int(r.byte())), 0
	case flag < 84:
		b0, b1 := flag-20, int(r.byte())
		return sign(flag, 1+(b0&0x30)+b1>>4), sign(flag>>1, 1+(b0&0x0c)<<2+b1&0x0f)
	case flag < 120:
		b0, b := flag-84, r.take(2)
		return sign(flag, 1+(b0/12)<<8+int(b[0])), sign(flag>>1, 1+((b0%12)>>2)<<8+int(b[1]))
	case flag < 124:
		b := r.take(3)
		return sign(flag, int(b[0])<<4+int(b[1])>>4), sign(flag>>1, int(b[1]&0x0f)<<8+int(b[2]))
	default:
		b := r.take(4)
		return sign(flag, int(b[0])<<8+int(b[1])), sign(flag>>1, int(b[2])<<8+int(b[3]))
	}
}

// number255 reads a number that takes 1 to 3 bytes.
func (r *reader) number255() int {
	switch b := r.byte(); b {
	case 253:
		return int(binary.BigEndian.Uint16(r.take(2)))
	case 254:
		return 506 + int(r.byte())
	case 255:
		return 253 + int(r.byte())
	default:
		return int(b)
	}
}
