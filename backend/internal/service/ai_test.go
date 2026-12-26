package service

import (
	"context"
	"errors"
	"iter"
	"strings"
	"testing"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

type fakeModel struct{ got port.Prompt }

func (f *fakeModel) Stream(_ context.Context, p port.Prompt) iter.Seq2[string, error] {
	f.got = p
	return func(yield func(string, error) bool) { yield("answer", nil) }
}

func TestDiagram(t *testing.T) {
	ask, reply := port.ChatMessage{Text: "a tree"}, port.ChatMessage{Assistant: true, Text: "flowchart TD"}
	for _, c := range []struct {
		name string
		in   []port.ChatMessage
		want int // messages for the model; an error if 0
	}{
		{"first question", []port.ChatMessage{ask}, 1},
		{"follow-up", []port.ChatMessage{ask, reply, ask}, 3},
		{"cut off before an answer", []port.ChatMessage{reply, ask, reply, ask}, 3},
		{"nothing", nil, 0},
		{"only an answer", []port.ChatMessage{reply}, 0},
		{"no question at the end", []port.ChatMessage{ask, reply}, 0},
		{"empty question", []port.ChatMessage{{Text: " "}}, 0},
		{"too long", make([]port.ChatMessage, maxConversation+1), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := &fakeModel{}
			a, err := NewAI(m, 1, time.Now).Diagram(t.Context(), "me", c.in)
			var invalid port.Invalid
			if c.want == 0 {
				if !errors.As(err, &invalid) {
					t.Errorf("error %v", err)
				}
				return
			}
			if err != nil || a.Text == nil || len(m.got.Messages) != c.want || m.got.Messages[0].Assistant {
				t.Errorf("asked %+v, error %v", m.got.Messages, err)
			}
		})
	}
}

func TestPage(t *testing.T) {
	for _, c := range []struct {
		name  string
		in    port.Wireframe
		wants []string // in the question; an error if empty
	}{
		{"light", port.Wireframe{Image: "data:image/png;base64,aGk="}, []string{"light theme"}},
		{"dark with texts", port.Wireframe{Image: "data:image/jpeg;base64,aGk=", Texts: "Log in", Dark: true}, []string{"dark theme", "Log in"}},
		{"no image", port.Wireframe{}, nil},
		{"SVG", port.Wireframe{Image: "data:image/svg+xml;base64,aGk="}, nil},
		{"not base64", port.Wireframe{Image: "data:image/png;base64,<>"}, nil},
		{"not marked as base64", port.Wireframe{Image: "data:image/png,aGk="}, nil},
		{"address", port.Wireframe{Image: "https://example.test/a.png"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := &fakeModel{}
			_, err := NewAI(m, 1, time.Now).Page(t.Context(), "me", c.in)
			if len(c.wants) == 0 {
				if err == nil {
					t.Error("no error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			question := m.got.Messages[0]
			if question.Image == nil || question.Image.Data != "aGk=" {
				t.Errorf("image %+v", question.Image)
			}
			for _, want := range c.wants {
				if !strings.Contains(question.Text, want) {
					t.Errorf("%q isn't in %q", want, question.Text)
				}
			}
		})
	}
}

func TestQuota(t *testing.T) {
	now := time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC)
	a := NewAI(&fakeModel{}, 2, func() time.Time { return now })
	ask := []port.ChatMessage{{Text: "a tree"}}
	for _, c := range []struct {
		name, client string
		wait         time.Duration
		remaining    int
		err          error
	}{
		{"first", "a", 0, 1, nil},
		{"last", "a", 0, 0, nil},
		{"one too many", "a", 0, 0, port.ErrQuota},
		{"someone else", "b", 0, 1, nil},
		{"the next day", "a", time.Hour, 1, nil},
	} {
		now = now.Add(c.wait)
		got, err := a.Diagram(t.Context(), c.client, ask)
		if !errors.Is(err, c.err) || got.Remaining != c.remaining || got.Limit != 2 {
			t.Errorf("%s: %d of %d left, error %v", c.name, got.Remaining, got.Limit, err)
		}
	}
}
