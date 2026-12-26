// Package fonts measures text with the fonts Xdraw comes with, and puts
// them into exported images.
package fonts

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
	"sync"

	typeface "github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/harfbuzz"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/text"
)

// face is a file of a font, for some of its characters.
type face struct {
	name         string // the file
	unicodeRange string
	weight       string
	ranges       [][2]rune // nil for every character

	once sync.Once
	font *typeface.Font
	err  error
}

func (f *face) covers(r rune) bool {
	for _, span := range f.ranges {
		if span[0] <= r && r <= span[1] {
			return true
		}
	}
	return f.ranges == nil
}

// Fonts are the fonts in a file system.
type Fonts struct {
	files fs.FS
	faces map[font.Family][]*face
}

// New finds the fonts of a file system by its faces.json. The fonts are read
// when they are needed.
func New(files fs.FS) (*Fonts, error) {
	data, err := fs.ReadFile(files, "faces.json")
	if err != nil {
		return nil, fmt.Errorf("find fonts: %w", err)
	}
	var list []struct {
		Family       int
		File         string
		UnicodeRange string
		Weight       string
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("read faces.json: %w", err)
	}
	f := &Fonts{files: files, faces: map[font.Family][]*face{}}
	for _, l := range list {
		ranges, err := parseRanges(l.UnicodeRange)
		if err != nil {
			return nil, fmt.Errorf("read faces.json: %s: %w", l.File, err)
		}
		family := font.Family{ID: l.Family}
		f.faces[family] = append(f.faces[family], &face{
			name: l.File, unicodeRange: l.UnicodeRange, weight: l.Weight, ranges: ranges,
		})
	}
	return f, nil
}

// parseRanges reads a CSS unicode-range, such as "U+20-7e, U+4??".
func parseRanges(s string) ([][2]rune, error) {
	if s == "" {
		return nil, nil
	}
	var out [][2]rune
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if len(part) < 3 || !strings.EqualFold(part[:2], "u+") {
			return nil, fmt.Errorf("unicode range %q", part)
		}
		first, last, ok := strings.Cut(part[2:], "-")
		if !ok {
			first, last = strings.ReplaceAll(first, "?", "0"), strings.ReplaceAll(first, "?", "f")
		}
		a, errA := strconv.ParseInt(first, 16, 32)
		b, errB := strconv.ParseInt(last, 16, 32)
		if errA != nil || errB != nil {
			return nil, fmt.Errorf("unicode range %q", part)
		}
		out = append(out, [2]rune{rune(a), rune(b)})
	}
	return out, nil
}

func (f *Fonts) load(a *face) (*typeface.Font, error) {
	a.once.Do(func() {
		var data []byte
		if data, a.err = fs.ReadFile(f.files, a.name); a.err == nil {
			a.font, a.err = parseWOFF2(data)
		}
	})
	return a.font, a.err
}

// families are the fonts to look for a character in. Liberation Sans takes the
// same room as Helvetica and stands in for the fonts of the system.
func families(f font.Family) []font.Family {
	if f == font.Xdrawfont {
		return []font.Family{f, font.Xiaolai, font.LiberationSans}
	}
	return []font.Family{f, font.LiberationSans}
}

// find returns the font that draws a character, or nil.
func (f *Fonts) find(family font.Family, r rune) *typeface.Font {
	for _, name := range families(family) {
		for _, a := range f.faces[name] {
			if !a.covers(r) {
				continue
			}
			if loaded, err := f.load(a); err == nil {
				if _, ok := loaded.NominalGlyph(r); ok {
					return loaded
				}
			}
		}
	}
	return nil
}

// LineWidth returns the width of a line as Chromium measures it. A character
// that no font has counts as a square, which is about right for emojis.
func (f *Fonts) LineWidth(line string, of font.Font) float64 { return f.lay(line, of, nil) }

// Draw draws a line. Characters that no font has are left out.
func (f *Fonts) Draw(line string, of font.Font, pen text.Pen) { f.lay(line, of, pen) }

// TrueType returns the files of a font for programs that can't read WOFF2.
func (f *Fonts) TrueType(family font.Family) ([][]byte, error) {
	var out [][]byte
	for _, a := range f.faces[family] {
		data, err := fs.ReadFile(f.files, a.name)
		if err != nil {
			return nil, fmt.Errorf("read font: %w", err)
		}
		plain, err := unpackedWOFF2(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.name, err)
		}
		out = append(out, plain)
	}
	return out, nil
}

// lay measures a line, and draws it if there is a pen.
func (f *Fonts) lay(line string, of font.Font, pen text.Pen) float64 {
	runes := []rune(line)
	var total float32 // as in Chromium
	for start := 0; start < len(runes); {
		used := f.find(of.Family, runes[start])
		end := start + 1
		for end < len(runes) && (isMark(runes[end]) || f.find(of.Family, runes[end]) == used) {
			end++
		}
		if used == nil {
			for _, r := range runes[start:end] {
				if !isMark(r) {
					total += float32(of.Size)
				}
			}
		} else {
			total = shape(total, used, runes[start:end], of.Size, pen)
		}
		start = end
	}
	return float64(total)
}

// isMark reports whether a character belongs to the one before it.
func isMark(r rune) bool {
	return r == 0x200d || r >= 0xfe00 && r <= 0xfe0f || r >= 0x300 && r <= 0x36f ||
		r >= 0x1f3fb && r <= 0x1f3ff || r >= 0xe0020 && r <= 0xe007f
}

// shape adds the width of a run of characters of the same font to total, and
// draws it there if there is a pen.
func shape(total float32, f *typeface.Font, runes []rune, size float64, pen text.Pen) float32 {
	const one = 1 << 16 // widths are counted in 1/65536 pixels
	upem := int32(f.Upem())
	face := typeface.NewFace(f)
	shaper := harfbuzz.NewFont(face)
	shaper.XScale, shaper.YScale = upem, upem
	b := harfbuzz.NewBuffer()
	b.AddRunes(runes, 0, -1)
	b.GuessSegmentProperties()
	b.Shape(shaper, nil)

	// Chromium cuts sizes down to hundredths, and glyphs to 1/64 pixels
	size = math.Floor(float64(float32(size)*100)) / 100
	scale := math.Round(math.Floor(size*64) * one / float64(upem))
	kerningScale := math.Floor(size * one * one / float64(upem))
	for i, p := range b.Pos {
		if pen != nil {
			scale := size / float64(upem)
			draw(face, b.Info[i].Glyph, float64(total)+float64(p.XOffset)*scale, -float64(p.YOffset)*scale, scale, pen)
		}
		own := face.HorizontalAdvance(b.Info[i].Glyph)
		kerning := float64(p.XAdvance) - float64(own)
		advance := math.Round(float64(own)*scale/64) + math.Floor(kerning*kerningScale/one+0.5)
		total += float32(advance / one)
	}
	return total
}

func draw(face *typeface.Face, glyph typeface.GID, x, y, scale float64, pen text.Pen) {
	outline, ok := face.GlyphData(glyph).(typeface.GlyphOutline)
	if !ok {
		return
	}
	for _, s := range outline.Segments {
		at := func(i int) (float64, float64) {
			return x + float64(s.Args[i].X)*scale, y - float64(s.Args[i].Y)*scale
		}
		ax, ay := at(0)
		switch s.Op {
		case opentype.SegmentOpMoveTo:
			pen.MoveTo(ax, ay)
		case opentype.SegmentOpLineTo:
			pen.LineTo(ax, ay)
		case opentype.SegmentOpQuadTo:
			bx, by := at(1)
			pen.QuadTo(ax, ay, bx, by)
		case opentype.SegmentOpCubeTo:
			bx, by := at(1)
			cx, cy := at(2)
			pen.CubeTo(ax, ay, bx, by, cx, cy)
		}
	}
}

// Faces are the @font-face rules for the text of the elements. A rule holds a
// whole file, not only the characters that are used.
func (f *Fonts) Faces(elements []*element.Element) ([]string, error) {
	var used []font.Family
	characters := map[font.Family]string{}
	for _, e := range elements {
		if e.Type != element.Text {
			continue
		}
		if _, seen := characters[e.FontFamily]; !seen {
			used = append(used, e.FontFamily)
		}
		characters[e.FontFamily] += e.OriginalText
	}
	if s := characters[font.Xdrawfont]; text.ContainsCJK(s) {
		// fallbacks come first, for the main font to win
		used = append([]font.Family{font.Xiaolai}, used...)
		characters[font.Xiaolai] = s
	}
	var rules []string
	for _, family := range used {
		for _, a := range f.faces[family] {
			if !strings.ContainsFunc(characters[family], a.covers) {
				continue
			}
			data, err := fs.ReadFile(f.files, a.name)
			if err != nil {
				return nil, fmt.Errorf("embed font %s: %w", family.Name(), err)
			}
			rules = append(rules, a.rule(family.Name(), data))
		}
	}
	return rules, nil
}

func (f *face) rule(name string, data []byte) string {
	var b strings.Builder
	fmt.Fprintf(&b, "@font-face { font-family: %q; src: url(data:font/woff2;base64,%s);",
		name, base64.StdEncoding.EncodeToString(data))
	if f.weight != "" && f.weight != "400" {
		b.WriteString(" font-weight: " + f.weight + ";")
	}
	if f.unicodeRange != "" {
		b.WriteString(" unicode-range: " + f.unicodeRange + ";")
	}
	b.WriteString(" }")
	return b.String()
}
