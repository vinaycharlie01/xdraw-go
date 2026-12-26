// Package font knows the fonts text is set in: their names in CSS and their
// proportions. It ports the font parts of packages/common.
package font

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// Family is a font: one of the built-in ones by its number, or a custom one
// by an id such as "google:Roboto".
type Family struct {
	ID     int
	Custom string
}

// Built-in fonts. The numbers are what drawings store; 4 was never used.
var (
	Virgil         = Family{ID: 1}
	Helvetica      = Family{ID: 2}
	Cascadia       = Family{ID: 3}
	Xdrawfont      = Family{ID: 5}
	Nunito         = Family{ID: 6}
	LilitaOne      = Family{ID: 7}
	ComicShanns    = Family{ID: 8}
	LiberationSans = Family{ID: 9}
	Assistant      = Family{ID: 10}
	// Xiaolai draws the Chinese, Japanese and Korean characters that
	// Xdrawfont lacks. Text isn't set in it directly.
	Xiaolai = Family{ID: 100}

	Default = Xdrawfont
)

// The fonts browsers fall back to for missing characters.
const (
	sansSerif = "sans-serif"
	monospace = "monospace"
	emoji     = "Segoe UI Emoji"
)

type metadata struct {
	name                            string
	unitsPerEm, ascender, descender float64
	lineHeight                      float64
}

var fonts = map[int]metadata{
	Virgil.ID:         {"Virgil", 1000, 886, -374, 1.25},
	Helvetica.ID:      {"Helvetica", 2048, 1577, -471, 1.15},
	Cascadia.ID:       {"Cascadia", 2048, 1900, -480, 1.2},
	Xdrawfont.ID:      {"Xdrawfont", 1000, 886, -374, 1.25},
	Nunito.ID:         {"Nunito", 1000, 1011, -353, 1.25},
	LilitaOne.ID:      {"Lilita One", 1000, 923, -220, 1.15},
	ComicShanns.ID:    {"Comic Shanns", 1000, 750, -250, 1.25},
	LiberationSans.ID: {"Liberation Sans", 2048, 1854, -434, 1.15},
	Assistant.ID:      {"Assistant", 2048, 1021, -287, 1.25},
	Xiaolai.ID:        {"Xiaolai", 1000, 880, -144, 1.25},
}

// Named returns the built-in font with the name, or the default one.
func Named(name string) Family {
	for id, m := range fonts {
		if m.name == name && id != Xiaolai.ID {
			return Family{ID: id}
		}
	}
	return Default
}

// metadata returns the font's proportions, or those of the default font when
// they aren't known. Those of custom fonts never are yet.
func (f Family) metadata() metadata {
	if m, ok := fonts[f.ID]; ok && f.Custom == "" {
		return m
	}
	return fonts[Default.ID]
}

// LineHeight is the height of a line, as a multiple of the font size.
func (f Family) LineHeight() float64 { return f.metadata().lineHeight }

// Baseline is how far below the top of a line its baseline is.
func (f Family) Baseline(size, lineHeight float64) float64 {
	m := f.metadata()
	em := size / m.unitsPerEm
	ascent := float64(em * m.ascender)
	return ascent + (lineHeight-ascent+float64(em*m.descender))/2
}

// CSS is the font's font-family value: its name and its fallbacks.
func (f Family) CSS() string {
	if f.Custom == "" && fonts[f.ID].name == "" || f == Xiaolai {
		return emoji
	}
	names := []string{f.Name()}
	generic := sansSerif
	switch f {
	case Xdrawfont:
		names = append(names, fonts[Xiaolai.ID].name)
	case Cascadia, ComicShanns:
		generic = monospace
	}
	return strings.Join(append(names, generic, emoji), ", ")
}

var notInSlug = regexp.MustCompile(`[^a-z0-9]+`)

// maxSlugLength keeps the readable part of a custom font's name short.
const maxSlugLength = 40

// Name is what CSS calls the font alone. Custom fonts get a generated name,
// as their ids may hold characters CSS gives a meaning.
func (f Family) Name() string {
	if f.Custom == "" {
		return fonts[f.ID].name
	}
	family := f.Custom
	if provider, name, ok := strings.Cut(f.Custom, ":"); ok && provider != "" && name != "" {
		family = name
	}
	slug := notInSlug.ReplaceAllString(strings.ToLower(family), "-")
	slug = strings.Trim(slug[:min(len(slug), maxSlugLength)], "-")
	if slug != "" {
		slug += "-"
	}
	hash := uint32(2166136261)
	for _, unit := range utf16.Encode([]rune(f.Custom)) {
		hash = (hash ^ uint32(unit)) * 16777619
	}
	return fmt.Sprintf("xf-%s%08x", slug, hash)
}

// Font is a family at a size in pixels.
type Font struct {
	Family Family
	Size   float64
}

// String is the font as CSS writes it.
func (f Font) String() string { return jsnum.String(f.Size) + "px " + f.Family.CSS() }

// MarshalJSON writes the number or the id.
func (f Family) MarshalJSON() ([]byte, error) {
	if f.Custom != "" {
		return json.Marshal(f.Custom)
	}
	return json.Marshal(f.ID)
}

// UnmarshalJSON reads a number or an id.
func (f *Family) UnmarshalJSON(data []byte) error {
	*f = Family{}
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, &f.Custom)
	}
	return json.Unmarshal(data, &f.ID)
}
