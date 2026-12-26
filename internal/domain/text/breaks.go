package text

import (
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// ranges are inclusive ranges of characters, in order.
type ranges [][2]rune

func (rs ranges) has(r rune) bool {
	_, ok := slices.BinarySearchFunc(rs, r, func(span [2]rune, r rune) int {
		switch {
		case span[1] < r:
			return -1
		case span[0] > r:
			return 1
		}
		return 0
	})
	return ok
}

// isSpace is JavaScript's \s.
func isSpace(r rune) bool {
	switch {
	case r >= '\t' && r <= '\r', r == ' ', r == '\u00a0', r == '\u1680', r >= '\u2000' && r <= '\u200a',
		r == '\u2028', r == '\u2029', r == '\u202f', r == '\u205f', r == '\u3000', r == '\ufeff':
		return true
	}
	return false
}

func oneOf(set string) func(rune) bool {
	return func(r rune) bool { return strings.ContainsRune(set, r) }
}

var (
	opening = oneOf(`<([{`)
	closing = oneOf(`>)]}.,:;!?…/`)

	cjkSymbol   = oneOf("｀＇＾〃〰〆＃＆＊＋－ー／＼＝｜￤〒￢￣")
	cjkOpening  = oneOf("（［｛〈《｟｢「『【〖〔〘〚＜〝")
	cjkClosing  = oneOf("）］｝〉》｠｣」』】〗〕〙〛＞。．，、〟‥？！：；・〜〞")
	cjkCurrency = oneOf("￥￦￡￠＄")
)

func isCJK(r rune) bool { return r > 0x7f && (cjkScripts.has(r) || cjkSymbol(r)) }

// ContainsCJK reports whether there are Chinese, Japanese or Korean
// characters or punctuation in s.
func ContainsCJK(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return isCJK(r) || cjkOpening(r) || cjkClosing(r) || cjkCurrency(r)
	})
}

// canBreak reports whether a line may end between two characters.
func canBreak(a, b rune) bool {
	switch {
	case isSpace(a), isSpace(b), a == '-':
		return true
	case (isCJK(b) || cjkCurrency(b)) && !opening(a) && !cjkOpening(a):
		return true
	case isCJK(a) && b != '-' && !closing(b) && !cjkClosing(b):
		return true
	case cjkOpening(b) && !cjkOpening(a) && !opening(a):
		return true
	case cjkClosing(a) && !cjkClosing(b) && !closing(b):
		return true
	}
	return closing(a) && opening(b)
}

const (
	zeroWidthJoiner   = 0x200d
	emojiPresentation = 0xfe0f
	keycap            = 0x20e3
	firstTag          = 0xe0020
	lastTag           = 0xe007e
	cancelTag         = 0xe007f
)

func isRegional(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

// emojiLength is how many characters the emoji at the start of s takes; 0 if
// there is none.
func emojiLength(s []rune) int {
	if isFlag(s) {
		return 2
	}
	if len(s) == 0 || !pictographic.has(s[0]) {
		return 0
	}
	n := 1 + joinerLength(s[1:])
	for n+1 < len(s) && s[n] == zeroWidthJoiner {
		switch next := s[n+1:]; {
		case isFlag(next):
			n += 3
		case emoji.has(next[0]):
			n += 2 + joinerLength(next[1:])
		default:
			return n
		}
	}
	return n
}

func isFlag(s []rune) bool { return len(s) > 1 && isRegional(s[0]) && isRegional(s[1]) }

// joinerLength is the length of what changes the look of the emoji before it:
// a skin tone, a variation selector or tags.
func joinerLength(s []rune) int {
	if len(s) == 0 {
		return 0
	}
	switch {
	case s[0] >= 0x1f3fb && s[0] <= 0x1f3ff:
		return 1
	case s[0] == emojiPresentation:
		if len(s) > 1 && s[1] == keycap {
			return 2
		}
		return 1
	}
	n := 0
	for n < len(s) && s[n] >= firstTag && s[n] <= lastTag {
		n++
	}
	if n > 0 && n < len(s) && s[n] == cancelTag {
		return n + 1
	}
	return 0
}

func hasEmoji(s string) bool {
	runes := []rune(s)
	for i := range runes {
		if emojiLength(runes[i:]) > 0 {
			return true
		}
	}
	return false
}

// tokens splits a line into the parts it may be broken between.
func tokens(line string) []string {
	// composed characters, so as not to break between a letter and its accent
	runes := []rune(norm.NFC.String(line))
	var out []string
	start := 0
	flush := func(end int) {
		if end > start {
			out = append(out, string(runes[start:end]))
			start = end
		}
	}
	for i := 0; i < len(runes); {
		if n := emojiLength(runes[i:]); n > 0 {
			flush(i)
			i += n
			flush(i)
			continue
		}
		if i > start && canBreak(runes[i-1], runes[i]) {
			flush(i)
		}
		i++
	}
	flush(len(runes))
	return out
}
