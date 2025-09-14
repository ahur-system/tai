package cmd

import (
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

// askCmd represents the ask command
var askCmd = &cobra.Command{
	Use:   "ask <question>",
	Short: "Ask a one-time question to the AI",
	Long: `Ask a single question to your configured AI provider and get a response.

This is useful for quick queries without starting an interactive chat session.

Examples:
  tai ask "How do I list files in Linux?"
  tai ask "What is the difference between git merge and rebase?"
  tai ask --provider anthropic "Explain recursion in programming"`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		question := strings.Join(args, " ")
		runAskMode(question)
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
}

// runAskMode handles a single question to the AI
func runAskMode(question string) {
	provider := getCurrentProvider()
	model := getCurrentModel()

	if viper.GetBool("verbose") {
		fmt.Printf("TAI v%s - Provider: %s, Model: %s\n", getVersion(), provider, model)
		fmt.Println(strings.Repeat("-", 40))
	}

	fmt.Printf("Question: %s\n\n", question)

	// Get configuration directory
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error: Could not get user home directory: %v\n", err)
		os.Exit(1)
	}
	configDir := filepath.Join(home, ".config", "ahur-system", "tai")

	// Create provider registry and load provider
	registry := ai.NewProviderRegistry(configDir)
	client, err := registry.CreateClient(provider)
	if err != nil {
		fmt.Printf("Error: Failed to create AI client: %v\n", err)
		fmt.Printf("Make sure the provider '%s' is configured and API keys are set.\n", provider)
		if viper.GetBool("verbose") {
			fmt.Printf("Config directory: %s\n", configDir)
		}
		os.Exit(1)
	}

	// Create chat request
	messages := []ai.ChatMessage{
		{Role: "user", Content: question},
	}

	request := ai.ChatRequest{
		Messages:    messages,
		Model:       model,
		Temperature: 0.7,
		MaxTokens:   2048,
	}

	// Make the AI request
	if viper.GetBool("verbose") {
		fmt.Println("Sending request to AI provider...")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	response, err := client.Chat(ctx, request)
	if err != nil {
		fmt.Printf("Error: AI request failed: %v\n", err)

		// Provide helpful error messages
		if strings.Contains(err.Error(), "unauthorized") || strings.Contains(err.Error(), "401") {
			fmt.Println("\nThis appears to be an authentication error. Please check:")
			fmt.Printf("1. Your API key is set correctly for provider '%s'\n", provider)
			switch provider {
			case "openai":
				fmt.Println("   export OPENAI_API_KEY=your_api_key_here")
			case "anthropic":
				fmt.Println("   export ANTHROPIC_API_KEY=your_api_key_here")
			case "openrouter":
				fmt.Println("   export OPENROUTER_API_KEY=your_api_key_here")
			}
			fmt.Println("2. The API key is valid and has sufficient credits")
		} else if strings.Contains(err.Error(), "connection") {
			fmt.Println("\nThis appears to be a connection error. Please check:")
			fmt.Println("1. Your internet connection")
			fmt.Println("2. The provider's service is available")
			if provider == "ollama" {
				fmt.Println("3. Ollama is running locally (ollama serve)")
			}
		}
		os.Exit(1)
	}

	// Display the AI response
	if len(response.Choices) > 0 {
		fmt.Println("AI Response:")
		fmt.Println(response.Choices[0].Message.Content)

		if viper.GetBool("verbose") {
			fmt.Printf("\nModel: %s\n", response.Model)
			if response.Usage.TotalTokens > 0 {
				fmt.Printf("Tokens: %d (prompt: %d, completion: %d)\n",
					response.Usage.TotalTokens,
					response.Usage.PromptTokens,
					response.Usage.CompletionTokens)
			}
		}
	} else {
		fmt.Println("AI Response: No response received")
	}
}

// isAPIKeyConfigured checks if an API key is set for the given provider
func isAPIKeyConfigured(provider string) bool {
	switch provider {
	case "openai":
		return os.Getenv("OPENAI_API_KEY") != ""
	case "anthropic":
		return os.Getenv("ANTHROPIC_API_KEY") != ""
	case "openrouter":
		return os.Getenv("OPENROUTER_API_KEY") != ""
	case "ollama":
		return true // Ollama doesn't require an API key (local)
	default:
		// For custom providers, check for PROVIDER_API_KEY pattern
		envVar := strings.ToUpper(provider) + "_API_KEY"
		return os.Getenv(envVar) != ""
	}
}
