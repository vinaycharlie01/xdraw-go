package service

import (
	"context"
	"encoding/base64"
	"strings"
	"sync"
	"time"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

const maxConversation = 20 // the web app sends 4 messages

const diagramSystem = `You make diagrams for Xdraw, a whiteboard app. Its users describe a diagram, and may ask for changes afterwards.

Your answer is parsed as Mermaid code as it is, so it must be the complete code of one diagram and nothing else: no explanation, and no Markdown code fence around it. For a change, repeat the whole diagram with the change.

Pick the type of diagram that fits the request, a flowchart if none stands out. Put labels in double quotes if they have other characters than letters, digits and spaces. Write labels in the language of the user, and keep them short, since they are drawn in small boxes. Leave out colors and styles unless the user asks for them.

If the request isn't about a diagram, make one that comes closest to it, such as a mind map of the topic. If you get a syntax error of your diagram, correct it.`

const pageSystem = `You turn wireframes into web pages. You get a picture of a wireframe that was drawn in Xdraw, a whiteboard app, and make the page that its author had in mind.

Your answer is shown as a page as it is, so it must be one complete HTML document and nothing else: start with <!DOCTYPE html>, end with </html>, and add no explanation and no Markdown code fence. Put styles and scripts into the document. Use no files from elsewhere, except for Tailwind from https://cdn.tailwindcss.com if it helps. For images, use plain colored boxes or inline SVG.

Read the drawing as a sketch. Hand-drawn boxes stand for well-made buttons, inputs, cards and so on, with real spacing and alignment. Notes and arrows beside the page are instructions: follow them, but don't put them on the page. Fill in what is missing with sensible content, and make what looks interactive work. The page must work on narrow and wide screens.`

// AI implements port.AI.
type AI struct {
	model port.Model
	now   func() time.Time
	limit int

	mu   sync.Mutex
	day  time.Time
	used map[string]int // requests of each client that day
}

var _ port.AI = (*AI)(nil)

// NewAI returns the AI features. A client can make limit requests a day (UTC).
func NewAI(model port.Model, limit int, now func() time.Time) *AI {
	return &AI{model: model, limit: limit, now: now}
}

func (a *AI) answer(ctx context.Context, client string, p port.Prompt) (port.Answer, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if day := a.now().UTC().Truncate(24 * time.Hour); !day.Equal(a.day) {
		a.day, a.used = day, map[string]int{}
	}
	if a.used[client] >= a.limit {
		return port.Answer{Limit: a.limit}, port.ErrQuota
	}
	a.used[client]++
	return port.Answer{Limit: a.limit, Remaining: a.limit - a.used[client], Text: a.model.Stream(ctx, p)}, nil
}

// Diagram answers with Mermaid code.
func (a *AI) Diagram(ctx context.Context, client string, conversation []port.ChatMessage) (port.Answer, error) {
	// the web app only sends the end of a conversation, which may start with
	// an answer; models want a question first
	for len(conversation) > 0 && conversation[0].Assistant {
		conversation = conversation[1:]
	}
	if len(conversation) == 0 || conversation[len(conversation)-1].Assistant {
		return port.Answer{}, port.Invalid("Describe the diagram you want.")
	}
	if len(conversation) > maxConversation {
		return port.Answer{}, port.Invalid("The conversation is too long. Start a new one.")
	}
	for _, m := range conversation {
		if strings.TrimSpace(m.Text) == "" {
			return port.Answer{}, port.Invalid("A message of the conversation is empty.")
		}
	}
	return a.answer(ctx, client, port.Prompt{System: diagramSystem, Messages: conversation})
}

// Page answers with HTML.
func (a *AI) Page(ctx context.Context, client string, w port.Wireframe) (port.Answer, error) {
	image, err := parseImage(w.Image)
	if err != nil {
		return port.Answer{}, err
	}
	theme := "light"
	if w.Dark {
		theme = "dark"
	}
	text := "Make the page of this wireframe, with a " + theme + " theme."
	if texts := strings.TrimSpace(w.Texts); texts != "" {
		text += " These are the texts in it, in case some are hard to read:\n\n<texts>\n" + texts + "\n</texts>"
	}
	return a.answer(ctx, client, port.Prompt{
		System: pageSystem, Messages: []port.ChatMessage{{Text: text, Image: image}},
	})
}

func parseImage(dataURL string) (*port.Image, error) {
	head, data, _ := strings.Cut(strings.TrimPrefix(dataURL, "data:"), ",")
	kind, isBase64 := strings.CutSuffix(head, ";base64")
	switch kind {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		isBase64 = false
	}
	if _, err := base64.StdEncoding.DecodeString(data); err != nil || !isBase64 || data == "" {
		return nil, port.Invalid("The picture of the wireframe can't be read.")
	}
	return &port.Image{Type: kind, Data: data}, nil
}
