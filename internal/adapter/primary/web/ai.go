package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

const (
	maxConversation = 1 << 20
	maxWireframe    = 10 << 20 // more than a model takes
	// answerTimeout replaces the shorter limits of other requests.
	answerTimeout = 10 * time.Minute
)

func (s *server) diagram(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Messages []struct{ Role, Content string }
	}
	if !s.readAI(w, r, maxConversation, &in) {
		return
	}
	conversation := make([]port.ChatMessage, len(in.Messages))
	for i, m := range in.Messages {
		conversation[i] = port.ChatMessage{Assistant: m.Role == "assistant", Text: m.Content}
	}
	answer, err := s.AI.Diagram(r.Context(), clientOf(r), conversation)
	s.answer(w, r, answer, err)
}

func (s *server) page(w http.ResponseWriter, r *http.Request) {
	var in struct{ Texts, Image, Theme string }
	if !s.readAI(w, r, maxWireframe, &in) {
		return
	}
	answer, err := s.AI.Page(r.Context(), clientOf(r), port.Wireframe{Texts: in.Texts, Image: in.Image, Dark: in.Theme == "dark"})
	s.answer(w, r, answer, err)
}

// readAI reads the request, unless it answers it itself. The web app shows
// errors as they are, so they are plain text here.
func (s *server) readAI(w http.ResponseWriter, r *http.Request, limit int64, to any) bool {
	if s.AI == nil {
		http.Error(w, "The AI features aren't set up on this server.", http.StatusServiceUnavailable)
		return false
	}
	data, err := body(w, r, limit)
	if tooLarge := (*http.MaxBytesError)(nil); errors.As(err, &tooLarge) {
		http.Error(w, "This is too large for the AI features.", http.StatusRequestEntityTooLarge)
		return false
	}
	if err != nil || json.Unmarshal(data, to) != nil {
		http.Error(w, "The request can't be read.", http.StatusBadRequest)
		return false
	}
	return true
}

// clientOf returns the address to count requests by. One client usually has
// all of an IPv6 /64.
func clientOf(r *http.Request) string {
	address, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	ip := address.Addr().Unmap()
	if ip.Is6() {
		if network, err := ip.WithZone("").Prefix(64); err == nil {
			return network.String()
		}
	}
	return ip.String()
}

// answer sends the text as server-sent events while it is made.
func (s *server) answer(w http.ResponseWriter, r *http.Request, a port.Answer, err error) {
	h := w.Header()
	if a.Limit > 0 {
		h.Set("X-Ratelimit-Limit", strconv.Itoa(a.Limit))
		h.Set("X-Ratelimit-Remaining", strconv.Itoa(a.Remaining))
	}
	if errors.Is(err, port.ErrQuota) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"statusCode": http.StatusTooManyRequests, "message": "There are no requests left today.",
		})
		return
	}
	if err != nil {
		http.Error(w, s.aiError(r, err), http.StatusBadRequest)
		return
	}

	control := http.NewResponseController(w)
	deadline := time.Now().Add(answerTimeout)
	// an expired read deadline would end the request too
	_ = errors.Join(control.SetReadDeadline(deadline), control.SetWriteDeadline(deadline))
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", never)
	h.Set("X-Accel-Buffering", "no") // for nginx
	w.WriteHeader(http.StatusOK)
	_ = control.Flush() // the app shows that it started
	send := func(event any) bool {
		data, err := json.Marshal(event)
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return false
		}
		return control.Flush() == nil
	}
	for text, err := range a.Text {
		if err != nil {
			send(map[string]any{"type": "error", "error": map[string]string{"message": s.aiError(r, err)}})
			return
		}
		if !send(map[string]string{"type": "content", "delta": text}) {
			return
		}
	}
	if send(map[string]string{"type": "done", "finishReason": "stop"}) {
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}
}

// aiError returns what to tell the user.
func (s *server) aiError(r *http.Request, err error) string {
	var invalid port.Invalid
	switch {
	case errors.As(err, &invalid):
		return invalid.Error()
	case r.Context().Err() != nil: // nobody is left to answer
	case errors.Is(err, port.ErrBusy):
		slog.Warn("the AI is busy", "error", err)
		return "The AI is busy. Try again in a minute."
	default:
		slog.Error("the AI failed", "error", err)
	}
	return "The AI didn't answer. Try again later."
}
