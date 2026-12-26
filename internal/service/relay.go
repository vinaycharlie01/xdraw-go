package service

import (
	"slices"
	"strings"
	"sync"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// followers is what the web app puts before the id of a member to address the
// ones that follow it.
const followers = "follow@"

// maxRooms is how many rooms a member can be in. The web app joins one.
const maxRooms = 16

// Relay implements port.Relay. It takes the place of xdraw-room.
type Relay struct {
	mu    sync.Mutex
	peers map[string]*member
	rooms map[string][]*member // in the order they joined
}

var _ port.Relay = (*Relay)(nil)

type member struct {
	port.Peer
	rooms   map[string]port.MessageFormat
	follows map[string]bool
	// followedBy are the ids of the followers, in the order they came.
	followedBy []string
}

func (m *member) readsCompact() bool {
	for _, f := range m.rooms {
		if f == port.FormatCompact {
			return true
		}
	}
	return false
}

// NewRelay returns a relay without members.
func NewRelay() *Relay {
	return &Relay{peers: map[string]*member{}, rooms: map[string][]*member{}}
}

// Connect greets a new peer, which joins a room in response.
func (r *Relay) Connect(p port.Peer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.peers[p.ID()] = &member{Peer: p, rooms: map[string]port.MessageFormat{}, follows: map[string]bool{}}
	p.Send("init-room", map[string]any{"protocol": port.FormatCompact})
}

// Join adds a member to a room.
func (r *Relay) Join(p port.Peer, room string, f port.MessageFormat) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.peers[p.ID()]
	if m == nil || !validID(room) {
		return
	}
	if _, joined := m.rooms[room]; !joined {
		if len(m.rooms) >= maxRooms {
			return
		}
		r.rooms[room] = append(r.rooms[room], m)
	}
	m.rooms[room] = f
	if len(r.rooms[room]) == 1 {
		m.Send("first-in-room")
	}
	for _, other := range r.rooms[room] {
		if other != m {
			other.Send("new-user", m.ID(), f)
		}
	}
	r.listMembers(room)
}

// listMembers tells a room who is in it.
func (r *Relay) listMembers(room string) {
	all, legacy := make([]string, 0, len(r.rooms[room])), []string{}
	for _, m := range r.rooms[room] {
		all = append(all, m.ID())
		if m.rooms[room] != port.FormatCompact {
			legacy = append(legacy, m.ID())
		}
	}
	for _, m := range r.rooms[room] {
		m.Send("room-user-change", all, map[string]any{"legacy": legacy})
	}
}

// Broadcast passes a message on. Members of a room that read the compact
// format get everything in it from each other. What such a member sends in the
// first format is a copy for those that only read that one.
func (r *Relay) Broadcast(p port.Peer, msg port.Message) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sender := r.peers[p.ID()]
	if sender == nil {
		return
	}
	event := "client-broadcast"
	if msg.Format == port.FormatCompact {
		event = "client-broadcast-v2"
	}
	send := func(m *member) {
		switch {
		case m == sender:
		case msg.Volatile:
			m.SendVolatile(event, msg.Content...)
		default:
			m.Send(event, msg.Content...)
		}
	}

	if to := r.peers[msg.To]; to != nil {
		if msg.Format == port.FormatFirst || to.readsCompact() {
			send(to)
		}
		return
	}
	if target, ok := strings.CutPrefix(msg.To, followers); ok {
		if followed := r.peers[target]; followed == sender && msg.Format == port.FormatFirst {
			for _, id := range followed.followedBy {
				send(r.peers[id])
			}
		}
		return
	}
	copies := msg.Format == port.FormatFirst && sender.rooms[msg.To] == port.FormatCompact
	for _, m := range r.rooms[msg.To] {
		compact := m.rooms[msg.To] == port.FormatCompact
		if compact && copies || !compact && msg.Format == port.FormatCompact {
			continue
		}
		send(m)
	}
}

// Follow changes who follows the target.
func (r *Relay) Follow(p port.Peer, target string, on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, followed := r.peers[p.ID()], r.peers[target]
	if m == nil || followed == nil || m == followed {
		return
	}
	if on {
		r.follow(m, followed)
	} else {
		r.unfollow(m, followed)
	}
}

func (r *Relay) follow(m, followed *member) {
	if !m.follows[followed.ID()] {
		m.follows[followed.ID()] = true
		followed.followedBy = append(followed.followedBy, m.ID())
	}
	followed.Send("user-follow-room-change", slices.Clone(followed.followedBy))
}

func (r *Relay) unfollow(m, followed *member) {
	delete(m.follows, followed.ID())
	followed.followedBy = slices.DeleteFunc(followed.followedBy, func(id string) bool { return id == m.ID() })
	followed.Send("user-follow-room-change", append([]string{}, followed.followedBy...))
}

// Disconnect removes a peer from everywhere.
func (r *Relay) Disconnect(p port.Peer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.peers[p.ID()]
	if m == nil {
		return
	}
	delete(r.peers, p.ID())
	for room := range m.rooms {
		r.rooms[room] = slices.DeleteFunc(r.rooms[room], func(o *member) bool { return o == m })
		if len(r.rooms[room]) == 0 {
			delete(r.rooms, room)
			continue
		}
		r.listMembers(room)
	}
	for id := range m.follows {
		if followed := r.peers[id]; followed != nil {
			r.unfollow(m, followed)
		}
	}
	for _, id := range m.followedBy {
		if follower := r.peers[id]; follower != nil {
			delete(follower.follows, m.ID())
		}
	}
}
