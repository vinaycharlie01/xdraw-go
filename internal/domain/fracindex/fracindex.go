// Package fracindex generates order keys: strings that sort between any two
// others, so an element can move without renumbering the rest.
//
// It ports packages/fractional-indexing (CC0), which is based on
// https://observablehq.com/@dgreensp/implementing-fractional-indexing
package fracindex

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Digits is the alphabet of the keys, in ascending order.
const Digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

const (
	zero = '0' // the first digit
	last = 'z' // the last digit
)

// smallest is the integer part nothing can precede.
var smallest = "A" + strings.Repeat(Digits[:1], 26)

var (
	// ErrInvalidKey is returned for a string that is not an order key.
	ErrInvalidKey = errors.New("invalid order key")
	// ErrOrder is returned when the lower bound is not below the upper one.
	ErrOrder = errors.New("order keys out of order")
	// ErrExhausted is returned when no key is left in a direction.
	ErrExhausted = errors.New("no order keys left")
)

// midpoint returns a fraction between a and b, where "" for b means no upper
// bound. Neither may end in a zero.
func midpoint(a, b string) (string, error) {
	if b != "" && a >= b {
		return "", fmt.Errorf("%w: %q >= %q", ErrOrder, a, b)
	}
	if strings.HasSuffix(a, Digits[:1]) || strings.HasSuffix(b, Digits[:1]) {
		return "", fmt.Errorf("%w: trailing zero", ErrInvalidKey)
	}
	if b != "" {
		// Strip the common prefix, padding a with zeros.
		n := 0
		for n < len(b) && digitAt(a, n) == b[n] {
			n++
		}
		if n > 0 {
			rest, err := midpoint(a[min(n, len(a)):], b[n:])
			return b[:n] + rest, err
		}
	}
	digitA, digitB := 0, len(Digits)
	if a != "" {
		digitA = strings.IndexByte(Digits, a[0])
	}
	if b != "" {
		digitB = strings.IndexByte(Digits, b[0])
	}
	if digitB-digitA > 1 {
		return string(Digits[(digitA+digitB+1)/2]), nil
	}
	if len(b) > 1 {
		return b[:1], nil
	}
	rest, err := midpoint(a[min(1, len(a)):], "")
	return string(Digits[digitA]) + rest, err
}

func digitAt(s string, i int) byte {
	if i < len(s) {
		return s[i]
	}
	return zero
}

// split separates a key into its integer part and its fraction. The first
// letter encodes the integer part's length.
func split(key string) (integer, fraction string, err error) {
	n := 0
	if key != "" {
		switch head := key[0]; {
		case head >= 'a' && head <= 'z':
			n = int(head-'a') + 2
		case head >= 'A' && head <= 'Z':
			n = int('Z'-head) + 2
		}
	}
	if n == 0 || n > len(key) {
		return "", "", fmt.Errorf("%w: %q", ErrInvalidKey, key)
	}
	return key[:n], key[n:], nil
}

// Validate reports whether key is a well-formed order key.
func Validate(key string) error {
	_, fraction, err := split(key)
	if err != nil {
		return err
	}
	outside := func(r rune) bool { return !strings.ContainsRune(Digits, r) }
	if key == smallest || strings.ContainsFunc(key, outside) || strings.HasSuffix(fraction, Digits[:1]) {
		return fmt.Errorf("%w: %q", ErrInvalidKey, key)
	}
	return nil
}

// increment returns the next integer part, or "" after the largest.
func increment(x string) string {
	head, digits := x[0], []byte(x[1:])
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] != last {
			digits[i] = Digits[strings.IndexByte(Digits, digits[i])+1]
			return string(head) + string(digits)
		}
		digits[i] = zero
	}
	switch {
	case head == 'Z':
		return "a" + Digits[:1]
	case head == 'z':
		return ""
	case head+1 > 'a':
		digits = append(digits, zero)
	default:
		digits = digits[:len(digits)-1]
	}
	return string(head+1) + string(digits)
}

// decrement returns the previous integer part, or "" before the smallest.
func decrement(x string) string {
	head, digits := x[0], []byte(x[1:])
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] != zero {
			digits[i] = Digits[strings.IndexByte(Digits, digits[i])-1]
			return string(head) + string(digits)
		}
		digits[i] = last
	}
	switch {
	case head == 'a':
		return "Z" + string(last)
	case head == 'A':
		return ""
	case head-1 < 'Z':
		digits = append(digits, last)
	default:
		digits = digits[:len(digits)-1]
	}
	return string(head-1) + string(digits)
}

// Between returns a key that sorts after a and before b. An empty bound is
// open.
func Between(a, b string) (string, error) {
	for _, key := range [2]string{a, b} {
		if key != "" {
			if err := Validate(key); err != nil {
				return "", err
			}
		}
	}
	if a != "" && b != "" && a >= b {
		return "", fmt.Errorf("%w: %q >= %q", ErrOrder, a, b)
	}
	if a == "" && b == "" {
		return "a" + Digits[:1], nil
	}
	if a == "" {
		ib, fb, _ := split(b) // b was validated
		if ib == smallest {
			m, err := midpoint("", fb)
			return ib + m, err
		}
		if ib < b {
			return ib, nil
		}
		if k := decrement(ib); k != "" {
			return k, nil
		}
		return "", ErrExhausted
	}

	ia, fa, _ := split(a) // a was validated
	next := increment(ia)
	if b == "" {
		if next != "" {
			return next, nil
		}
		m, err := midpoint(fa, "")
		return ia + m, err
	}
	ib, fb, _ := split(b)
	if ia == ib {
		m, err := midpoint(fa, fb)
		return ia + m, err
	}
	if next == "" {
		return "", ErrExhausted
	}
	if next < b {
		return next, nil
	}
	m, err := midpoint(fa, "")
	return ia + m, err
}

// NBetween returns n ascending keys between a and b. An empty bound is open.
func NBetween(a, b string, n int) ([]string, error) {
	if n <= 0 {
		return nil, nil
	}
	c, err := Between(a, b)
	if err != nil {
		return nil, err
	}
	if n == 1 {
		return []string{c}, nil
	}
	if a == "" || b == "" {
		keys := []string{c}
		for len(keys) < n {
			if b == "" {
				c, err = Between(c, "")
			} else {
				c, err = Between("", c)
			}
			if err != nil {
				return nil, err
			}
			keys = append(keys, c)
		}
		if b != "" {
			slices.Reverse(keys)
		}
		return keys, nil
	}
	mid := n / 2
	before, err := NBetween(a, c, mid)
	if err != nil {
		return nil, err
	}
	after, err := NBetween(c, b, n-mid-1)
	if err != nil {
		return nil, err
	}
	return append(append(before, c), after...), nil
}
