package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/genai"

	"test-adk/chatbot/internal/cli"
	"test-adk/chatbot/internal/mistral"
)

const (
	appName      = "chatbot"
	defaultModel = "mistral-small-latest"
	instruction  = "You are a helpful, friendly assistant. Be concise and clear in your responses."
)

func main() {
	// Load API key from environment
	apiKey := os.Getenv("MISTRAL_API_KEY")
	if apiKey == "" {
		log.Fatal("MISTRAL_API_KEY environment variable is required")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Create Mistral model
	mistralModel, err := mistral.New(mistral.Config{
		APIKey: apiKey,
		Model:  defaultModel,
	})
	if err != nil {
		log.Fatalf("Failed to create Mistral model: %v", err)
	}

	// Create LLMAgent
	ag, err := llmagent.New(llmagent.Config{
		Name:        "chatbot",
		Description: "A conversational chatbot powered by Mistral",
		Model:       mistralModel,
		Instruction: instruction,
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	// Create session service
	sessionService := session.InMemoryService()

	// Create runner
	r, err := runner.New(runner.Config{
		AppName:        appName,
		Agent:          ag,
		SessionService: sessionService,
	})
	if err != nil {
		log.Fatalf("Failed to create runner: %v", err)
	}

	// Create a session
	sess, err := sessionService.Create(ctx, &session.CreateRequest{
		AppName: appName,
		UserID:  "user",
	})
	if err != nil {
		log.Fatalf("Failed to create session: %v", err)
	}

	// Create CLI
	c, err := cli.New(defaultModel)
	if err != nil {
		log.Fatalf("Failed to create CLI: %v", err)
	}
	defer c.Close()

	c.PrintWelcome()

	// Main loop
	for {
		// Read input
		input, err := c.ReadLine()
		if err != nil {
			// EOF (Ctrl+D) or other error
			break
		}

		// Check for exit
		if cli.IsExitCommand(input) {
			break
		}

		// Skip empty input
		if input == "" {
			continue
		}

		// Show user message
		c.PrintUser(input)

		// Create user message for ADK
		userMsg := genai.NewContentFromParts(
			[]*genai.Part{{Text: input}},
			genai.RoleUser,
		)

		// Stream the response
		appendChunk, finish := c.PrintAssistantStreaming()

		for event, err := range r.Run(
			ctx,
			"user",
			sess.Session.ID(),
			userMsg,
			agent.RunConfig{StreamingMode: agent.StreamingModeSSE},
		) {
			if err != nil {
				finish()
				c.PrintError(err)
				break
			}

			if event.Content != nil {
				for _, part := range event.Content.Parts {
					if part.Text != "" {
						appendChunk(part.Text)
					}
				}
			}

			if event.TurnComplete {
				break
			}
		}

		finish()
	}

	cli.PrintGoodbye()
}
