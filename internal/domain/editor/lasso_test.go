package editor_test

import (
	"slices"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/tool"
)

func typesOf(els []*element.Element) []string {
	out := make([]string, len(els))
	for i, el := range els {
		out[i] = string(el.Type)
	}
	return out
}

func TestLasso(t *testing.T) {
	rect := []string{"key r", "choose color-top-pick-#ffc9c9", "drag 300,200 350,230 400,260", "key Escape"}
	two := slices.Concat(rect, []string{"key r", "drag 500,200 550,230 600,260", "key Escape"})
	tests := []struct {
		name  string
		start []string
		steps []string
		want  []string
		tool  tool.Type
	}{
		{name: "around one", start: two, steps: []string{"click selection", "drag 250,150 450,150 450,300 250,300 250,150"}, want: []string{"rectangle"}},
		{name: "around two", start: two, steps: []string{"click selection", "drag 250,150 650,150 650,300 250,300 250,150"}, want: []string{"rectangle", "rectangle"}},
		{name: "half of one", start: two, steps: []string{"choose boxSelection-overlap", "click selection", "drag 250,150 350,150 350,300 250,300 250,150"}, want: []string{"rectangle"}},
		{name: "half of one contained", start: two, steps: []string{"click selection", "drag 250,150 350,150 350,300 250,300 250,150"}},
		{name: "with a hole", start: two, steps: []string{"click selection", "drag 250,150 450,150 450,300 350,300 350,220 380,220 380,240 350,240 350,300 250,300 250,150"}},
		{name: "a click without a drag", start: two, steps: []string{"click selection", "tap 250,150"}},
		{name: "with shift", start: two, steps: []string{"click selection", "drag 250,150 450,150 450,300 250,300 250,150", "shift+drag 450,150 650,150 650,300 450,300 450,150"}, want: []string{"rectangle", "rectangle"}},
		{name: "over a group", start: slices.Concat(two, []string{"ctrl a", "ctrl g", "key Escape"}), steps: []string{"choose boxSelection-overlap", "click selection", "drag 250,150 450,150 450,300 250,300 250,150"}, want: []string{"rectangle", "rectangle"}},
		{name: "over a group contained", start: slices.Concat(two, []string{"ctrl a", "ctrl g", "key Escape"}), steps: []string{"click selection", "drag 250,150 450,150 450,300 250,300 250,150"}},
		{name: "over a frame", start: []string{"key f", "drag 280,170 400,250 420,290", "key r", "drag 300,200 350,230 400,260", "key Escape", "click selection", "drag 250,150 500,150 500,350 250,350 250,150"}, want: []string{"frame"}},
		{name: "over an arrow", start: []string{"key a", "tap 300,200", "tap 500,260", "key Escape", "choose boxSelection-overlap", "click selection", "drag 250,150 400,150 400,300 250,300 250,150"}, want: []string{"arrow"}},
		{name: "over a label", start: []string{"key r", "drag 300,200 350,230 500,320", "key Enter", "type hello", "key Escape", "click selection", "drag 330,230 430,230 430,280 330,280 330,230"}},
		{name: "over a label overlapping", start: []string{"key r", "drag 300,200 350,230 500,320", "key Enter", "type hello", "key Escape", "choose boxSelection-overlap", "click selection", "drag 330,230 430,230 430,280 330,280 330,230"}, want: []string{"rectangle"}},
		{name: "at zoom 2", start: rect, steps: []string{"ctrl =", "click selection", "drag 250,150 450,150 450,300 250,300 250,150"}, want: []string{"rectangle"}},
		{name: "escape leaves lasso", start: nil, steps: []string{"click selection", "key Escape"}, tool: tool.Selection},
	}
	m := measurer(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e, h := newEditor(m), hand{}
			for _, step := range slices.Concat(test.start, test.steps) {
				play(t, e, step, &h)
			}
			got := typesOf(e.Selection())
			if !slices.Equal(got, test.want) {
				t.Errorf("selected %v, want %v", got, test.want)
			}
			if test.tool != "" && e.Tools().Active.Type != test.tool {
				t.Errorf("tool %q, want %q", e.Tools().Active.Type, test.tool)
			}
		})
	}
}
