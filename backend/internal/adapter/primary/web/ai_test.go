package web

import (
	"context"
	"errors"
	"iter"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

// fakeAI answers with the texts, and then the error.
type fakeAI struct {
	texts     []string
	err, late error
	wireframe port.Wireframe
}

func (f *fakeAI) Diagram(context.Context, string, []port.ChatMessage) (port.Answer, error) {
	var text iter.Seq2[string, error] = func(yield func(string, error) bool) {
		for _, t := range f.texts {
			if !yield(t, nil) {
				return
			}
		}
		if f.late != nil {
			yield("", f.late)
		}
	}
	return port.Answer{Limit: 9, Remaining: 8, Text: text}, f.err
}

func (f *fakeAI) Page(ctx context.Context, client string, w port.Wireframe) (port.Answer, error) {
	f.wireframe = w
	return f.Diagram(ctx, client, nil)
}

func TestAI(t *testing.T) {
	const (
		diagram = "/api/v1/ai/text-to-diagram/chat-streaming"
		page    = "/api/v1/ai/diagram-to-code/generate-streaming"
		ask     = `{"messages":[{"role":"user","content":"a tree"}]}`
	)
	for _, c := range []struct {
		request
		ai *fakeAI
	}{
		{request{name: "diagram", url: diagram, body: ask, status: 200, want: "data: {\"delta\":\"a\\nb\",\"type\":\"content\"}\n\ndata: {\"finishReason\":\"stop\",\"type\":\"done\"}\n\ndata: [DONE]\n\n"}, &fakeAI{texts: []string{"a\nb"}}},
		{request{name: "page", url: page, body: `{"theme":"dark"}`, status: 200, want: "\"delta\":\"x\""}, &fakeAI{texts: []string{"x"}}},
		{request{name: "not set up", url: diagram, body: ask, status: 503, want: "aren't set up"}, nil},
		{request{name: "nothing left", url: diagram, body: ask, status: 429, want: `"statusCode":429`}, &fakeAI{err: port.ErrQuota}},
		{request{name: "wrong input", url: diagram, body: ask, status: 400, want: "say more"}, &fakeAI{err: port.Invalid("say more")}},
		{request{name: "not JSON", url: diagram, body: "x", status: 400, want: "can't be read"}, &fakeAI{}},
		{request{name: "too large", url: diagram, body: strings.Repeat("x", maxConversation+1), status: 413, want: "too large"}, &fakeAI{}},
		{request{name: "busy", url: diagram, body: ask, status: 200, want: "is busy"}, &fakeAI{late: port.ErrBusy}},
		{request{name: "failed", url: diagram, body: ask, status: 200, want: "didn't answer"}, &fakeAI{late: errors.New("secret")}},
		{request{name: "allowed site", url: diagram, body: ask, status: 200, headers: []string{"Sec-Fetch-Site", "cross-site", "Origin", "http://friend.test"}}, &fakeAI{}},
		{request{name: "other site", url: diagram, body: ask, status: 403, headers: []string{"Sec-Fetch-Site", "cross-site", "Origin", "http://other.test"}}, &fakeAI{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ai port.AI
			if c.ai != nil {
				ai = c.ai
			}
			client, _, _ := newClientWithAI(t, ai)
			c.method = "POST"
			w := client.expect(c.request)
			if strings.Contains(w.Body.String(), "secret") {
				t.Error("tells what failed inside of the server")
			}
			if c.status == 200 && w.Header().Get("X-Ratelimit-Remaining") != "8" {
				t.Error("doesn't tell how many requests are left")
			}
			if c.name == "page" && !c.ai.wireframe.Dark {
				t.Error("the theme got lost")
			}
		})
	}
}

func TestClientOf(t *testing.T) {
	for address, want := range map[string]string{
		"192.0.2.1:80":          "192.0.2.1",
		"[::ffff:192.0.2.1]:80": "192.0.2.1",
		"[2001:db8:1:2:3::4]:1": "2001:db8:1:2::/64",
		"[fe80::1%eth0]:80":     "fe80::/64",
		"pipe":                  "pipe",
	} {
		t.Run(address, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), "GET", "/", nil)
			r.RemoteAddr = address
			if got := clientOf(r); got != want {
				t.Errorf("%q, want %q", got, want)
			}
		})
	}
}
