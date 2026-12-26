package drawing

import (
	"bytes"
	"encoding/json"
)

// fields are the properties of an object as they are in the file. A property
// of another type than the one asked for counts as missing.
type fields map[string]json.RawMessage

// into decodes a property and reports whether it is there, null included for
// types that have a null.
func (f fields) into(name string, v any) bool {
	raw, ok := f[name]
	return ok && json.Unmarshal(raw, v) == nil
}

func (f fields) null(name string) bool {
	raw, ok := f[name]
	return !ok || bytes.Equal(raw, []byte("null"))
}

func (f fields) number(name string) (x float64, ok bool) {
	return x, !f.null(name) && f.into(name, &x)
}

func (f fields) text(name string) (s string, ok bool) {
	return s, !f.null(name) && f.into(name, &s)
}

// numberOr is the number, or fallback when it is missing.
func (f fields) numberOr(name string, fallback float64) float64 {
	if x, ok := f.number(name); ok {
		return x
	}
	return fallback
}

// nonzeroOr is numberOr, with fallback for 0 too.
func (f fields) nonzeroOr(name string, fallback float64) float64 {
	if x, _ := f.number(name); x != 0 {
		return x
	}
	return fallback
}

// textOr is the text, or fallback when it is missing or empty.
func (f fields) textOr(name, fallback string) string {
	if s, _ := f.text(name); s != "" {
		return s
	}
	return fallback
}

func (f fields) yes(name string) bool {
	var b bool
	return f.into(name, &b) && b
}

// optional is a pointer to the property, or nil when it is missing.
func optional[T any](f fields, name string) *T {
	var v *T
	if !f.into(name, &v) {
		return nil
	}
	return v
}
