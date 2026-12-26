package fonts

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"slices"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
)

var errWOFF2 = errors.New("malformed WOFF2 font")

// knownTags are the table names WOFF2 writes as a number.
const knownTags = "cmapheadhheahmtxmaxpnameOS/2postcvt fpgmglyflocaprepCFF VORGEBDTEBLCgasphdmxkernLTSHPCLTVDMXvheavmtx" +
	"BASEGDEFGPOSGSUBEBSCJSTFMATHCBDTCBLCCOLRCPALSVG sbixacntavarbdatblocbslncvarfdscfeatfmtxfvargvarhstyjustlcarmort" +
	"morxopbdproptrakZapfSilfGlatGlocFeatSill"

const (
	woff2HeaderSize = 48
	arbitraryTag    = 63
	headSize        = 54
	// maxFontSize is well above any font that is worth embedding.
	maxFontSize = 1 << 28
)

type table struct {
	tag         string
	transformed bool
	data        []byte
}

// parseWOFF2 reads a font.
func parseWOFF2(data []byte) (*font.Font, error) {
	plain, err := unpackedWOFF2(data)
	if err != nil {
		return nil, err
	}
	loader, err := opentype.NewLoader(bytes.NewReader(plain))
	if err != nil {
		return nil, fmt.Errorf("read font: %w", err)
	}
	f, err := font.NewFont(loader)
	if err != nil {
		return nil, fmt.Errorf("read font: %w", err)
	}
	return f, nil
}

// unpackedWOFF2 turns a WOFF2 file into a TrueType or OpenType one.
func unpackedWOFF2(data []byte) ([]byte, error) {
	tables, err := unpackWOFF2(data)
	if err != nil {
		return nil, err
	}
	var outlines glyphs
	for _, t := range tables {
		if t.tag == "glyf" && t.transformed {
			if outlines, err = rebuild(t.data); err != nil {
				return nil, err
			}
		}
	}
	kept := tables[:0]
	for _, t := range tables {
		switch {
		case t.tag == "DSIG":
			continue
		case t.tag == "glyf" && t.transformed:
			t.data = outlines.glyf
		case t.tag == "loca" && t.transformed:
			t.data = outlines.loca
		case t.tag == "head" && outlines.loca != nil && len(t.data) >= headSize:
			t.data = bytes.Clone(t.data)
			binary.BigEndian.PutUint16(t.data[headSize-4:], 1) // loca has 32 bits
		case t.tag == "hmtx" && t.transformed:
			t.data = withBearings(t.data, tables, outlines.left)
		}
		kept = append(kept, t)
	}
	slices.SortFunc(kept, func(a, b table) int { return strings.Compare(a.tag, b.tag) })
	return sfnt(kept), nil
}

func unpackWOFF2(data []byte) ([]table, error) {
	if len(data) < woff2HeaderSize || string(data[:4]) != "wOF2" {
		return nil, errWOFF2
	}
	count := int(binary.BigEndian.Uint16(data[12:]))
	compressed := int(binary.BigEndian.Uint32(data[20:]))
	r := reader{data: data[woff2HeaderSize:]}
	tables := make([]table, count)
	sizes := make([]int, count)
	total := 0
	for i := range tables {
		flags := r.byte()
		version := flags >> 6
		t := &tables[i]
		if known := int(flags & arbitraryTag); known != arbitraryTag {
			t.tag = knownTags[known*4 : known*4+4]
		} else {
			t.tag = string(r.take(4))
		}
		// for glyf and loca the versions count the other way around
		t.transformed = version != 0
		if t.tag == "glyf" || t.tag == "loca" {
			t.transformed = version != 3
		}
		sizes[i] = r.base128()
		if t.transformed {
			sizes[i] = r.base128()
		}
		total += sizes[i]
	}
	if r.failed || compressed > len(r.data) || total > maxFontSize {
		return nil, errWOFF2
	}
	unpacked := make([]byte, total)
	if _, err := io.ReadFull(brotli.NewReader(bytes.NewReader(r.data[:compressed])), unpacked); err != nil {
		return nil, fmt.Errorf("unpack font: %w", err)
	}
	for i := range tables {
		tables[i].data, unpacked = unpacked[:sizes[i]], unpacked[sizes[i]:]
	}
	return tables, nil
}

type reader struct {
	data   []byte
	failed bool
}

func (r *reader) take(n int) []byte {
	if len(r.data) < n {
		r.failed = true
		return make([]byte, n)
	}
	head := r.data[:n]
	r.data = r.data[n:]
	return head
}

func (r *reader) byte() byte { return r.take(1)[0] }

// base128 reads a number of up to 5 bytes with 7 bits each.
func (r *reader) base128() int {
	n := 0
	for range 5 {
		b := r.byte()
		n = n<<7 | int(b&0x7f)
		if b&0x80 == 0 {
			return n
		}
	}
	r.failed = true
	return 0
}

// withBearings turns a transformed hmtx table into a plain one. Glyphs start
// where their outlines do.
func withBearings(data []byte, tables []table, left []int16) []byte {
	metrics := 0
	for _, t := range tables {
		if t.tag == "hhea" && len(t.data) >= 36 {
			metrics = int(binary.BigEndian.Uint16(t.data[34:]))
		}
	}
	if metrics > len(left) {
		return nil
	}
	r := reader{data: data}
	flags := r.byte()
	widths := r.take(2 * metrics)
	if flags&1 == 0 { // the first ones are there
		copyBearings(left[:metrics], &r)
	}
	if flags&2 == 0 {
		copyBearings(left[metrics:], &r)
	}
	if r.failed {
		return nil
	}
	out := make([]byte, 0, 2*metrics+2*len(left))
	for i, bearing := range left {
		if i < metrics {
			out = append(out, widths[2*i:2*i+2]...)
		}
		out = binary.BigEndian.AppendUint16(out, uint16(bearing)) //nolint:gosec // a signed number
	}
	return out
}

func copyBearings(to []int16, r *reader) {
	for i := range to {
		to[i] = int16(binary.BigEndian.Uint16(r.take(2))) //nolint:gosec // a signed number
	}
}

// sfnt packs tables into an uncompressed font.
func sfnt(tables []table) []byte {
	const headerSize, entrySize = 12, 16
	out := binary.BigEndian.AppendUint32(nil, 0x00010000)
	if slices.ContainsFunc(tables, func(t table) bool { return t.tag == "CFF " }) {
		out = []byte("OTTO")
	}
	out = binary.BigEndian.AppendUint16(out, uint16(len(tables))) //nolint:gosec // read from 16 bits
	power := bits.Len(uint(len(tables))) - 1                      // for binary search
	for _, v := range [3]int{entrySize << power, power, entrySize*len(tables) - entrySize<<power} {
		out = binary.BigEndian.AppendUint16(out, uint16(v)) //nolint:gosec // as above
	}
	at := headerSize + entrySize*len(tables)
	for _, t := range tables {
		out = append(out, t.tag...)
		out = binary.BigEndian.AppendUint32(out, checksum(t.data))
		out = binary.BigEndian.AppendUint32(out, uint32(at))          //nolint:gosec // below maxFontSize
		out = binary.BigEndian.AppendUint32(out, uint32(len(t.data))) //nolint:gosec // as above
		at += (len(t.data) + 3) &^ 3
	}
	for _, t := range tables {
		out = append(out, t.data...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	return out
}

// checksum adds up a table as numbers of 32 bits.
func checksum(data []byte) uint32 {
	var sum uint32
	for ; len(data) >= 4; data = data[4:] {
		sum += binary.BigEndian.Uint32(data)
	}
	var rest [4]byte
	copy(rest[:], data)
	return sum + binary.BigEndian.Uint32(rest[:])
}
