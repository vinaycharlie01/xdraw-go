// Package color reads CSS colors the forgiving way tinycolor2 1.6.0 does and
// ports packages/common/src/colors.ts, including the filter that turns a light
// drawing into a dark one.
package color

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// Format is how a color was written.
type Format string

// Formats.
const (
	Name       Format = "name"
	Hex        Format = "hex"
	HexAlpha   Format = "hex8"
	RGB        Format = "rgb"
	RGBPercent Format = "prgb"
	HSL        Format = "hsl"
	HSV        Format = "hsv"
)

// Color is a parsed color: channels from 0 to 255, alpha from 0 to 1.
// Unreadable input is opaque black with an empty Format.
type Color struct {
	R, G, B, A float64
	Format     Format
}

// Valid says whether the input could be read as a color.
func (c Color) Valid() bool { return c.Format != "" }

const (
	space = `\s\v\p{Z}\x{feff}` // what \s means in JavaScript
	unit  = `((?:[-+]?\d*\.\d+%?)|(?:[-+]?\d+%?))`
	gap   = `[,` + space + `|]+`
	three = `[` + space + `|(]+` + unit + gap + unit + gap + unit
)

// The functional notations, in the order they are tried. An rgba() never
// matches rgb, as only spaces and parentheses may follow the name.
var notations = []struct {
	name string
	re   *regexp.Regexp
}{
	{"rgb", regexp.MustCompile(`rgb` + three)},
	{"rgb", regexp.MustCompile(`rgba` + three + gap + unit)},
	{"hsl", regexp.MustCompile(`hsl` + three)},
	{"hsl", regexp.MustCompile(`hsla` + three + gap + unit)},
	{"hsv", regexp.MustCompile(`hsv` + three)},
	{"hsv", regexp.MustCompile(`hsva` + three + gap + unit)},
}

var (
	trim  = regexp.MustCompile(`^[` + space + `]+|[` + space + `]+$`)
	float = regexp.MustCompile(`^[-+]?(\d+\.?\d*|\.\d+)`)
)

// Parse reads a color.
func Parse(s string) Color {
	s = strings.ToLower(trim.ReplaceAllString(s, ""))
	named := false
	if hex, ok := names[s]; ok {
		s, named = hex, true
	} else if s == "transparent" {
		return Color{Format: Name}
	}
	for _, n := range notations {
		m := n.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		c := Color{A: 1}
		if len(m) == 5 {
			if a := parseFloat(m[4]); a >= 0 && a <= 1 {
				c.A = a
			}
		}
		switch n.name {
		case "rgb":
			c.R, c.G, c.B = bound(m[1], 255)*255, bound(m[2], 255)*255, bound(m[3], 255)*255
			c.Format = RGB
			if strings.HasSuffix(m[1], "%") {
				c.Format = RGBPercent
			}
		case "hsl":
			c.R, c.G, c.B = fromHSL(bound(m[1], 360), bound(percentage(m[2]), 100), bound(percentage(m[3]), 100))
			c.Format = HSL
		default:
			c.R, c.G, c.B = fromHSV(bound(m[1], 360)*6, bound(percentage(m[2]), 100), bound(percentage(m[3]), 100))
			c.Format = HSV
		}
		return c.settled()
	}
	c, ok := parseHex(strings.TrimPrefix(s, "#"))
	if ok && named {
		c.Format = Name
	}
	return c
}

func parseHex(s string) (Color, bool) {
	none := Color{A: 1}
	if len(s) == 3 || len(s) == 4 {
		var b strings.Builder
		for i := range len(s) {
			b.WriteByte(s[i])
			b.WriteByte(s[i])
		}
		s = b.String()
	}
	if len(s) != 6 && len(s) != 8 {
		return none, false
	}
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return none, false
	}
	c := Color{A: 1, Format: Hex}
	if len(s) == 8 {
		c.A, c.Format = float64(v&0xff)/255, HexAlpha
		v >>= 8
	}
	channel := func(n uint64) float64 {
		if n == 255 {
			return 255
		}
		return float64(n) / 255 * 255
	}
	c.R, c.G, c.B = channel(v>>16), channel(v>>8&0xff), channel(v&0xff)
	return c.settled(), true
}

// settled keeps channels out of (0, 1), where they would read as fractions.
func (c Color) settled() Color {
	for _, v := range []*float64{&c.R, &c.G, &c.B} {
		if *v = geom.Clamp(*v, 0, 255); *v < 1 {
			*v = jsnum.Round(*v)
		}
	}
	return c
}

func parseFloat(s string) float64 {
	v, err := strconv.ParseFloat(float.FindString(s), 64)
	if err != nil {
		return math.NaN()
	}
	return v
}

// percentage writes a fraction as a percentage, leaving others alone.
func percentage(s string) string {
	if n, err := strconv.ParseFloat(s, 64); err == nil && n <= 1 {
		return jsnum.String(n*100) + "%"
	}
	return s
}

// bound maps [0, limit], or a percentage, to [0, 1].
func bound(s string, limit float64) float64 {
	if strings.Contains(s, ".") && parseFloat(s) == 1 {
		s = "100%"
	}
	n := min(limit, max(0, parseFloat(s)))
	if strings.Contains(s, "%") {
		// parseInt on the printed number, which stops at the exponent
		digits, _, _ := strings.Cut(jsnum.String(n*limit), "e")
		n = math.Trunc(parseFloat(digits)) / 100
	}
	if math.Abs(n-limit) < 0.000001 {
		return 1
	}
	return math.Mod(n, limit) / limit
}

func fromHSL(h, s, l float64) (r, g, b float64) {
	if s == 0 {
		return l * 255, l * 255, l * 255
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - float64(l*s)
	}
	p := 2*l - q
	channel := func(t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		switch {
		case t < 1.0/6:
			return p + float64((q-p)*6*t)
		case t < 1.0/2:
			return q
		case t < 2.0/3:
			return p + float64((q-p)*(2.0/3-t)*6)
		}
		return p
	}
	return channel(h+1.0/3) * 255, channel(h) * 255, channel(h-1.0/3) * 255
}

func fromHSV(h, s, v float64) (r, g, b float64) {
	i := math.Floor(h)
	f := h - i
	p := v * (1 - s)
	q := v * (1 - float64(f*s))
	t := v * (1 - float64((1-f)*s))
	m := int(i) % 6
	return [...]float64{v, q, p, p, t, v}[m] * 255,
		[...]float64{t, v, v, q, p, p}[m] * 255,
		[...]float64{p, p, t, v, v, q}[m] * 255
}

// Hex writes the color as #rrggbb, or #rrggbbaa when it is see-through.
func (c Color) Hex() string {
	return hexOf(jsnum.Round(c.R), jsnum.Round(c.G), jsnum.Round(c.B), c.A)
}

func hexOf(r, g, b, a float64) string {
	const digits = "0123456789abcdef"
	out := []byte{'#'}
	add := func(v float64) { n := uint8(v); out = append(out, digits[n>>4], digits[n&15]) }
	add(r)
	add(g)
	add(b)
	if a < 1 {
		add(jsnum.Round(a * 255))
	}
	return string(out)
}

// RGBA returns a color's parts, from 0 to 255, and its opacity, from 0 to 1. ok
// is false when it isn't a color.
func RGBA(s string) (r, g, b uint8, a float64, ok bool) {
	c := Parse(s)
	part := func(v float64) uint8 { return uint8(math.Round(min(max(v, 0), 255))) }
	return part(c.R), part(c.G), part(c.B), c.A, c.Valid()
}

// ToHex rewrites a color in hex. ok is false when it can't be read.
func ToHex(s string) (hex string, ok bool) {
	c := Parse(s)
	if !c.Valid() {
		return "", false
	}
	return c.Hex(), true
}

// WithAlpha replaces the opacity of a color, leaving unreadable ones alone.
func WithAlpha(s string, alpha float64) string {
	c := Parse(s)
	if !c.Valid() {
		return s
	}
	c.A = alpha
	return c.Hex()
}

// IsTransparent says whether nothing of the color can be seen.
func IsTransparent(s string) bool { return Parse(s).A == 0 }

// IsOpaque says whether nothing can be seen through the color.
func IsOpaque(s string) bool { return Parse(s).A == 1 }

// DefaultDarkThreshold is the usual brightness below which a color is dark.
const DefaultDarkThreshold = 160

// IsDark says whether the color's brightness (0-255) is below the threshold.
// An unreadable color counts as dark, a transparent one doesn't.
func IsDark(s string, threshold float64) bool {
	c := Parse(s)
	if s == "" {
		return true
	}
	if c.A == 0 {
		return false
	}
	r, g, b := jsnum.Round(c.R), jsnum.Round(c.G), jsnum.Round(c.B)
	return !c.Valid() || (r*299+g*587+b*114)/1000 < threshold
}

// NormalizeInput cleans a color a person typed, adding a missing #. ok is
// false when it isn't a color.
func NormalizeInput(s string) (cleaned string, ok bool) {
	s = trim.ReplaceAllString(s, "")
	c := Parse(s)
	if c.A == 0 {
		return s, true
	}
	if (c.Format == Hex || c.Format == HexAlpha) && !strings.HasPrefix(s, "#") {
		s = "#" + s
	}
	if !c.Valid() {
		return "", false
	}
	return s, true
}

// luminance is WCAG's relative luminance.
func (c Color) luminance() float64 {
	linear := func(v float64) float64 {
		if v = jsnum.Round(v) / 255; v <= 0.03928 {
			return v / 12.92
		}
		return jsnum.Pow((v+0.055)/1.055, 2.4)
	}
	return float64(0.2126*linear(c.R)) + float64(0.7152*linear(c.G)) + float64(0.0722*linear(c.B))
}

// MostReadable picks the color with the most contrast to the background, in
// hex without its opacity.
func MostReadable(background string, colors []string) string {
	base := Parse(background).luminance()
	var best Color
	score := 0.0
	for _, s := range colors {
		c := Parse(s)
		l := c.luminance()
		if contrast := (max(base, l) + 0.05) / (min(base, l) + 0.05); contrast > score {
			best, score = c, contrast
		}
	}
	best.A = 1
	return best.Hex()
}
