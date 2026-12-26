package socketio

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/vinaycharlie01/xdraw/backend/internal/service"
)

type browser struct {
	t  *testing.T
	ws *websocket.Conn
	id string
}

func (b *browser) read() string {
	b.t.Helper()
	_, data, err := b.ws.Read(b.t.Context())
	if err != nil {
		b.t.Fatal(err)
	}
	return string(data)
}

func (b *browser) expect(want string) {
	b.t.Helper()
	if got := b.read(); got != want {
		b.t.Fatalf("got %q, want %q", got, want)
	}
}

func (b *browser) send(text string, binary ...string) {
	b.t.Helper()
	if err := b.ws.Write(b.t.Context(), websocket.MessageText, []byte(text)); err != nil {
		b.t.Fatal(err)
	}
	for _, data := range binary {
		if err := b.ws.Write(b.t.Context(), websocket.MessageBinary, []byte(data)); err != nil {
			b.t.Fatal(err)
		}
	}
}

func serve(t *testing.T) string {
	t.Helper()
	s := httptest.NewServer(New(service.NewRelay(), []string{"http://friend.test"}, slog.New(slog.DiscardHandler)))
	t.Cleanup(s.Close)
	return s.URL + "/socket.io/?EIO=4&transport=websocket"
}

func dial(t *testing.T, url string) *browser {
	t.Helper()
	ws, _, err := websocket.Dial(t.Context(), url, nil) //nolint:bodyclose // the library closes it
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ws.CloseNow() })
	b := &browser{t: t, ws: ws}
	if open := b.read(); !strings.HasPrefix(open, `0{"maxPayload":`) {
		t.Fatalf("handshake %q", open)
	}
	b.send("40")
	var hello struct{ SID string }
	if err := json.Unmarshal([]byte(strings.TrimPrefix(b.read(), "40")), &hello); err != nil || hello.SID == "" {
		t.Fatalf("no id: %v", err)
	}
	b.id = hello.SID
	b.expect(`42["init-room",{"protocol":2}]`)
	return b
}

func TestConversation(t *testing.T) {
	url := serve(t)
	a, b := dial(t, url), dial(t, url)
	a.send(`42["join-room","r"]`)
	a.expect(`42["first-in-room"]`)
	a.expect(`42["room-user-change",["` + a.id + `"],{"legacy":["` + a.id + `"]}]`)
	b.send(`42["join-room","r"]`)
	both := `["` + a.id + `","` + b.id + `"]`
	a.expect(`42["new-user","` + b.id + `",1]`)
	a.expect(`42["room-user-change",` + both + `,{"legacy":` + both + `}]`)
	b.expect(`42["room-user-change",` + both + `,{"legacy":` + both + `}]`)

	a.send(`452-["server-broadcast","r",{"_placeholder":true,"num":0},{"_placeholder":true,"num":1}]`, "secret", "iv")
	b.expect(`452-["client-broadcast",{"_placeholder":true,"num":0},{"_placeholder":true,"num":1}]`)
	b.expect("secret")
	b.expect("iv")

	b.send(`42["user-follow",{"userToFollow":{"socketId":"` + a.id + `","username":"A"},"action":"FOLLOW"}]`)
	a.expect(`42["user-follow-room-change",["` + b.id + `"]]`)

	b.send("41")
	a.expect(`42["room-user-change",["` + a.id + `"],{"legacy":["` + a.id + `"]}]`)
	a.expect(`42["user-follow-room-change",[]]`)
}

// TestMalformed checks that the server drops a client that breaks the rules.
func TestMalformed(t *testing.T) {
	url := serve(t)
	for _, c := range []struct{ name, text string }{
		{"empty", ""},
		{"unknown packet", "x"},
		{"no message", "4"},
		{"no attachment count", "45"},
		{"wrong attachment count", "45x-[]"},
		{"too many attachments", "459-[]"},
		{"cut off", "450-["},
		{"no event", "42[]"},
		{"not a list", "42{}"},
		{"event is not text", "42[1]"},
		{"connected twice", "40"},
		{"attachment that isn't there", `450-["server-broadcast","r",{"_placeholder":true,"num":0}]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := dial(t, url)
			b.send(c.text)
			if _, data, err := b.ws.Read(t.Context()); err == nil {
				t.Errorf("answered with %q", data)
			}
		})
	}
}

// TestIgnored checks that the server stays connected to a client that sends
// what it doesn't know.
func TestIgnored(t *testing.T) {
	url := serve(t)
	for _, c := range []struct{ name, text string }{
		{"unknown event", `42["unknown",1]`},
		{"room is not text", `42["join-room",{}]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := dial(t, url)
			b.send(c.text)
			b.send("40/admin,")
			b.expect(`44/admin,{"message":"Invalid namespace"}`)
		})
	}
}

func TestRefused(t *testing.T) {
	url := serve(t)
	for _, c := range []struct {
		name, url, origin string
		status            int
	}{
		{"other site", url, "http://other.test", http.StatusForbidden},
		{"polling", strings.Replace(url, "websocket", "polling", 1), "", http.StatusBadRequest},
		{"old protocol", strings.Replace(url, "EIO=4", "EIO=3", 1), "", http.StatusBadRequest},
		{"allowed site", url, "http://friend.test", http.StatusSwitchingProtocols},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := http.Header{}
			if c.origin != "" {
				h.Set("Origin", c.origin)
			}
			ws, r, _ := websocket.Dial(t.Context(), c.url, &websocket.DialOptions{HTTPHeader: h}) //nolint:bodyclose // the library closes it
			if ws != nil {
				_ = ws.CloseNow()
			}
			if r == nil || r.StatusCode != c.status {
				t.Errorf("answer %v, want status %d", r, c.status)
			}
		})
	}
}
