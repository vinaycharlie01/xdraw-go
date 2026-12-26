package port

// MessageFormat is one of the two formats members of a room write messages in.
type MessageFormat int

// Message formats. The server can't read either: messages are encrypted.
const (
	FormatFirst   MessageFormat = 1
	FormatCompact MessageFormat = 2
)

// Relay is the incoming port for live collaboration. It passes messages
// between the members of a room.
type Relay interface {
	Connect(p Peer)
	// Join adds a member that reads the format to a room.
	Join(p Peer, room string, f MessageFormat)
	Broadcast(p Peer, m Message)
	// Follow says that a member watches what another one sees, or stopped to.
	Follow(p Peer, target string, on bool)
	Disconnect(p Peer)
}

// Message is what a member sends to others.
type Message struct {
	To       string // a room, the id of a peer, or the followers of the sender
	Format   MessageFormat
	Volatile bool // may be dropped for a member that is behind
	Content  []any
}

// Peer is the outgoing port to a connected member. Its methods must not block
// or call the relay.
type Peer interface {
	ID() string
	// Send sends an event. The arguments are []byte, or encoded as JSON.
	Send(event string, args ...any)
	// SendVolatile does too, unless earlier events are still waiting.
	SendVolatile(event string, args ...any)
}
