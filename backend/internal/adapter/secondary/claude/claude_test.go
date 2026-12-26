package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

const start = `{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","model":"x","content":[],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":1}}}`

func text(s string) string {
	return fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`, s)
}

func stop(reason string) string {
	return fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q},"usage":{"output_tokens":1}}`, reason)
}

// answers starts a server that answers like the API of Anthropic.
func answers(t *testing.T, status int, events ...string) (m *Model, request *map[string]any) {
	t.Helper()
	request = &map[string]any{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(request); err != nil {
			t.Error(err)
		}
		if status != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `{"type":"error","error":{"type":"x","message":"x"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, data := range events {
			var event struct{ Type string }
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				t.Error(err)
			}
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
		}
	}))
	t.Cleanup(s.Close)
	return New("key", option.WithBaseURL(s.URL), option.WithMaxRetries(0)), request
}

func TestStream(t *testing.T) {
	const thinking = `{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"hm"}}`
	for _, c := range []struct {
		name   string
		status int
		events []string
		want   string
		err    string // part of it
		busy   bool
	}{
		{name: "answer", status: 200, events: []string{start, thinking, text("a"), text("b"), stop("end_turn")}, want: "ab"},
		{name: "declined", status: 200, events: []string{start, stop("refusal")}, err: "declined"},
		{name: "too long", status: 200, events: []string{start, text("a"), stop("max_tokens")}, want: "a", err: "too long"},
		{name: "cut off", status: 200, events: []string{start, text("a")}, want: "a", err: "stopped"},
		{name: "wrong key", status: 401, err: "asking Claude"},
		{name: "too many requests", status: 429, err: "busy", busy: true},
		{name: "overloaded", status: 529, err: "busy", busy: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, _ := answers(t, c.status, c.events...)
			var got strings.Builder
			var failed error
			for text, err := range m.Stream(t.Context(), port.Prompt{Messages: []port.ChatMessage{{Text: "hi"}}}) {
				got.WriteString(text)
				failed = err
			}
			if got.String() != c.want {
				t.Errorf("answer %q, want %q", got.String(), c.want)
			}
			if (failed == nil) != (c.err == "") || failed != nil && !strings.Contains(failed.Error(), c.err) {
				t.Errorf("error %v, want %q", failed, c.err)
			}
			if errors.Is(failed, port.ErrBusy) != c.busy {
				t.Errorf("busy is %v", !c.busy)
			}
		})
	}
}

func TestRequest(t *testing.T) {
	m, request := answers(t, 200, start, stop("end_turn"))
	for _, err := range m.Stream(t.Context(), port.Prompt{System: "be brief", Messages: []port.ChatMessage{
		{Text: "look", Image: &port.Image{Type: "image/png", Data: "aGk="}},
		{Assistant: true, Text: "nice"},
		{Text: "more"},
	}}) {
		t.Fatal(err)
	}
	got, err := json.Marshal(*request)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"stream":true`, `"fallbacks":"default"`, `"effort":"medium"`, `"text":"be brief"`,
		`"source":{"data":"aGk=","media_type":"image/png","type":"base64"}`,
		`{"content":[{"text":"nice","type":"text"}],"role":"assistant"}`,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("%s isn't in %s", want, got)
		}
	}
}
