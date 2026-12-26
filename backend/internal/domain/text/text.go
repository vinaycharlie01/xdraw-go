// Package text measures text and breaks it into lines. It ports
// textMeasurements.ts and textWrapping.ts of packages/element.
//
// Offsets into text count UTF-16 units, as browsers do.
package text

import (
	"math"
	"strings"
	"unicode/utf16"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
)

// Measurer knows how wide text is.
type Measurer interface {
	// LineWidth returns the width of a single line in pixels.
	LineWidth(line string, f font.Font) float64
}

var newlines = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// NormalizeLines makes every line end in \n.
func NormalizeLines(s string) string { return newlines.Replace(s) }

// Normalize makes every line end in \n and turns tabs, which browsers and
// canvases draw differently, into spaces.
func Normalize(s string) string {
	return strings.ReplaceAll(NormalizeLines(s), "\t", "        ")
}

// Size is the room text takes when no line is wrapped.
func Size(m Measurer, s string, f font.Font, lineHeight float64) (width, height float64) {
	lines := strings.Split(Normalize(s), "\n")
	for _, line := range lines {
		if line == "" {
			line = " "
		}
		width = max(width, m.LineWidth(line, f))
	}
	return width, f.Size * lineHeight * float64(len(lines))
}

// DetectLineHeight derives the line height from the height of the text.
func DetectLineHeight(s string, height, size float64) float64 {
	return height / float64(strings.Count(Normalize(s), "\n")+1) / size
}

// Truncate shortens a line that is wider than width, with an ellipsis. It is
// empty if not even the ellipsis fits.
func Truncate(m Measurer, s string, f font.Font, width float64) string {
	if m.LineWidth(s, f) <= width {
		return s
	}
	runes := []rune(s)
	for i := len(runes); i >= 0; i-- {
		if short := string(runes[:i]) + "..."; m.LineWidth(short, f) <= width {
			return short
		}
	}
	return ""
}

// Line is a line as it is drawn, and where it is in the text. Spaces dropped
// at the end of a wrapped line are not part of it.
type Line struct {
	Text       string `json:"text"`
	Start, End int
}

// units is the length of s in UTF-16 units.
func units(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// Wrap breaks lines wider than width.
func Wrap(m Measurer, s string, f font.Font, width float64) string {
	lines := WrapLines(m, s, f, width)
	texts := make([]string, len(lines))
	for i, l := range lines {
		texts[i] = l.Text
	}
	return strings.Join(texts, "\n")
}

// WrapLines is Wrap for callers that need to know where the lines come from.
func WrapLines(m Measurer, s string, f font.Font, width float64) []Line {
	anyWidth := math.IsNaN(width) || math.IsInf(width, 0) || width < 0
	w := wrapper{Measurer: m, font: f, width: width, chars: map[string]float64{}}
	start := 0
	for hard := range strings.SplitSeq(s, "\n") {
		length := units(hard)
		if anyWidth || w.measure(hard) <= width {
			w.lines = append(w.lines, Line{hard, start, start + length})
		} else {
			w.line(hard, start)
		}
		start += length + 1
	}
	return w.lines
}

type wrapper struct {
	Measurer
	font  font.Font
	width float64
	chars map[string]float64
	lines []Line
}

func (w *wrapper) measure(s string) float64 { return w.LineWidth(s, w.font) }

func (w *wrapper) char(c string) float64 {
	v, ok := w.chars[c]
	if !ok {
		v = w.measure(c)
		w.chars[c] = v
	}
	return v
}

func (w *wrapper) line(s string, start int) {
	at := start
	current, currentWidth := Line{Start: start, End: start}, 0.0
	for _, token := range tokens(s) {
		length := units(token)
		next := Line{token, at, at + length}
		at = next.End
		space, single := strings.ContainsFunc(token, isSpace), length == 1

		if current.Text != "" {
			joined := current.Text + token
			joinedWidth := currentWidth
			if single {
				joinedWidth += w.char(token)
			}
			// a single letter kerns with its neighbors, so measure the whole
			// line before breaking there
			if !single || !space && joinedWidth > w.width {
				joinedWidth = w.measure(joined)
			}
			if space || joinedWidth <= w.width {
				current.Text, current.End, currentWidth = joined, next.End, joinedWidth
				continue
			}
			w.lines = append(w.lines, trimEnd(current))
		}
		// the token starts a line
		current, currentWidth = next, w.tokenWidth(token, single)
		if !space && currentWidth > w.width {
			parts := w.word(next)
			last := len(parts) - 1
			w.lines = append(w.lines, parts[:last]...)
			current, currentWidth = parts[last], w.measure(parts[last].Text)
		}
	}
	if current.Text != "" {
		w.lines = append(w.lines, w.trimLast(current))
	}
}

func (w *wrapper) tokenWidth(token string, single bool) float64 {
	if single {
		return w.char(token)
	}
	return w.measure(token)
}

// word breaks a word that doesn't fit on a line of its own. It returns at
// least one line.
func (w *wrapper) word(word Line) []Line {
	if hasEmoji(word.Text) {
		return []Line{word}
	}
	var lines []Line
	current, currentWidth := Line{Start: word.Start, End: word.Start}, 0.0
	for _, r := range word.Text {
		c := string(r)
		charWidth := w.char(c)
		joinedWidth := currentWidth + charWidth
		if current.Text != "" && joinedWidth > w.width {
			joinedWidth = w.measure(current.Text + c)
		}
		end := current.End + utf16.RuneLen(r)
		if joinedWidth <= w.width {
			current.Text, current.End, currentWidth = current.Text+c, end, joinedWidth
			continue
		}
		if current.Text != "" {
			lines = append(lines, current)
		}
		current, currentWidth = Line{c, current.End, end}, charWidth
	}
	return append(lines, current)
}

// trimEnd drops the spaces a line was wrapped at.
func trimEnd(l Line) Line {
	trimmed := strings.TrimRightFunc(l.Text, isSpace)
	l.End -= units(l.Text) - units(trimmed)
	l.Text = trimmed
	return l
}

// trimLast drops the spaces at the end of the last line that don't fit.
func (w *wrapper) trimLast(l Line) Line {
	if w.measure(l.Text) <= w.width {
		return l
	}
	kept := strings.TrimRightFunc(l.Text, isSpace)
	if kept == "" {
		kept = string([]rune(l.Text)[:1])
	}
	width := w.measure(kept)
	for _, r := range l.Text[len(kept):] {
		if width += w.char(string(r)); width > w.width {
			break
		}
		kept += string(r)
	}
	l.End -= units(l.Text) - units(kept)
	l.Text = kept
	return l
}

func isLTRLetter(r rune) bool {
	return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' ||
		r >= 0xc0 && r <= 0x2b8 && r != 0xd7 && r != 0xf7 ||
		r >= 0x300 && r <= 0x590 || r >= 0x800 && r <= 0x1fff || r >= 0x2c00 && r <= 0xfb1c ||
		r >= 0xfdfe && r <= 0xfe6f || r >= 0xfefd && r <= 0xffff
}

func isRTLLetter(r rune) bool {
	return r >= 0x591 && r <= 0x7ff || r >= 0xfb1d && r <= 0xfdfd || r >= 0xfe70 && r <= 0xfefc
}

// IsRTL reports whether text is written from right to left, which its first
// letter decides.
func IsRTL(s string) bool {
	for _, r := range s {
		if isLTRLetter(r) || r > 0xffff {
			return false // characters above U+FFFF count as left to right
		}
		if isRTLLetter(r) {
			return true
		}
	}
	return false
}
