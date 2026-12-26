package locale_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/locale"
)

func TestText(t *testing.T) {
	texts, err := locale.Parse([]byte(`{"a": {"b": "deep", "keys": "{{one}} and {{two}}, {{one}}"}, "top": "level", "n": 1}`))
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		path  string
		pairs []string
		want  string
	}{
		"nested":                       {"a.b", nil, "deep"},
		"not nested":                   {"top", nil, "level"},
		"unknown":                      {"a.c", nil, ""},
		"an object":                    {"a", nil, ""},
		"not a text":                   {"n", nil, ""},
		"without values":               {"a.keys", nil, "{{one}} and {{two}}, {{one}}"},
		"replaces a placeholder once":  {"a.keys", []string{"one", "1", "two", "2"}, "1 and 2, {{one}}"},
		"ignores a name without value": {"a.keys", []string{"one"}, "{{one}} and {{two}}, {{one}}"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := texts.Text(tt.path, tt.pairs...); got != tt.want {
				t.Errorf("Text(%q, %q) = %q, want %q", tt.path, tt.pairs, got, tt.want)
			}
		})
	}
}

func TestParseRejects(t *testing.T) {
	for name, data := range map[string]string{"nothing": "", "a list": "[]", "half a file": `{"a": `} {
		t.Run(name, func(t *testing.T) {
			if _, err := locale.Parse([]byte(data)); err == nil {
				t.Error("no error")
			}
		})
	}
}
