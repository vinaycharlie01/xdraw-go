package snap_test

import (
	"slices"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/snap"
)

func shape(id string, t element.Type, x, y, w, h float64, groups ...string) *element.Element {
	return &element.Element{ID: id, Type: t, X: x, Y: y, Width: w, Height: h, GroupIDs: groups}
}

func rect(id string, x, y, w, h float64, groups ...string) *element.Element {
	return shape(id, element.Rect, x, y, w, h, groups...)
}

func aligned(points ...geom.Point) snap.Line { return snap.Line{Kind: snap.Aligned, Points: points} }

func spaced(axis int, from, to geom.Point) snap.Line {
	return snap.Line{Kind: snap.Spaced, Axis: axis, Points: []geom.Point{from, to}}
}

func same(a, b []snap.Line) bool { return slices.EqualFunc(a, b, snap.Line.Equal) }

func TestMove(t *testing.T) {
	one := []*element.Element{rect("a", 0, 0, 100, 80)}
	row := []*element.Element{rect("a", 0, 0, 100, 80), rect("b", 200, 0, 100, 80)}
	column := []*element.Element{rect("a", 0, 0, 100, 80), rect("b", 0, 200, 100, 80)}
	label := rect("t", 10, 10, 20, 20)
	label.Type = element.Text
	inside := "a"
	label.ContainerID = &inside
	labelled := rect("a", 0, 0, 100, 80)
	labelled.BoundElements = []element.BoundElement{{ID: "t", Type: element.Text}}
	for _, tt := range []struct {
		name     string
		to       []*element.Element
		moved    []*element.Element
		by, want geom.Vector
		lines    []snap.Line
	}{
		{"nothing to snap to", nil, []*element.Element{rect("m", 0, 0, 60, 40)}, geom.Vector{3, 3}, geom.Vector{3, 3}, nil},
		{"nothing moved", one, nil, geom.Vector{3, 3}, geom.Vector{3, 3}, nil},
		{"too far", one, []*element.Element{rect("m", 500, 500, 60, 40)}, geom.Vector{9, 9}, geom.Vector{9, 9}, nil},
		{
			"to the left edge", one, []*element.Element{rect("m", 0, 500, 60, 40)}, geom.Vector{5, 9}, geom.Vector{0, 9},
			[]snap.Line{aligned(geom.Point{0, 0}, geom.Point{0, 80}, geom.Point{0, 509}, geom.Point{0, 549})},
		},
		{
			"to the middle", one, []*element.Element{rect("m", 500, 0, 60, 40)}, geom.Vector{9, 22}, geom.Vector{9, 20},
			[]snap.Line{aligned(geom.Point{50, 40}, geom.Point{539, 40})},
		},
		{
			"between two", row, []*element.Element{rect("m", 600, 0, 40, 9)}, geom.Vector{-466, 15}, geom.Vector{-470, 15},
			[]snap.Line{spaced(0, geom.Point{100, 19.5}, geom.Point{130, 19.5}), spaced(0, geom.Point{170, 19.5}, geom.Point{200, 19.5})},
		},
		{
			"right of two", row, []*element.Element{rect("m", 600, 0, 40, 9)}, geom.Vector{-197, 15}, geom.Vector{-200, 15},
			[]snap.Line{spaced(0, geom.Point{100, 19.5}, geom.Point{200, 19.5}), spaced(0, geom.Point{300, 19.5}, geom.Point{400, 19.5})},
		},
		{
			"left of two", row, []*element.Element{rect("m", 600, 0, 40, 9)}, geom.Vector{-737, 15}, geom.Vector{-740, 15},
			[]snap.Line{spaced(0, geom.Point{100, 19.5}, geom.Point{200, 19.5}), spaced(0, geom.Point{-100, 19.5}, geom.Point{0, 19.5})},
		},
		{
			"between two, down", column, []*element.Element{rect("m", 0, 600, 9, 40)}, geom.Vector{15, -477}, geom.Vector{15, -480},
			[]snap.Line{spaced(1, geom.Point{19.5, 80}, geom.Point{19.5, 120}), spaced(1, geom.Point{19.5, 160}, geom.Point{19.5, 200})},
		},
		{
			"below two", column, []*element.Element{rect("m", 0, 600, 9, 40)}, geom.Vector{15, -197}, geom.Vector{15, -200},
			[]snap.Line{spaced(1, geom.Point{19.5, 80}, geom.Point{19.5, 200}), spaced(1, geom.Point{19.5, 280}, geom.Point{19.5, 400})},
		},
		{
			"above two", column, []*element.Element{rect("m", 0, 600, 9, 40)}, geom.Vector{15, -757}, geom.Vector{15, -760},
			[]snap.Line{spaced(1, geom.Point{19.5, 80}, geom.Point{19.5, 200}), spaced(1, geom.Point{19.5, -120}, geom.Point{19.5, 0})},
		},
		{"not beside the gap", row, []*element.Element{rect("m", 600, 200, 40, 9)}, geom.Vector{-466, 15}, geom.Vector{-466, 15}, nil},
		{
			"a group is one", []*element.Element{rect("a", 0, 0, 100, 80, "g"), rect("b", 130, 0, 70, 80, "g")},
			[]*element.Element{rect("m", 500, 500, 9, 40)}, geom.Vector{-363, 0}, geom.Vector{-363, 0}, nil,
		},
		{
			"a label is part of its shape", []*element.Element{labelled, label}, []*element.Element{rect("m", 500, 500, 9, 40)},
			geom.Vector{-493, 0}, geom.Vector{-500, 0}, []snap.Line{aligned(geom.Point{0, 0}, geom.Point{0, 80}, geom.Point{0, 500}, geom.Point{0, 540})},
		},
		{
			"an ellipse has no corners", []*element.Element{shape("a", element.Ellipse, 0, 0, 100, 80)}, []*element.Element{rect("m", 500, 500, 9, 40)},
			geom.Vector{-493, 0}, geom.Vector{-500, 0}, []snap.Line{aligned(geom.Point{0, 40}, geom.Point{0, 500}, geom.Point{0, 540})},
		},
		{
			"several are one", one, []*element.Element{rect("m", 0, 500, 9, 40), rect("n", 51, 500, 9, 40)}, geom.Vector{22, 9}, geom.Vector{20, 9},
			[]snap.Line{aligned(geom.Point{50, 40}, geom.Point{50, 529})},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			by, lines := snap.NewReferences(element.NewMap(tt.to), tt.to).Move(tt.moved, tt.by, snap.Distance)
			if by != tt.want {
				t.Errorf("moved by %v, want %v", by, tt.want)
			}
			if !same(lines, tt.lines) {
				t.Errorf("lines %v, want %v", lines, tt.lines)
			}
		})
	}
}

func TestPullAndLines(t *testing.T) {
	to := []*element.Element{rect("a", 0, 0, 100, 80)}
	refs := snap.NewReferences(element.NewMap(to), to)
	for _, tt := range []struct {
		name   string
		point  geom.Point
		within float64
		want   geom.Vector
	}{
		{"both ways", geom.Point{103, 84}, 8, geom.Vector{-3, -4}},
		{"as far as it goes", geom.Point{108, 88}, 8, geom.Vector{-8, -8}},
		{"too far", geom.Point{108.1, 88.1}, 8, geom.Vector{}},
		{"zoomed in", geom.Point{104, 84.1}, 4, geom.Vector{-4, 0}},
		{"to the closest", geom.Point{97, 43}, 60, geom.Vector{3, -3}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := refs.Pull([]geom.Point{tt.point}, tt.within); !near(got, tt.want) {
				t.Errorf("%v, want %v", got, tt.want)
			}
		})
	}
	want := []snap.Line{aligned(geom.Point{100, 0}, geom.Point{100, 80}, geom.Point{100, 200}, geom.Point{100, 260})}
	if got := refs.Lines(element.Bounds{100, 200, 170, 260}); !same(got, want) {
		t.Errorf("lines %v, want %v", got, want)
	}
	if got := refs.Lines(element.Bounds{101, 200, 170, 260}); len(got) > 0 {
		t.Errorf("lines %v beside it, want none", got)
	}
}

func near(a, b geom.Vector) bool { return geom.Point(a).Equal(geom.Point(b), 1e-9) }

func TestPointer(t *testing.T) {
	to := []*element.Element{rect("a", 0, 0, 100, 80, "g"), rect("b", 300, 300, 10, 10, "g")}
	spots := snap.Spots(element.NewMap(to), to)
	pointing := func(from, to geom.Point) snap.Line {
		return snap.Line{Kind: snap.Pointing, Points: []geom.Point{from, to}}
	}
	for _, tt := range []struct {
		name  string
		at    geom.Point
		want  geom.Vector
		lines []snap.Line
	}{
		{"nowhere", geom.Point{150, 150}, geom.Vector{}, nil},
		{"below an edge", geom.Point{103, 150}, geom.Vector{-3, 0}, []snap.Line{
			pointing(geom.Point{100, 0}, geom.Point{100, 150}), pointing(geom.Point{100, 80}, geom.Point{100, 150}),
		}},
		{"beside the middle of one of a group", geom.Point{150, 38}, geom.Vector{0, 2}, []snap.Line{pointing(geom.Point{50, 40}, geom.Point{150, 40})}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, lines := snap.Pointer(tt.at, spots, snap.Distance)
			if got != tt.want || !same(lines, tt.lines) {
				t.Errorf("%v %v, want %v %v", got, lines, tt.want, tt.lines)
			}
		})
	}
}
