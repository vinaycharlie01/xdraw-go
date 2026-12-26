package socketio

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// Engine.IO packet types, the first character of a text frame.
const (
	enginePing    = '2'
	enginePong    = '3'
	engineMessage = '4'
	engineClose   = '1'
)

// Socket.IO packet types, the second character of a message.
const (
	packetConnect    = '0'
	packetDisconnect = '1'
	packetEvent      = '2'
	packetError      = '4'
	packetBinary     = '5'
)

// maxAttachments is more than any event of the web app has.
const maxAttachments = 4

var errPacket = errors.New("malformed packet")

// packet is a decoded Socket.IO packet.
type packet struct {
	kind        byte
	namespace   string // "/" for the only one there is
	attachments int
	data        []byte
}

type placeholder struct {
	Placeholder bool `json:"_placeholder"`
	Num         int  `json:"num"`
}

// parsePacket reads "<type>[<attachments>-][<namespace>,][<ack id>][<data>]".
func parsePacket(s []byte) (packet, error) {
	if len(s) == 0 {
		return packet{}, errPacket
	}
	p := packet{kind: s[0], namespace: "/"}
	s = s[1:]
	if p.kind == packetBinary {
		count, rest, ok := bytes.Cut(s, []byte("-"))
		n, err := strconv.Atoi(string(count))
		if !ok || err != nil || n < 0 || n > maxAttachments {
			return packet{}, errPacket
		}
		p.attachments, s = n, rest
	}
	if len(s) > 0 && s[0] == '/' {
		name, rest, _ := bytes.Cut(s, []byte(","))
		p.namespace, s = string(name), rest
	}
	// the web app never asks for acknowledgements
	p.data = bytes.TrimLeft(s, "0123456789")
	return p, nil
}

// parseEvent reads the name and the arguments of an event. Binary arguments
// become []byte, the others stay JSON.
func parseEvent(data []byte, attachments [][]byte) (name string, args []any, err error) {
	var parts []json.RawMessage
	if err := json.Unmarshal(data, &parts); err != nil || len(parts) == 0 {
		return "", nil, errPacket
	}
	if json.Unmarshal(parts[0], &name) != nil {
		return "", nil, errPacket
	}
	for _, part := range parts[1:] {
		var p placeholder
		if part[0] != '{' || json.Unmarshal(part, &p) != nil || !p.Placeholder {
			args = append(args, part)
			continue
		}
		if p.Num < 0 || p.Num >= len(attachments) {
			return "", nil, errPacket
		}
		args = append(args, attachments[p.Num])
	}
	return name, args, nil
}

// encodeEvent returns the text frame of an event, and the binary frames that
// follow it.
func encodeEvent(name string, args []any) (text []byte, attachments [][]byte, err error) {
	parts := make([]any, 0, 1+len(args))
	parts = append(parts, name)
	for _, arg := range args {
		if data, ok := arg.([]byte); ok {
			arg = placeholder{Placeholder: true, Num: len(attachments)}
			attachments = append(attachments, data)
		}
		parts = append(parts, arg)
	}
	data, err := json.Marshal(parts)
	if err != nil {
		return nil, nil, fmt.Errorf("encode event %q: %w", name, err)
	}
	head := []byte{engineMessage, packetEvent}
	if len(attachments) > 0 {
		head = fmt.Appendf(nil, "%c%c%d-", engineMessage, packetBinary, len(attachments))
	}
	return append(head, data...), attachments, nil
}
