// Package cli provides a simple CLI interface for the chatbot.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/fatih/color"
)

// Colors
var (
	userColor      = color.New(color.FgGreen, color.Bold)
	assistantColor = color.New(color.FgCyan, color.Bold)
	errorColor     = color.New(color.FgRed)
	systemColor    = color.New(color.FgHiBlack)
)

// CLI handles the command-line interface.
type CLI struct {
	rl        *readline.Instance
	modelName string
}

// New creates a new CLI.
func New(modelName string) (*CLI, error) {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "> ",
		HistoryFile:     "/tmp/chatbot_history.tmp",
		AutoComplete:    nil,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create readline: %w", err)
	}

	return &CLI{
		rl:        rl,
		modelName: modelName,
	}, nil
}

// PrintWelcome prints the welcome message.
func (c *CLI) PrintWelcome() {
	systemColor.Println("╭─────────────────────────────────────────╮")
	systemColor.Println("│  🤖 Chat with " + c.modelName)
	systemColor.Println("│  Type your message and press Enter")
	systemColor.Println("│  Type 'exit' or press Ctrl+D to quit")
	systemColor.Println("╰─────────────────────────────────────────╯")
	fmt.Println()
}

// PrintUser prints a user message.
func (c *CLI) PrintUser(msg string) {
	userColor.Print("You: ")
	fmt.Println(msg)
	fmt.Println()
}

// PrintAssistant prints an assistant message (streaming).
func (c *CLI) PrintAssistant(msg string) {
	assistantColor.Print("Assistant: ")
	fmt.Println(msg)
	fmt.Println()
}

// PrintAssistantStreaming starts streaming an assistant message.
// Returns a function to append chunks and a function to finish.
func (c *CLI) PrintAssistantStreaming() (append func(string), finish func()) {
	assistantColor.Print("Assistant: ")

	var full strings.Builder
	first := true

	append = func(chunk string) {
		full.WriteString(chunk)
		if first {
			first = false
		}
		fmt.Print(chunk)
	}

	finish = func() {
		fmt.Println()
		fmt.Println()
	}

	return append, finish
}

// PrintError prints an error message.
func (c *CLI) PrintError(err error) {
	errorColor.Printf("Error: %v\n\n", err)
}

// ReadLine reads a line of input.
func (c *CLI) ReadLine() (string, error) {
	line, err := c.rl.Readline()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// Close closes the CLI.
func (c *CLI) Close() error {
	return c.rl.Close()
}

// SetPrompt sets the input prompt.
func (c *CLI) SetPrompt(prompt string) {
	c.rl.SetPrompt(prompt)
}

// IsExitCommand checks if the input is an exit command.
func IsExitCommand(input string) bool {
	switch strings.ToLower(input) {
	case "exit", "quit", "q":
		return true
	default:
		return false
	}
}

// PrintGoodbye prints the goodbye message.
func PrintGoodbye() {
	systemColor.Println("\nGoodbye! 👋")
}

// Fprintf formats and prints to stderr.
func Fprintf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format, args...)
}

// Writer returns an io.Writer that prints to stdout.
func Writer() io.Writer {
	return os.Stdout
}
