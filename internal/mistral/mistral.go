// Package mistral provides an ADK model.LLM implementation for the Mistral API.
package mistral

import (
	"context"
	"fmt"
	"iter"

	"github.com/sashabaranov/go-openai"
	"google.golang.org/adk/model"

	"test-adk/chatbot/internal/converter"
)

const (
	// DefaultModel is the default Mistral model to use.
	DefaultModel = "mistral-small-latest"
	// BaseURL is the Mistral API base URL.
	BaseURL = "https://api.mistral.ai/v1"
)

// Model implements model.LLM for the Mistral API.
type Model struct {
	client    *openai.Client
	modelName string
}

// Config holds configuration for the Mistral model.
type Config struct {
	// APIKey is the Mistral API key (required).
	APIKey string
	// Model is the model name to use (defaults to mistral-small-latest).
	Model string
	// BaseURL is the API base URL (defaults to https://api.mistral.ai/v1).
	BaseURL string
}

// New creates a new Mistral model.
func New(cfg Config) (*Model, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key is required")
	}

	modelName := cfg.Model
	if modelName == "" {
		modelName = DefaultModel
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = BaseURL
	}

	clientConfig := openai.DefaultConfig(cfg.APIKey)
	clientConfig.BaseURL = baseURL

	return &Model{
		client:    openai.NewClientWithConfig(clientConfig),
		modelName: modelName,
	}, nil
}

// Name returns the model name.
func (m *Model) Name() string {
	return m.modelName
}

// GenerateContent generates content using the Mistral API.
// It implements the model.LLM interface.
func (m *Model) GenerateContent(ctx context.Context, req *model.LLMRequest, stream bool) iter.Seq2[*model.LLMResponse, error] {
	// Convert genai contents to OpenAI messages
	messages := converter.ContentToMessages(req.Contents)

	return func(yield func(*model.LLMResponse, error) bool) {
		if stream {
			m.generateStream(ctx, messages, yield)
		} else {
			m.generateNonStream(ctx, messages, yield)
		}
	}
}

func (m *Model) generateStream(ctx context.Context, messages []openai.ChatCompletionMessage, yield func(*model.LLMResponse, error) bool) {
	stream, err := m.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
		Model:    m.modelName,
		Messages: messages,
		Stream:   true,
	})
	if err != nil {
		yield(nil, fmt.Errorf("failed to create stream: %w", err))
		return
	}
	defer stream.Close()

	for {
		response, err := stream.Recv()
		if err != nil {
			if err.Error() == "EOF" {
				return
			}
			yield(nil, fmt.Errorf("stream error: %w", err))
			return
		}

		if len(response.Choices) == 0 {
			continue
		}

		choice := response.Choices[0]
		content := converter.StreamChoiceToContent(choice)

		// Check if this is the final chunk (has finish reason)
		isFinal := choice.FinishReason != ""

		if !yield(&model.LLMResponse{
			Content:      content,
			Partial:      !isFinal,
			TurnComplete: isFinal,
		}, nil) {
			return
		}
	}
}

func (m *Model) generateNonStream(ctx context.Context, messages []openai.ChatCompletionMessage, yield func(*model.LLMResponse, error) bool) {
	resp, err := m.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:    m.modelName,
		Messages: messages,
	})
	if err != nil {
		yield(nil, fmt.Errorf("failed to create completion: %w", err))
		return
	}

	content := converter.ResponseToContent(resp)
	yield(&model.LLMResponse{
		Content:      content,
		TurnComplete: true,
	}, nil)
}
