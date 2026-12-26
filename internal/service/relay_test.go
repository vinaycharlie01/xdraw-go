package service

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

type fakePeer struct {
	id  string
	got []string
}

func (p *fakePeer) ID() string { return p.id }

func (p *fakePeer) Send(event string, args ...any) {
	for _, a := range args {
		s, err := json.Marshal(a)
		if err != nil {
			panic(err)
		}
		event += " " + string(s)
	}
	p.got = append(p.got, event)
}

func (p *fakePeer) SendVolatile(event string, args ...any) { p.Send(event+"?", args...) }

func (p *fakePeer) expect(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(p.got, want) {
		t.Errorf("%s got %q, want %q", p.id, p.got, want)
	}
	p.got = nil
}

// room has a and b, which read the compact format, and c, which doesn't.
func room(t *testing.T) (r *Relay, a, b, c *fakePeer) {
	t.Helper()
	r = NewRelay()
	a, b, c = &fakePeer{id: "a"}, &fakePeer{id: "b"}, &fakePeer{id: "c"}
	for _, p := range []*fakePeer{a, b, c} {
		r.Connect(p)
		p.expect(t, `init-room {"protocol":2}`)
	}
	r.Join(a, "room", port.FormatCompact)
	a.expect(t, "first-in-room", `room-user-change ["a"] {"legacy":[]}`)
	r.Join(b, "room", port.FormatCompact)
	a.expect(t, `new-user "b" 2`, `room-user-change ["a","b"] {"legacy":[]}`)
	b.expect(t, `room-user-change ["a","b"] {"legacy":[]}`)
	r.Join(c, "room", port.FormatFirst)
	for _, p := range []*fakePeer{a, b} {
		p.expect(t, `new-user "c" 1`, `room-user-change ["a","b","c"] {"legacy":["c"]}`)
	}
	c.expect(t, `room-user-change ["a","b","c"] {"legacy":["c"]}`)
	return r, a, b, c
}

func TestBroadcast(t *testing.T) {
	for _, c := range []struct {
		name     string
		from     int // of a, b, c and the outsider
		to       string
		format   port.MessageFormat
		volatile bool
		want     [3]bool
	}{
		{"to the room", 0, "room", port.FormatCompact, false, [3]bool{false, true, false}},
		{"volatile", 0, "room", port.FormatCompact, true, [3]bool{false, true, false}},
		{"copy for c", 0, "room", port.FormatFirst, false, [3]bool{false, false, true}}, // a copy
		{"from c", 2, "room", port.FormatFirst, false, [3]bool{true, true, false}},
		{"from outside", 3, "room", port.FormatFirst, false, [3]bool{true, true, true}}, // about to come back
		{"to b", 0, "b", port.FormatCompact, false, [3]bool{false, true, false}},
		{"to b, first format", 0, "b", port.FormatFirst, false, [3]bool{false, true, false}},
		{"to c", 0, "c", port.FormatFirst, false, [3]bool{false, false, true}},
		{"to c, who can't read it", 0, "c", port.FormatCompact, false, [3]bool{}},
		{"to nobody", 0, "elsewhere", port.FormatFirst, false, [3]bool{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			outsider := &fakePeer{id: "x"}
			r, a, b, legacy := room(t)
			r.Connect(outsider)
			peers := []*fakePeer{a, b, legacy, outsider}
			r.Broadcast(peers[c.from], port.Message{To: c.to, Format: c.format, Volatile: c.volatile, Content: []any{1}})
			event := "client-broadcast"
			if c.format == port.FormatCompact {
				event += "-v2"
			}
			if c.volatile {
				event += "?"
			}
			for i, want := range c.want {
				if want {
					peers[i].expect(t, event+" 1")
				} else {
					peers[i].expect(t)
				}
			}
		})
	}
}

// TestFollow does one thing after the other in the same room.
func TestFollow(t *testing.T) {
	r, a, b, c := room(t)
	view := port.Message{To: "follow@a", Format: port.FormatFirst, Content: []any{1}}
	for _, step := range []struct {
		name                string
		do                  func()
		wantA, wantB, wantC []string
	}{
		{
			name:  "b follows a",
			do:    func() { r.Follow(b, "a", true) },
			wantA: []string{`user-follow-room-change ["b"]`},
		}, {
			name:  "again",
			do:    func() { r.Follow(b, "a", true) },
			wantA: []string{`user-follow-room-change ["b"]`},
		}, {
			name:  "a shows its view",
			do:    func() { r.Broadcast(a, view) },
			wantB: []string{"client-broadcast 1"},
		}, {
			name: "c can't show a's view",
			do:   func() { r.Broadcast(c, view) },
		}, {
			name:  "c follows a",
			do:    func() { r.Follow(c, "a", true) },
			wantA: []string{`user-follow-room-change ["b","c"]`},
		}, {
			name:  "b stops",
			do:    func() { r.Follow(b, "a", false) },
			wantA: []string{`user-follow-room-change ["c"]`},
		}, {
			name:  "c leaves",
			do:    func() { r.Disconnect(c) },
			wantA: []string{`room-user-change ["a","b"] {"legacy":[]}`, `user-follow-room-change []`},
			wantB: []string{`room-user-change ["a","b"] {"legacy":[]}`},
		}, {
			name:  "b follows a again",
			do:    func() { r.Follow(b, "a", true) },
			wantA: []string{`user-follow-room-change ["b"]`},
		}, {
			name:  "a leaves",
			do:    func() { r.Disconnect(a) },
			wantB: []string{`room-user-change ["b"] {"legacy":[]}`},
		}, {
			name: "b stops following a, who is gone",
			do:   func() { r.Follow(b, "a", false) },
		}, {
			name: "b leaves",
			do:   func() { r.Disconnect(b) },
		},
	} {
		t.Run(step.name, func(t *testing.T) {
			step.do()
			a.expect(t, step.wantA...)
			b.expect(t, step.wantB...)
			c.expect(t, step.wantC...)
		})
	}
	if len(r.peers) != 0 || len(r.rooms) != 0 {
		t.Errorf("left over: %v %v", r.peers, r.rooms)
	}
}

func TestRoomLimit(t *testing.T) {
	r, p := NewRelay(), &fakePeer{id: "p"}
	r.Connect(p)
	for i := range 3 * maxRooms {
		r.Join(p, "room"+strconv.Itoa(i), port.FormatCompact)
	}
	if len(r.rooms) != maxRooms || len(r.peers["p"].rooms) != maxRooms {
		t.Errorf("in %d of %d rooms, want %d", len(r.peers["p"].rooms), len(r.rooms), maxRooms)
	}
	p.got = nil
	r.Join(p, "room0", port.FormatCompact) // again
	if len(p.got) == 0 {
		t.Error("it can't join a room again that it is in")
	}
	r.Disconnect(p)
	if len(r.rooms) != 0 {
		t.Errorf("%d rooms are left over", len(r.rooms))
	}
}
