// Package converter provides utilities to convert between genai types (used by ADK)
// and OpenAI types (used by Mistral and other OpenAI-compatible APIs).
package converter

import (
	"github.com/sashabaranov/go-openai"
	"google.golang.org/genai"
)

// ContentToMessages converts a slice of genai.Content to OpenAI chat messages.
func ContentToMessages(contents []*genai.Content) []openai.ChatCompletionMessage {
	messages := make([]openai.ChatCompletionMessage, 0, len(contents))

	for _, content := range contents {
		msg := openai.ChatCompletionMessage{
			Role: convertRole(content.Role),
		}

		// Extract text from parts
		var text string
		for _, part := range content.Parts {
			if part.Text != "" {
				text += part.Text
			}
			// TODO: Handle function calls, images, etc.
		}
		msg.Content = text

		messages = append(messages, msg)
	}

	return messages
}

// convertRole maps genai roles to OpenAI roles.
func convertRole(role string) string {
	switch role {
	case "user":
		return openai.ChatMessageRoleUser
	case "model":
		return openai.ChatMessageRoleAssistant
	default:
		return role
	}
}

// ResponseToLLMResponse converts an OpenAI response to genai Content.
func ResponseToContent(resp openai.ChatCompletionResponse) *genai.Content {
	if len(resp.Choices) == 0 {
		return &genai.Content{Parts: []*genai.Part{}}
	}

	choice := resp.Choices[0]
	return &genai.Content{
		Role:  "model",
		Parts: []*genai.Part{{Text: choice.Message.Content}},
	}
}

// StreamChoiceToContent converts a streaming choice to genai Content.
func StreamChoiceToContent(choice openai.ChatCompletionStreamChoice) *genai.Content {
	if choice.Delta.Content == "" {
		return &genai.Content{Parts: []*genai.Part{}}
	}

	return &genai.Content{
		Role:  "model",
		Parts: []*genai.Part{{Text: choice.Delta.Content}},
	}
}

// MessageToContent converts a single OpenAI message to genai Content.
func MessageToContent(msg openai.ChatCompletionMessage) *genai.Content {
	return &genai.Content{
		Role:  msg.Role,
		Parts: []*genai.Part{{Text: msg.Content}},
	}
}

// TextToContent creates a genai.Content from a text string with the given role.
func TextToContent(text, role string) *genai.Content {
	return &genai.Content{
		Role:  role,
		Parts: []*genai.Part{{Text: text}},
	}
}

// ExtractText extracts all text from a genai.Content.
func ExtractText(content *genai.Content) string {
	var text string
	for _, part := range content.Parts {
		text += part.Text
	}
	return text
}
