package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/diagram"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/mermaid"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	drawingSuffix = ".xdraw"
	otherSuffix   = ".excalidraw"
	vectorSuffix  = ".svg"
	pixelSuffix   = ".png"

	// openDrawings is how many drawings keep their steps to undo.
	openDrawings = 16
	// mostElements is how many a drawing can have to be added to.
	mostElements = 5000
	nextTo       = 60 // pixels between elements without a place
	longestName  = 200
	screenWidth  = 1280 // of the window that a drawing is to fit in at first
	screenHeight = 800
)

// Drawings implements port.Drawings on a folder of files.
type Drawings struct {
	files    port.Blobs
	exporter port.Exporter
	source   editor.Source
	measurer text.Measurer

	mu    sync.Mutex
	open  map[string]*openDrawing
	clock int // of when drawings were used
}

// openDrawing is a drawing with its steps to undo.
type openDrawing struct {
	editor *editor.Editor
	saved  []byte // the file, to see whether someone else changed it
	used   int
}

var _ port.Drawings = (*Drawings)(nil)

// NewDrawings returns the use cases for the drawings in files.
func NewDrawings(files port.Blobs, exporter port.Exporter, source editor.Source, m text.Measurer) *Drawings {
	return &Drawings{files: files, exporter: exporter, source: source, measurer: m, open: map[string]*openDrawing{}}
}

// Create makes an empty drawing.
func (s *Drawings) Create(ctx context.Context, name, background string) (port.Drawing, error) {
	name, err := fileName(name, drawingSuffix)
	if err != nil {
		return port.Drawing{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.unused(ctx, name); err != nil {
		return port.Drawing{}, err
	}
	e := s.empty()
	if background != "" {
		fill, _, err := diagram.Paint(background)
		if err != nil {
			return port.Drawing{}, err
		}
		if !color.IsOpaque(fill) {
			return port.Drawing{}, fmt.Errorf("the background can't be see-through, as %q is", background)
		}
		e.SetBackground(fill)
	}
	return s.save(ctx, name, e)
}

// Open reads a drawing.
func (s *Drawings) Open(ctx context.Context, name string) (port.Drawing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !strings.EqualFold(path.Ext(name), otherSuffix) {
		name, err := fileName(name, drawingSuffix)
		if err != nil {
			return port.Drawing{}, err
		}
		e, err := s.load(ctx, name)
		if err != nil {
			return port.Drawing{}, err
		}
		return describe(name, e), nil
	}
	from, err := fileName(name, path.Ext(name))
	if err != nil {
		return port.Drawing{}, err
	}
	data, err := s.read(ctx, from)
	if err != nil {
		return port.Drawing{}, err
	}
	e := s.empty()
	if err := e.Load(data); err != nil {
		return port.Drawing{}, fmt.Errorf("%q can't be read: %w", from, err)
	}
	to := strings.TrimSuffix(from, path.Ext(from)) + drawingSuffix
	if err := s.unused(ctx, to); err != nil {
		return port.Drawing{}, fmt.Errorf("%q would be copied to an %s file, but %w", from, drawingSuffix, err)
	}
	d, err := s.save(ctx, to, e)
	d.Warnings = append(d.Warnings, fmt.Sprintf("%q stays as it is; changes go to the copy %q", from, to))
	return d, err
}

// Add adds elements.
func (s *Drawings) Add(ctx context.Context, name string, elements []port.NewElement) (port.Drawing, error) {
	return s.edit(ctx, name, func(e *editor.Editor) ([]string, error) {
		if len(e.Elements())+len(elements) > mostElements {
			return nil, fmt.Errorf("a drawing can have at most %d elements", mostElements)
		}
		next := diagram.Below(e.Elements())
		ids := make([]string, 0, len(elements))
		for i, d := range elements {
			if err := s.complete(e, &d, &next); err != nil {
				return nil, fmt.Errorf("element %d: %w", i+1, err)
			}
			id, err := e.Put(d.Draft)
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", i+1, err)
			}
			ids = append(ids, id)
		}
		return ids, nil
	})
}

// complete fills in the size, the place and the ids of what is attached.
func (s *Drawings) complete(e *editor.Editor, d *port.NewElement, next *geom.Point) error {
	for _, ref := range []*string{&d.From, &d.To} {
		if *ref == "" {
			continue
		}
		id, err := diagram.Find(e.Elements(), *ref)
		if err != nil {
			return err
		}
		*ref = id
	}
	if err := paint(&d.Look, d.Type, d.Color); err != nil {
		return err
	}
	switch d.Type {
	case element.Rect, element.Diamond, element.Ellipse:
		w, h := diagram.ShapeSize(s.measurer, d.Type, d.Text)
		d.Width, d.Height = orElse(d.Width, w), orElse(d.Height, h)
	case element.StickyNote:
		d.Width, d.Height = orElse(d.Width, editor.StickySize), orElse(d.Height, editor.StickySize)
	case element.Line:
		if d.Round == nil {
			d.Round = new(false) // the corners are where they were asked for
		}
		return nil
	case element.Arrow:
		return nil
	default:
	}
	if !d.Placed {
		d.At = *next
		width := d.Width
		if d.Type == element.Text && width == 0 {
			width, _ = diagram.ShapeSize(s.measurer, element.Rect, d.Text)
		}
		next[0] += width + nextTo
	}
	return nil
}

// paint gives a look the color that is meant for an element as a whole.
func paint(l *editor.Look, t element.Type, name string) error {
	if name == "" {
		return nil
	}
	fill, stroke, err := diagram.Paint(name)
	if err != nil {
		return err
	}
	set := func(to **string, c string) {
		if *to == nil {
			*to = &c
		}
	}
	switch t {
	case element.Text:
		set(&l.TextColor, stroke)
	case element.Rect, element.Diamond, element.Ellipse:
		if fill != stroke { // a word; else the outline stays, to be seen
			set(&l.Stroke, stroke)
		}
		fallthrough
	case element.StickyNote:
		set(&l.Background, fill)
		set(&l.TextColor, diagram.Letters(fill))
	default:
		set(&l.Stroke, stroke)
	}
	return nil
}

func orElse(x, other float64) float64 {
	if x == 0 {
		return other
	}
	return x
}

// Update changes elements.
func (s *Drawings) Update(ctx context.Context, name string, changes []port.ElementChange) (port.Drawing, error) {
	return s.edit(ctx, name, func(e *editor.Editor) ([]string, error) {
		// all are looked up first, as a change can be to their text
		refs := make([]string, len(changes))
		for i, c := range changes {
			refs[i] = c.Element
		}
		ids, err := locate(e, refs)
		if err != nil {
			return nil, err
		}
		m := element.NewMap(e.Elements())
		for i, c := range changes {
			if err := paint(&c.Look, m[ids[i]].Type, c.Color); err != nil {
				return nil, fmt.Errorf("%q: %w", c.Element, err)
			}
			if err := e.Alter(ids[i], c.Change); err != nil {
				return nil, fmt.Errorf("%q: %w", c.Element, err)
			}
		}
		return nil, nil
	})
}

// Delete removes elements.
func (s *Drawings) Delete(ctx context.Context, name string, elements []string) (port.Drawing, error) {
	return s.edit(ctx, name, func(e *editor.Editor) ([]string, error) {
		ids, err := locate(e, elements)
		if err != nil {
			return nil, err
		}
		return nil, e.Delete(ids...)
	})
}

// Organize groups, copies or reorders elements.
func (s *Drawings) Organize(ctx context.Context, name string, elements []string, o port.Organizing) (port.Drawing, error) {
	return s.edit(ctx, name, func(e *editor.Editor) ([]string, error) {
		ids, err := locate(e, elements)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if e.Element(id).Locked {
				return nil, fmt.Errorf("%q is locked; it has to be unlocked in the app first", id)
			}
		}
		e.Select(ids...)
		switch o.Action {
		case port.ActionGroup:
			if len(e.Selection()) < 2 {
				return nil, errors.New("a group needs at least two elements")
			}
			e.Group()
		case port.ActionUngroup:
			e.Ungroup()
		case port.ActionDuplicate:
			e.CopyTo(o.By)
			var copies []string
			for _, el := range e.Selection() {
				copies = append(copies, el.ID)
			}
			return copies, nil
		case port.ActionToFront:
			e.Reorder(editor.ToFront)
		case port.ActionForward:
			e.Reorder(editor.Forward)
		case port.ActionBackward:
			e.Reorder(editor.Backward)
		case port.ActionToBack:
			e.Reorder(editor.ToBack)
		default:
			return nil, fmt.Errorf("unknown action %q", o.Action)
		}
		return nil, nil
	})
}

func locate(e *editor.Editor, refs []string) ([]string, error) {
	if len(refs) == 0 {
		return nil, errors.New("say which elements, by their ids or the texts on them")
	}
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		id, err := diagram.Find(e.Elements(), ref)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// Undo takes back the last change that was made since the program started.
func (s *Drawings) Undo(ctx context.Context, name string) (port.Drawing, error) {
	return s.travel(ctx, name, (*editor.Editor).CanUndo, (*editor.Editor).Undo,
		"there is nothing to undo; changes from before this server started, or from before someone else changed the file, can't be undone")
}

// Redo makes a change again that was undone.
func (s *Drawings) Redo(ctx context.Context, name string) (port.Drawing, error) {
	return s.travel(ctx, name, (*editor.Editor).CanRedo, (*editor.Editor).Redo, "there is nothing to redo")
}

func (s *Drawings) travel(ctx context.Context, name string, can func(*editor.Editor) bool, travel func(*editor.Editor), cannot string) (port.Drawing, error) {
	name, err := fileName(name, drawingSuffix)
	if err != nil {
		return port.Drawing{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.load(ctx, name)
	if err != nil {
		return port.Drawing{}, err
	}
	if !can(e) {
		return port.Drawing{}, errors.New(cannot)
	}
	travel(e)
	return s.save(ctx, name, e)
}

// Graph draws a graph.
func (s *Drawings) Graph(ctx context.Context, name string, g *diagram.Graph) (port.Drawing, error) {
	return s.draw(ctx, name, g)
}

// Mermaid draws a diagram that is written in Mermaid.
func (s *Drawings) Mermaid(ctx context.Context, name, source string) (port.Drawing, error) {
	d, warnings, err := mermaid.Parse(source)
	if err != nil {
		return port.Drawing{}, err
	}
	out, err := s.draw(ctx, name, d)
	out.Warnings = append(out.Warnings, warnings...)
	return out, err
}

func (s *Drawings) draw(ctx context.Context, name string, d mermaid.Diagram) (port.Drawing, error) {
	drafts, err := d.Layout(s.measurer)
	if err != nil {
		return port.Drawing{}, err
	}
	return s.change(ctx, name, true, func(e *editor.Editor) ([]string, error) {
		if len(e.Elements())+len(drafts) > mostElements {
			return nil, fmt.Errorf("a drawing can have at most %d elements", mostElements)
		}
		by := geom.Vector(diagram.Below(e.Elements()))
		if len(e.Elements()) > 0 {
			by[1] -= top(drafts)
		}
		taken, names := map[string]bool{}, map[string]string{}
		for _, el := range e.Elements() {
			taken[el.ID] = true
		}
		ids := make([]string, 0, len(drafts))
		for _, d := range drafts {
			id := d.ID
			for n := 2; taken[id]; n++ {
				id = fmt.Sprintf("%s-%d", d.ID, n)
			}
			taken[id], names[d.ID] = true, id
			d.ID, d.From, d.To = id, names[d.From], names[d.To]
			d.At = d.At.Translate(by)
			for i, p := range d.Points {
				d.Points[i] = p.Translate(by)
			}
			if _, err := e.Put(d); err != nil {
				return nil, fmt.Errorf("%q: %w", id, err)
			}
			ids = append(ids, id)
		}
		return ids, nil
	})
}

// top is the least y of drafts.
func top(drafts []editor.Draft) float64 {
	least := 0.0
	for _, d := range drafts {
		if len(d.Points) == 0 {
			least = min(least, d.At[1])
		}
	}
	return least
}

// Export writes an image.
func (s *Drawings) Export(ctx context.Context, name string, r port.ImageRequest) (string, []string, error) {
	name, err := fileName(name, drawingSuffix)
	if err != nil {
		return "", nil, err
	}
	if r.File == "" {
		r.File = strings.TrimSuffix(name, drawingSuffix)
	}
	suffix := vectorSuffix
	if r.Pixels {
		suffix = pixelSuffix
	}
	file, err := fileName(r.File, suffix)
	if err != nil {
		return "", nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !r.Replace {
		if err := s.unused(ctx, file); err != nil {
			return "", nil, fmt.Errorf("%w; it is only replaced when asked to", err)
		}
	}
	data, err := s.read(ctx, name)
	if err != nil {
		return "", nil, err
	}
	image, err := s.image(ctx, data, r)
	var warnings []string
	if incomplete, ok := errors.AsType[*port.Incomplete](err); ok {
		warnings = append(warnings, incomplete.Error())
	} else if err != nil {
		return "", nil, err
	}
	if err := s.files.Put(ctx, file, image); err != nil {
		return "", nil, fmt.Errorf("write %q: %w", file, err)
	}
	return file, warnings, nil
}

func (s *Drawings) image(ctx context.Context, data []byte, r port.ImageRequest) ([]byte, error) {
	if r.Pixels {
		return s.exporter.PNG(ctx, data, r.ExportRequest)
	}
	svg, err := s.exporter.SVG(ctx, data, r.ExportRequest)
	return []byte(svg), err
}

func (s *Drawings) edit(ctx context.Context, name string, change func(e *editor.Editor) ([]string, error)) (port.Drawing, error) {
	return s.change(ctx, name, false, change)
}

// change makes a step in a drawing, which may be a new one, and saves it.
func (s *Drawings) change(ctx context.Context, name string, orNew bool, change func(e *editor.Editor) ([]string, error)) (port.Drawing, error) {
	name, err := fileName(name, drawingSuffix)
	if err != nil {
		return port.Drawing{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.load(ctx, name)
	if orNew && errors.Is(err, port.ErrNotFound) {
		e, err = s.empty(), nil
	}
	if err != nil {
		return port.Drawing{}, err
	}
	var added []string
	err = e.Step(func() (err error) {
		added, err = change(e)
		return err
	})
	if err != nil {
		return port.Drawing{}, err
	}
	d, err := s.save(ctx, name, e)
	d.New = added
	return d, err
}

func (s *Drawings) empty() *editor.Editor {
	e := editor.New(s.source, s.measurer)
	e.Resize(screenWidth, screenHeight)
	return e
}

func (s *Drawings) read(ctx context.Context, name string) ([]byte, error) {
	data, err := s.files.Get(ctx, name)
	if errors.Is(err, port.ErrNotFound) {
		return nil, fmt.Errorf("there is no file %q in the folder: %w", name, err)
	}
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", name, err)
	}
	return data, nil
}

// load returns a drawing as it is in its file, with the steps to undo if nobody
// else changed it.
func (s *Drawings) load(ctx context.Context, name string) (*editor.Editor, error) {
	data, err := s.read(ctx, name)
	if err != nil {
		delete(s.open, name)
		return nil, err
	}
	if o := s.open[name]; o != nil && bytes.Equal(o.saved, data) {
		return o.editor, nil
	}
	e := s.empty()
	if err := e.Load(data); err != nil {
		return nil, fmt.Errorf("%q can't be read: %w", name, err)
	}
	s.keep(name, e, data)
	return e, nil
}

func (s *Drawings) save(ctx context.Context, name string, e *editor.Editor) (port.Drawing, error) {
	e.Reveal()
	data, err := e.Save()
	if err == nil {
		err = s.files.Put(ctx, name, data)
	}
	if err != nil {
		delete(s.open, name) // the file counts, not what it should have been
		return port.Drawing{}, fmt.Errorf("write %q: %w", name, err)
	}
	s.keep(name, e, data)
	return describe(name, e), nil
}

// keep remembers a drawing, and forgets the one that wasn't used the longest.
func (s *Drawings) keep(name string, e *editor.Editor, data []byte) {
	s.clock++
	s.open[name] = &openDrawing{editor: e, saved: data, used: s.clock}
	if len(s.open) <= openDrawings {
		return
	}
	oldest := name
	for other, o := range s.open {
		if o.used < s.open[oldest].used {
			oldest = other
		}
	}
	delete(s.open, oldest)
}

func (s *Drawings) unused(ctx context.Context, name string) error {
	_, err := s.files.Get(ctx, name)
	switch {
	case errors.Is(err, port.ErrNotFound):
		return nil
	case err != nil:
		return fmt.Errorf("read %q: %w", name, err)
	}
	return fmt.Errorf("the file %q already exists", name)
}

func describe(name string, e *editor.Editor) port.Drawing {
	return port.Drawing{Name: name, Items: diagram.Describe(e.Elements()), CanUndo: e.CanUndo(), CanRedo: e.CanRedo()}
}

// fileName is a name with the suffix, of a file in the folder or one in it.
func fileName(name, suffix string) (string, error) {
	name = strings.TrimSpace(name)
	if !strings.EqualFold(path.Ext(name), suffix) {
		name += suffix
	}
	bad := name == suffix || len(name) > longestName || strings.ContainsAny(name, `\:*?"<>|`) || path.IsAbs(name) || path.Clean(name) != name
	for part := range strings.SplitSeq(name, "/") {
		bad = bad || strings.HasPrefix(part, ".")
	}
	for _, r := range name {
		bad = bad || r < ' '
	}
	if bad {
		return "", fmt.Errorf("%q can't be the name of a file here; use one such as \"login flow\" or \"plans/login flow\"", name)
	}
	return name, nil
}
