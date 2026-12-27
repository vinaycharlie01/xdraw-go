// Package socketio connects browsers to the relay. It speaks the part of the
// Socket.IO protocol, version 5 on Engine.IO 4, that the web app uses: events
// over WebSocket, without long polling and acknowledgements.
package socketio

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// Socket.IO's own defaults.
const (
	pingInterval = 25 * time.Second
	pingTimeout  = 20 * time.Second
)

const (
	// maxMessage is the size of the largest message.
	maxMessage = 16 << 20
	// maxWaiting is how much may wait to be sent to a member. One that is
	// further behind is disconnected, and loads the drawing when it is back.
	maxWaiting = 4 * maxMessage
	// writeTimeout is how long sending a message may take.
	writeTimeout = 30 * time.Second
)

// Handler accepts connections on /socket.io/.
type Handler struct {
	relay   port.Relay
	origins []string
}

// New returns a handler. Pages of other origins than its own may connect if
// they are listed, such as "http://localhost:3001".
func New(relay port.Relay, origins []string) *Handler {
	return &Handler{relay: relay, origins: origins}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("EIO") != "4" || q.Get("transport") != "websocket" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":0,"message":"Transport unknown"}`))
		return
	}
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: h.origins})
	if err != nil {
		slog.Debug("connection refused", "error", err)
		return
	}
	ws.SetReadLimit(maxMessage)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	c := &conn{id: rand.Text(), ws: ws, cancel: cancel, wake: make(chan struct{}, 1)}
	slog.Debug("connected", "id", c.id)
	written := make(chan struct{})
	go func() {
		defer close(written)
		c.write(ctx)
	}()
	err = h.serve(ctx, c)
	h.relay.Disconnect(c)
	cancel()
	<-written
	_ = ws.CloseNow()
	slog.Debug("connection ended", "id", c.id, "error", err)
}

var errClosed = errors.New("closed by the client")

func (h *Handler) serve(ctx context.Context, c *conn) error {
	open, err := json.Marshal(map[string]any{
		"sid": rand.Text(), "upgrades": []string{},
		"pingInterval": pingInterval.Milliseconds(), "pingTimeout": pingTimeout.Milliseconds(),
		"maxPayload": maxMessage,
	})
	if err != nil {
		return err
	}
	c.queue([]byte("0"+string(open)), nil)
	joined := false
	for {
		kind, data, err := c.read(ctx)
		if err != nil {
			return err
		}
		if kind != websocket.MessageText || len(data) == 0 {
			return errPacket
		}
		switch data[0] {
		case enginePong:
			continue
		case engineClose:
			return errClosed
		case engineMessage:
		default:
			return errPacket
		}
		p, err := parsePacket(data[1:])
		if err != nil {
			return err
		}
		if p.namespace != "/" {
			if p.kind == packetConnect {
				c.queue(fmt.Appendf(nil, `%c%c%s,{"message":"Invalid namespace"}`, engineMessage, packetError, p.namespace), nil)
			}
			continue
		}
		switch p.kind {
		case packetConnect:
			if joined {
				return errPacket
			}
			joined = true
			c.queue(fmt.Appendf(nil, `%c%c{"sid":%q}`, engineMessage, packetConnect, c.id), nil)
			h.relay.Connect(c)
		case packetDisconnect:
			return errClosed
		case packetEvent, packetBinary:
			if !joined {
				return errPacket
			}
			if err := h.event(ctx, c, p); err != nil {
				return err
			}
		}
	}
}

func (h *Handler) event(ctx context.Context, c *conn, p packet) error {
	attachments := make([][]byte, p.attachments)
	total := 0
	for i := range attachments {
		kind, data, err := c.read(ctx)
		if err != nil {
			return err
		}
		if total += len(data); kind != websocket.MessageBinary || total > maxMessage {
			return errPacket
		}
		attachments[i] = data
	}
	name, args, err := parseEvent(p.data, attachments)
	if err != nil {
		return err
	}
	h.dispatch(c, name, args)
	return nil
}

func text(args []any, i int) (s string) {
	if i < len(args) {
		if raw, ok := args[i].(json.RawMessage); ok {
			_ = json.Unmarshal(raw, &s) // "" names nothing
		}
	}
	return s
}

// dispatch hands an event to the relay. Unknown ones are ignored, as newer
// versions of the web app may send them.
func (h *Handler) dispatch(c *conn, name string, args []any) {
	broadcast := func(f port.MessageFormat, volatile bool) {
		if len(args) > 1 {
			h.relay.Broadcast(c, port.Message{To: text(args, 0), Format: f, Volatile: volatile, Content: args[1:]})
		}
	}
	switch name {
	case "join-room":
		h.relay.Join(c, text(args, 0), port.FormatFirst)
	case "join-room-v2":
		h.relay.Join(c, text(args, 0), port.FormatCompact)
	case "server-broadcast":
		broadcast(port.FormatFirst, false)
	case "server-volatile-broadcast":
		broadcast(port.FormatFirst, true)
	case "server-broadcast-v2":
		broadcast(port.FormatCompact, false)
	case "server-volatile-broadcast-v2":
		broadcast(port.FormatCompact, true)
	case "user-follow":
		var f struct {
			UserToFollow struct {
				SocketID string `json:"socketId"`
			} `json:"userToFollow"`
			Action string `json:"action"`
		}
		if len(args) == 0 {
			return
		}
		if raw, ok := args[0].(json.RawMessage); !ok || json.Unmarshal(raw, &f) != nil {
			return
		}
		if f.Action == "FOLLOW" || f.Action == "UNFOLLOW" {
			h.relay.Follow(c, f.UserToFollow.SocketID, f.Action == "FOLLOW")
		}
	}
}

// frames is an event on its way out.
type frames struct {
	text   []byte
	binary [][]byte
}

func (f frames) size() int {
	n := len(f.text)
	for _, b := range f.binary {
		n += len(b)
	}
	return n
}

// conn implements port.Peer.
type conn struct {
	id     string
	ws     *websocket.Conn
	cancel context.CancelFunc
	wake   chan struct{}

	mu      sync.Mutex
	waiting []frames
	size    int // of what is waiting or being sent
}

var _ port.Peer = (*conn)(nil)

func (c *conn) ID() string { return c.id }

func (c *conn) Send(event string, args ...any) { c.send(event, args, false) }

func (c *conn) SendVolatile(event string, args ...any) { c.send(event, args, true) }

func (c *conn) send(event string, args []any, volatile bool) {
	if volatile && c.behind() {
		return
	}
	text, binary, err := encodeEvent(event, args)
	if err != nil {
		slog.Error("an event can't be sent", "event", event, "error", err)
		c.cancel() // a member that misses an event is better off reconnecting
		return
	}
	c.queue(text, binary)
}

func (c *conn) behind() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.size > 0
}

func (c *conn) queue(text []byte, binary [][]byte) {
	f := frames{text, binary}
	c.mu.Lock()
	c.waiting = append(c.waiting, f)
	c.size += f.size()
	full := c.size > maxWaiting
	c.mu.Unlock()
	if full {
		slog.Warn("a member is too far behind and is disconnected", "id", c.id)
		c.cancel()
		return
	}
	select {
	case c.wake <- struct{}{}:
	default: // it is awake
	}
}

// read returns the next frame. A client answers every ping, so that one that
// is silent for longer is gone.
func (c *conn) read(ctx context.Context) (websocket.MessageType, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, pingInterval+pingTimeout)
	defer cancel()
	return c.ws.Read(ctx)
}

// write sends what is queued until the context ends.
func (c *conn) write(ctx context.Context) {
	defer c.cancel()
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			c.queue([]byte{enginePing}, nil)
		case <-c.wake:
		}
		c.mu.Lock()
		batch := c.waiting
		c.waiting = nil
		c.mu.Unlock()
		for _, f := range batch {
			if c.writeFrames(ctx, f) != nil {
				return
			}
			c.mu.Lock()
			c.size -= f.size()
			c.mu.Unlock()
		}
	}
}

func (c *conn) writeFrames(ctx context.Context, f frames) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := c.ws.Write(ctx, websocket.MessageText, f.text); err != nil {
		return err
	}
	for _, b := range f.binary {
		if err := c.ws.Write(ctx, websocket.MessageBinary, b); err != nil {
			return err
		}
	}
	return nil
}
