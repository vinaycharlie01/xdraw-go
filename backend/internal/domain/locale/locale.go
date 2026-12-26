// Package locale holds the texts of the user interface.
package locale

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed en.json
var english []byte

// Texts are the texts of one language.
type Texts struct{ byPath map[string]string }

// English returns the texts all others fall back to.
func English() (Texts, error) { return Parse(english) }

// Parse reads a file of texts, which are strings in nested objects.
func Parse(data []byte) (Texts, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return Texts{}, err
	}
	t := Texts{byPath: map[string]string{}}
	t.add("", root)
	return t, nil
}

func (t Texts) add(prefix string, object map[string]any) {
	for name, value := range object {
		switch v := value.(type) {
		case string:
			t.byPath[prefix+name] = v
		case map[string]any:
			t.add(prefix+name+".", v)
		}
	}
}

// Text returns the text at a path such as "toolBar.hand", or "" if there is
// none. The pairs are the names and values of its {{placeholders}}.
func (t Texts) Text(path string, pairs ...string) string {
	text := t.byPath[path]
	for i := 0; i+1 < len(pairs); i += 2 {
		text = strings.Replace(text, "{{"+pairs[i]+"}}", pairs[i+1], 1)
	}
	return text
}
