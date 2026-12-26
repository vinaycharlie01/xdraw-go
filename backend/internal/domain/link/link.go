// Package link makes the web addresses people put on elements safe to use. It
// ports normalizeLink of packages/common, with @braintree/sanitize-url.
package link

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

// blank replaces addresses that could run code.
const blank = "about:blank"

var (
	entity        = regexp.MustCompile(`&#(\w+);?`)
	hiddenControl = regexp.MustCompile(`&(?i:newline|tab);`)
	scheme        = regexp.MustCompile(`(?m)^.+(:|&colon;)`)
	dangerous     = regexp.MustCompile(`^\W*(javascript|data|vbscript)`)
	lineBreaks    = strings.NewReplacer("\u2028", "\n", "\u2029", "\n")
)

// Normalize trims an address and replaces one that could run code. An empty
// address stays empty.
func Normalize(address string) string {
	address = trim(address)
	if address == "" {
		return ""
	}
	clean := entity.ReplaceAllStringFunc(strings.ReplaceAll(address, `"`, "&quot;"), decodeEntity)
	clean = hiddenControl.ReplaceAllString(clean, "")
	clean = trim(strings.Map(func(r rune) rune {
		if r <= 0x1f || r >= 0x7f && r <= 0x9f || r >= 0x2000 && r <= 0x200d || r == 0xfeff {
			return -1
		}
		return r
	}, clean))
	switch {
	case clean == "":
		return blank
	case clean[0] == '.', clean[0] == '/':
		return clean
	case dangerous.MatchString(scheme.FindString(lineBreaks.Replace(strings.ToLower(clean)))):
		return blank
	}
	return clean
}

// trim is JavaScript's String.trim.
func trim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r != 0x85 && (r == 0xfeff || strings.TrimSpace(string(r)) == "")
	})
}

// decodeEntity decodes a numeric entity the way JavaScript converts strings to
// numbers. One that isn't a number, such as "&#x41;", decodes to a control
// character, which is dropped later.
func decodeEntity(match string) string {
	digits := strings.TrimSuffix(match[2:], ";")
	var unit uint16
	if len(digits) > 2 && digits[0] == '0' && strings.ContainsAny(digits[1:2], "xXbBoO") && !strings.Contains(digits, "_") {
		n, _ := strconv.ParseUint(digits, 0, 64)
		unit = uint16(n) //nolint:gosec // wraps as in JavaScript
	} else if strings.Trim(digits, "0123456789eE") == "" {
		if x, err := strconv.ParseFloat(digits, 64); err == nil {
			unit = uint16(math.Mod(x, 1<<16))
		}
	}
	return string(utf16.Decode([]uint16{unit}))
}
