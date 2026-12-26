// Package claude asks Anthropic's Claude.
package claude

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/vinaycharlie01/xdraw/backend/internal/port"
)

const (
	model = "claude-opus-5-6"
	// maxTokens is a ceiling for thinking and answer together. Answers are
	// much shorter; a page is a few thousand tokens.
	maxTokens = 64000
)

// Model implements port.Model.
type Model struct{ client anthropic.Client }

var _ port.Model = (*Model)(nil)

// New returns the model for the key of an account.
func New(key string, options ...option.RequestOption) *Model {
	return &Model{anthropic.NewClient(append([]option.RequestOption{option.WithAPIKey(key)}, options...)...)}
}

func params(p port.Prompt) anthropic.BetaMessageNewParams {
	messages := make([]anthropic.BetaMessageParam, len(p.Messages))
	for i, m := range p.Messages {
		var blocks []anthropic.BetaContentBlockParamUnion
		if m.Image != nil {
			blocks = append(blocks, anthropic.NewBetaImageBlock(anthropic.BetaBase64ImageSourceParam{
				MediaType: anthropic.BetaBase64ImageSourceMediaType(m.Image.Type), Data: m.Image.Data,
			}))
		}
		blocks = append(blocks, anthropic.NewBetaTextBlock(m.Text))
		if m.Assistant {
			messages[i].OfAssistant = &anthropic.BetaAssistantMessageParam{Content: blocks}
		} else {
			messages[i] = anthropic.NewBetaUserMessage(blocks...)
		}
	}
	return anthropic.BetaMessageNewParams{
		Model:        model,
		MaxTokens:    maxTokens,
		System:       []anthropic.BetaTextBlockParam{{Text: p.System}},
		Messages:     messages,
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
		// another model answers what this one's safeguards decline by mistake
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	}
}

// Stream returns the text of the answer.
func (m *Model) Stream(ctx context.Context, p port.Prompt) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		stream := m.client.Beta.Messages.NewStreaming(ctx, params(p))
		defer func() { _ = stream.Close() }()
		var stopped anthropic.BetaStopReason
		for stream.Next() {
			switch event := stream.Current().AsAny().(type) {
			case anthropic.BetaRawContentBlockDeltaEvent:
				if text, ok := event.Delta.AsAny().(anthropic.BetaTextDelta); ok && !yield(text.Text, nil) {
					return
				}
			case anthropic.BetaRawMessageDeltaEvent:
				stopped = event.Delta.StopReason
			}
		}
		if err := failure(stream.Err(), stopped); err != nil {
			yield("", err)
		}
	}
}

func failure(err error, stopped anthropic.BetaStopReason) error {
	const statusOverloaded = 529
	var answer *anthropic.Error
	switch {
	case errors.As(err, &answer) && (answer.StatusCode == http.StatusTooManyRequests || answer.StatusCode == statusOverloaded):
		return fmt.Errorf("%w: %w", port.ErrBusy, err)
	case err != nil:
		return fmt.Errorf("asking Claude: %w", err)
	}
	switch stopped {
	case anthropic.BetaStopReasonEndTurn:
		return nil
	case anthropic.BetaStopReasonRefusal:
		return port.Invalid("The AI declined this request. Try to word it differently.")
	case anthropic.BetaStopReasonMaxTokens, anthropic.BetaStopReasonModelContextWindowExceeded:
		return port.Invalid("The answer got too long. Try something smaller.")
	default:
		return fmt.Errorf("asking Claude: stopped with %q", stopped)
	}
}
