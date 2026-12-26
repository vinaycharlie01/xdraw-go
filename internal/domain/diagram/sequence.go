package diagram

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/text"
)

// MaxSteps bounds the length of a sequence diagram.
const MaxSteps = 400

// StepKind tells what one row of a sequence diagram draws.
type StepKind int

// Kinds of steps.
const (
	StepUnknown StepKind = iota
	StepMessage
	StepNote
	StepBlockStart // loop, alt, opt, par, ...
	StepBlockElse  // a divider inside a block
	StepBlockEnd
)

// Step is one row of a sequence diagram.
type Step struct {
	Kind     StepKind
	From, To string // participants; a note spans From to To
	Text     string
	Dashed   bool
	Head     element.Arrowhead // of a message, "" for none
	// Side is "left", "right" or "over" and applies to notes.
	Side string
}

// Participant is a column of a sequence diagram.
type Participant struct {
	ID, Label string
	Actor     bool // drawn as an ellipse
}

// Sequence is a UML-style sequence diagram.
type Sequence struct {
	Title        string
	Participants []Participant
	Steps        []Step
}

const (
	seqHeadHeight  = 60
	seqColumnGap   = 60
	seqRow         = 60
	seqSelfWidth   = 50
	seqNotePad     = 24
	seqBlockHeader = 40
	seqBlockPad    = 30
	blockFont      = 14
)

type block struct {
	top      float64
	label    string
	lo, hi   int // columns covered
	dividers []editor.Draft
}

// sequencer draws a sequence top to bottom.
type sequencer struct {
	ruler
	s      *Sequence
	column map[string]int
	center []float64
	y      float64
	n      int // for element ids
	body   []editor.Draft
	zones  []editor.Draft
	open   []*block
}

// Layout validates the sequence and returns its elements.
func (s *Sequence) Layout(m text.Measurer) ([]editor.Draft, error) {
	if len(s.Participants) == 0 {
		return nil, errors.New("the sequence diagram has no participants")
	}
	if len(s.Participants) > MaxNodes || len(s.Steps) > MaxSteps {
		return nil, fmt.Errorf("the sequence diagram is too large: at most %d participants and %d steps", MaxNodes, MaxSteps)
	}
	q := &sequencer{ruler: ruler{m}, s: s, column: map[string]int{}}
	for i, p := range s.Participants {
		if _, dup := q.column[p.ID]; dup || p.ID == "" {
			return nil, fmt.Errorf("participant id %q is empty or used twice", p.ID)
		}
		q.column[p.ID] = i
	}
	for _, st := range s.Steps {
		if st.Kind != StepMessage && st.Kind != StepNote {
			continue
		}
		for _, id := range []string{st.From, st.To} {
			if _, ok := q.column[id]; !ok {
				return nil, fmt.Errorf("unknown participant %q", id)
			}
		}
	}
	widths := q.columns()
	q.y = seqHeadHeight + seqRow
	for _, st := range s.Steps {
		q.step(st)
	}
	for len(q.open) > 0 {
		q.closeBlock()
	}

	els := make([]editor.Draft, 0, 2*len(s.Participants)+len(q.body)+len(q.zones)+1)
	if s.Title != "" {
		w, h := q.size(s.Title, titleFont)
		mid := (q.center[0] + q.center[len(q.center)-1]) / 2
		els = append(els, textDraft("title", s.Title, titleFont, math.Round(mid-w/2), math.Round(-h-titleGap)))
	}
	// Outer blocks close last, so reverse order puts them at the back.
	slices.Reverse(q.zones)
	els = append(els, q.zones...)
	els = append(els, q.heads(widths)...)
	els = append(els, q.body...)
	return els, nil
}

// columns spaces the lifelines so every message label fits between them.
func (q *sequencer) columns() []float64 {
	n := len(q.s.Participants)
	widths := make([]float64, n)
	for i, p := range q.s.Participants {
		widths[i] = q.nodeSize(participantShape(p), participantLabel(p)).Width
	}
	q.center = make([]float64, n)
	q.center[0] = widths[0] / 2
	for i := 1; i < n; i++ {
		q.center[i] = q.center[i-1] + (widths[i-1]+widths[i])/2 + seqColumnGap
	}
	for _, st := range q.s.Steps {
		if st.Kind != StepMessage {
			continue
		}
		a, b := q.span(st)
		w, _ := q.size(st.Text, edgeFont)
		need := max(w/arrowLabelShare+1, labelMargin)
		if a == b { // the label of a self message sits right of the lifeline
			b, need = a+1, w+seqSelfWidth+labelMargin
			if b >= n {
				continue
			}
		}
		if short := need - (q.center[b] - q.center[a]); short > 0 {
			for i := b; i < n; i++ {
				q.center[i] = math.Round(q.center[i] + short)
			}
		}
	}
	return widths
}

func participantLabel(p Participant) string {
	if p.Label != "" {
		return p.Label
	}
	return p.ID
}

func participantShape(p Participant) element.Type {
	if p.Actor {
		return element.Ellipse
	}
	return element.Rect
}

func (q *sequencer) span(st Step) (lo, hi int) {
	a, b := q.column[st.From], q.column[st.To]
	return min(a, b), max(a, b)
}

func (q *sequencer) id(prefix string) string {
	q.n++
	return fmt.Sprintf("%s%d", prefix, q.n)
}

func (q *sequencer) heads(widths []float64) []editor.Draft {
	els := make([]editor.Draft, 0, 2*len(widths))
	for i, p := range q.s.Participants {
		head := shapeDraft(fmt.Sprintf("p%d", i+1), participantShape(p),
			box{X: q.center[i] - widths[i]/2, Width: widths[i], Height: seqHeadHeight},
			palette[Colors[i%len(Colors)]], participantLabel(p), nodeFont)
		line := lineDraft(fmt.Sprintf("line%d", i+1), []point{{q.center[i], seqHeadHeight}, {q.center[i], q.y}})
		line.Type, line.Stroke, line.Thickness, line.Dash = element.Line, new("#b0b0b0"), new(1.0), new(element.StrokeDashed)
		els = append(els, head, line)
	}
	return els
}

func (q *sequencer) step(st Step) {
	switch st.Kind {
	case StepMessage:
		q.cover(q.span(st))
		q.message(st)
	case StepNote:
		q.cover(q.span(st))
		q.note(st)
	case StepBlockStart:
		q.open = append(q.open, &block{top: q.y - seqBlockPad, label: st.Text, lo: len(q.center), hi: -1})
		q.y += seqBlockHeader
	case StepBlockElse:
		if len(q.open) == 0 {
			return
		}
		b := q.open[len(q.open)-1]
		b.dividers = append(b.dividers, textDraft(q.id("else"), st.Text, blockFont, 0, q.y-seqBlockPad+8))
		q.y += seqBlockHeader
	case StepBlockEnd:
		if len(q.open) > 0 {
			q.closeBlock()
		}
	case StepUnknown:
	}
}

// cover widens every open block to the given columns.
func (q *sequencer) cover(lo, hi int) {
	for _, b := range q.open {
		b.lo, b.hi = min(b.lo, lo), max(b.hi, hi)
	}
}

func (q *sequencer) message(st Step) {
	a, b := q.center[q.column[st.From]], q.center[q.column[st.To]]
	pts := []point{{a, q.y}, {b, q.y}}
	if a == b {
		const drop = 30
		pts = []point{{a, q.y}, {a + seqSelfWidth, q.y}, {a + seqSelfWidth, q.y + drop}, {a, q.y + drop}}
	}
	arrow := lineDraft(q.id("m"), pts)
	arrow.Start, arrow.End = new(element.Arrowhead("")), &st.Head
	if st.Dashed {
		arrow.Dash = new(element.StrokeDashed)
	}
	q.y += seqRow
	if a != b {
		arrow.Text, arrow.FontSize = st.Text, new(float64(edgeFont))
		q.body = append(q.body, arrow)
		return
	}
	q.body = append(q.body, arrow)
	if st.Text != "" {
		q.body = append(q.body, textDraft(q.id("t"), st.Text, edgeFont, a+seqSelfWidth+10, pts[0].Y+5))
	}
	q.y += pts[2].Y - pts[0].Y
}

func (q *sequencer) note(st Step) {
	lo, hi := q.span(st)
	label := q.wrap(st.Text, edgeFont, max(maxLabelWidth, q.center[hi]-q.center[lo]))
	w, h := q.size(label, edgeFont)
	w, h = snap(w+seqNotePad), snap(h+seqNotePad)
	x := (q.center[lo]+q.center[hi])/2 - w/2
	switch st.Side {
	case "left":
		x = q.center[lo] - w - 10
	case "right":
		x = q.center[hi] + 10
	default:
		if wide := q.center[hi] - q.center[lo] + 2*seqNotePad; lo != hi && wide > w {
			x, w = q.center[lo]-seqNotePad, wide
		}
	}
	top := q.y - seqRow/2
	note := shapeDraft(q.id("note"), element.Rect, box{X: math.Round(x), Y: top, Width: w, Height: h}, palette["yellow"], st.Text, edgeFont)
	note.Thickness = new(1.0)
	q.body = append(q.body, note)
	q.y = top + h + seqRow/2 + 10
}

func (q *sequencer) closeBlock() {
	b := q.open[len(q.open)-1]
	q.open = q.open[:len(q.open)-1]
	if b.hi < 0 { // nothing inside
		b.lo, b.hi = 0, len(q.center)-1
	}
	pad := float64(seqBlockPad + 10*len(q.open))
	bounds := box{X: q.center[b.lo] - 60 - pad, Y: b.top}
	bounds.Width = q.center[b.hi] + 60 + pad - bounds.X
	// Self-message labels, notes and inner blocks can stick out past the last
	// lifeline.
	for _, e := range slices.Concat(q.body, q.zones) {
		if eb := q.boxOf(e); eb.Y >= b.top {
			right := max(bounds.right(), eb.right()+10)
			bounds.X = min(bounds.X, eb.X-10)
			bounds.Width = right - bounds.X
		}
	}
	bounds.Height = q.y - seqRow/2 - b.top + 10
	for i := range b.dividers {
		b.dividers[i].At[0] = bounds.X + 12
	}
	q.body = append(q.body, b.dividers...)
	q.body = append(q.body, textDraft(q.id("block"), b.label, blockFont, bounds.X+12, b.top+8))
	q.zones = append(q.zones, zoneDraft(q.id("zone"), bounds, len(q.zones)))
	q.y += seqBlockPad
}
