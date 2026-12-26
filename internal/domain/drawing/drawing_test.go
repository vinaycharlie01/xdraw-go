package drawing

import (
	"errors"
	"testing"
)

func TestReadRejects(t *testing.T) {
	for _, data := range []string{"", "<svg/>", "[]", "{}", `{"type":"xdrawlib"}`} {
		if _, err := Read([]byte(data), nil); !errors.Is(err, ErrNotDrawing) {
			t.Errorf("%q: error %v, want ErrNotDrawing", data, err)
		}
	}
}

func TestReadAccepts(t *testing.T) {
	for _, typ := range []string{"xdraw", "excalidraw"} {
		if _, err := Read([]byte(`{"type":"`+typ+`","elements":[]}`), nil); err != nil {
			t.Errorf("type %q: %v", typ, err)
		}
	}
}

func TestReadRepairs(t *testing.T) {
	const box = `"type":"rectangle","width":10,"height":10`
	for name, c := range map[string]struct {
		elements string
		want     []string
	}{
		"ids that are missing or taken": {`[{` + box + `},{"id":"a",` + box + `},{"id":"a",` + box + `}]`, []string{"new", "a", "new"}},
		"deleted":                       {`[{"id":"a","isDeleted":true,` + box + `}]`, nil},
		"too small to see":              {`[{"id":"a","type":"rectangle","width":0,"height":0}]`, nil},
		"not elements":                  {`[1,null,"x",{"id":"a","type":"selection"},{"id":"b",` + box + `}]`, []string{"b"}},
	} {
		t.Run(name, func(t *testing.T) {
			d, err := Read([]byte(`{"type":"xdraw","elements":`+c.elements+`}`), func() string { return "new" })
			if err != nil {
				t.Fatal(err)
			}
			if d.Background != DefaultBackground {
				t.Errorf("background %q", d.Background)
			}
			if len(d.Elements) != len(c.want) {
				t.Fatalf("%d elements, want %d", len(d.Elements), len(c.want))
			}
			for i, e := range d.Elements {
				if e.ID != c.want[i] {
					t.Errorf("element %d is %q, want %q", i, e.ID, c.want[i])
				}
			}
		})
	}
}
