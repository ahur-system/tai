package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ahur-system/tai/pkg/ai"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// chatCmd represents the chat command
var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Start interactive chat mode with AI",
	Long: `Start an interactive chat session with your configured AI provider.

This command opens a conversational interface where you can ask questions
and get responses from your AI provider in real-time.

Examples:
  tai chat                    # Start interactive chat
  tai chat --provider openai  # Use specific provider
  tai chat --model gpt-4      # Use specific model`,
	Run: func(cmd *cobra.Command, args []string) {
		runChatMode()
	},
}

func init() {
	rootCmd.AddCommand(chatCmd)
}

// runChatMode starts the interactive chat session
func runChatMode() {
	provider := getCurrentProvider()
	model := getCurrentModel()

	fmt.Printf("TAI (TerminalAI) v%s - Interactive Chat Mode\n", getVersion())
	fmt.Printf("Provider: %s, Model: %s\n", provider, model)
	fmt.Println("Type 'exit', 'quit', or press Ctrl+C to end the session.")
	fmt.Println("Type 'help' for available commands.")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println()

	// Initialize AI client
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error: Could not get user home directory: %v\n", err)
		os.Exit(1)
	}
	configDir := filepath.Join(home, ".config", "ahur-system", "tai")

	registry := ai.NewProviderRegistry(configDir)
	client, err := registry.CreateClient(provider)
	if err != nil {
		fmt.Printf("Error: Failed to create AI client: %v\n", err)
		fmt.Printf("Make sure the provider '%s' is configured and API keys are set.\n", provider)
		fmt.Println("Use 'tai providers list' to check provider status.")
		os.Exit(1)
	}

	// Conversation history for context
	var messages []ai.ChatMessage

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("You: ")

		if !scanner.Scan() {
			// Handle Ctrl+C or EOF
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			continue
		}

		// Handle special commands
		switch strings.ToLower(input) {
		case "exit", "quit":
			fmt.Println("Goodbye! Thanks for using TAI.")
			return
		case "help":
			printChatHelp()
			continue
		case "status":
			printChatStatus(provider, model)
			continue
		case "clear":
			clearScreen()
			messages = []ai.ChatMessage{} // Clear conversation history
			continue
		case "reset":
			messages = []ai.ChatMessage{} // Reset conversation
			fmt.Println("Conversation history cleared.")
			continue
		}

		// Add user message to conversation
		messages = append(messages, ai.ChatMessage{
			Role:    "user",
			Content: input,
		})

		// Create chat request
		request := ai.ChatRequest{
			Messages:    messages,
			Model:       model,
			Temperature: 0.7,
			MaxTokens:   2048,
		}

		// Show thinking indicator
		fmt.Print("AI: ")

		// Make AI request with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		response, err := client.Chat(ctx, request)
		cancel()

		if err != nil {
			fmt.Printf("Error: %v\n", err)
			if strings.Contains(err.Error(), "unauthorized") || strings.Contains(err.Error(), "401") {
				fmt.Printf("Please check your API key for provider '%s'\n", provider)
			} else if strings.Contains(err.Error(), "connection") {
				fmt.Println("Connection error - please check your internet connection")
				if provider == "ollama" {
					fmt.Println("For Ollama, make sure it's running: ollama serve")
				}
			}
			fmt.Println()
			continue
		}

		// Display AI response
		if len(response.Choices) > 0 {
			aiResponse := response.Choices[0].Message.Content
			fmt.Println(aiResponse)

			// Add AI response to conversation history
			messages = append(messages, ai.ChatMessage{
				Role:    "assistant",
				Content: aiResponse,
			})
		} else {
			fmt.Println("No response received")
		}
		fmt.Println()
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading input: %v\n", err)
	}
}

// printChatHelp displays help information for chat mode
func printChatHelp() {
	fmt.Println("\nChat Mode Commands:")
	fmt.Println("  help     - Show this help message")
	fmt.Println("  status   - Show current provider and model")
	fmt.Println("  clear    - Clear the screen and conversation history")
	fmt.Println("  reset    - Reset conversation history")
	fmt.Println("  exit     - Exit chat mode")
	fmt.Println("  quit     - Exit chat mode")
	fmt.Println("\nSimply type your question or message to chat with the AI.")
	fmt.Println("The AI will remember your conversation history until you clear or reset.")
	fmt.Println()
}

// printChatStatus shows current configuration
func printChatStatus(provider, model string) {
	fmt.Println("\nCurrent Status:")
	fmt.Printf("  Provider: %s\n", provider)
	fmt.Printf("  Model: %s\n", model)
	fmt.Printf("  Version: %s\n", getVersion())

	// Show current profile
	currentProfile := viper.GetString("current_profile")
	if currentProfile == "" {
		currentProfile = "default"
	}
	fmt.Printf("  Profile: %s\n", currentProfile)

	// Check for API key (masked)
	var apiKeyStatus string
	switch provider {
	case "openai":
		if os.Getenv("OPENAI_API_KEY") != "" {
			apiKeyStatus = "Set"
		} else {
			apiKeyStatus = "Not set"
		}
	case "anthropic":
		if os.Getenv("ANTHROPIC_API_KEY") != "" {
			apiKeyStatus = "Set"
		} else {
			apiKeyStatus = "Not set"
		}
	case "openrouter":
		if os.Getenv("OPENROUTER_API_KEY") != "" {
			apiKeyStatus = "Set"
		} else {
			apiKeyStatus = "Not set"
		}
	case "ollama":
		apiKeyStatus = "Not required (local)"
	default:
		apiKeyStatus = "Unknown provider"
	}

	fmt.Printf("  API Key: %s\n", apiKeyStatus)
	fmt.Println()
}

// clearScreen clears the terminal screen
func clearScreen() {
	fmt.Print("\033[2J\033[H")
}
