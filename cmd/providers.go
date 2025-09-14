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
)

// providersCmd represents the providers command
var providersCmd = &cobra.Command{
	Use:   "providers",
	Short: "Manage AI providers",
	Long: `Manage AI providers for TAI (TerminalAI).

Providers are configured through YAML files in the providers directory:
  ~/.config/ahur-system/tai/providers/

Each provider defines connection settings, API endpoints, and available models.

Examples:
  tai providers list           # List all available providers
  tai providers show openai    # Show details for a specific provider
  tai providers test openai    # Test connection to a provider
  tai providers templates      # Show available provider templates`,
}

var providersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available AI providers",
	Long:  "List all configured AI providers and their status.",
	Run: func(cmd *cobra.Command, args []string) {
		listProviders()
	},
}

var providersShowCmd = &cobra.Command{
	Use:   "show <provider>",
	Short: "Show details for a specific provider",
	Long:  "Display detailed information about a specific AI provider configuration.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		showProvider(args[0])
	},
}

var providersTestCmd = &cobra.Command{
	Use:   "test <provider>",
	Short: "Test connection to a provider",
	Long:  "Test the connection and authentication with a specific AI provider.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		testProvider(args[0])
	},
}

var providersTemplatesCmd = &cobra.Command{
	Use:   "templates",
	Short: "Show available provider templates",
	Long: `Show built-in provider templates that can be used as starting points
for configuring new providers.

Templates include:
  - OpenAI (GPT models)
  - Anthropic (Claude models)
  - OpenRouter (Multiple providers)
  - Ollama (Local models)`,
	Run: func(cmd *cobra.Command, args []string) {
		showTemplates()
	},
}

func init() {
	rootCmd.AddCommand(providersCmd)
	providersCmd.AddCommand(providersListCmd)
	providersCmd.AddCommand(providersShowCmd)
	providersCmd.AddCommand(providersTestCmd)
	providersCmd.AddCommand(providersTemplatesCmd)
}

// listProviders lists all configured providers
func listProviders() {
	fmt.Println("Available AI Providers:")
	fmt.Println("======================")

	// Check for built-in/default providers
	builtinProviders := []string{"openai", "anthropic", "openrouter", "ollama"}

	fmt.Println("\nBuilt-in providers:")
	for _, provider := range builtinProviders {
		status := getProviderStatus(provider)
		fmt.Printf("  %-15s - %s\n", provider, status)
	}

	// Check for custom providers in config directory
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error getting home directory: %v\n", err)
		return
	}

	providersDir := filepath.Join(home, ".config", "ahur-system", "tai", "providers")
	if _, err := os.Stat(providersDir); os.IsNotExist(err) {
		fmt.Println("\nNo custom providers configured.")
		fmt.Printf("Provider directory: %s\n", providersDir)
		return
	}

	files, err := os.ReadDir(providersDir)
	if err != nil {
		fmt.Printf("Error reading providers directory: %v\n", err)
		return
	}

	customProviders := make([]string, 0)
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".yaml") {
			providerName := strings.TrimSuffix(file.Name(), ".yaml")
			customProviders = append(customProviders, providerName)
		}
	}

	if len(customProviders) > 0 {
		fmt.Println("\nCustom providers:")
		for _, provider := range customProviders {
			status := getProviderStatus(provider)
			fmt.Printf("  %-15s - %s\n", provider, status)
		}
	} else {
		fmt.Println("\nNo custom providers configured.")
	}

	fmt.Printf("\nProvider directory: %s\n", providersDir)
	fmt.Println("\nUse 'tai providers show <name>' for details")
	fmt.Println("Use 'tai providers templates' to see available templates")
}

// showProvider shows details for a specific provider
func showProvider(providerName string) {
	fmt.Printf("Provider Details: %s\n", providerName)
	fmt.Println(strings.Repeat("=", len(providerName)+18))

	status := getProviderStatus(providerName)
	fmt.Printf("Status: %s\n", status)

	// Check if it's a built-in provider
	builtinProviders := map[string]string{
		"openai":     "OpenAI GPT models (gpt-4, gpt-3.5-turbo)",
		"anthropic":  "Anthropic Claude models (claude-3-sonnet, claude-3-opus)",
		"openrouter": "Multiple providers through OpenRouter API",
		"ollama":     "Local models through Ollama",
	}

	if description, isBuiltin := builtinProviders[providerName]; isBuiltin {
		fmt.Printf("Type: Built-in provider\n")
		fmt.Printf("Description: %s\n", description)

		// Show API key status
		apiKeyEnv := strings.ToUpper(providerName) + "_API_KEY"
		if providerName == "openai" {
			apiKeyEnv = "OPENAI_API_KEY"
		} else if providerName == "anthropic" {
			apiKeyEnv = "ANTHROPIC_API_KEY"
		} else if providerName == "openrouter" {
			apiKeyEnv = "OPENROUTER_API_KEY"
		}

		if os.Getenv(apiKeyEnv) != "" {
			fmt.Printf("API Key: Configured (%s)\n", apiKeyEnv)
		} else {
			fmt.Printf("API Key: Not configured (%s)\n", apiKeyEnv)
			fmt.Printf("  Set with: export %s=your_api_key_here\n", apiKeyEnv)
		}
	} else {
		// Check for custom provider configuration
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		configPath := filepath.Join(home, ".config", "ahur-system", "tai", "providers", providerName+".yaml")
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			fmt.Printf("Error: Provider '%s' not found\n", providerName)
			fmt.Println("\nAvailable providers:")
			listProviders()
			return
		}

		fmt.Printf("Type: Custom provider\n")
		fmt.Printf("Config file: %s\n", configPath)
		fmt.Println("Note: Custom provider parsing will be implemented in version 0.1.0")
	}

	fmt.Printf("\nUse 'tai providers test %s' to test the connection\n", providerName)
}

// testProvider tests connection to a specific provider
func testProvider(providerName string) {
	fmt.Printf("Testing connection to provider: %s\n", providerName)
	fmt.Println(strings.Repeat("-", 35+len(providerName)))

	// Get configuration directory
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("❌ Error: Could not get user home directory: %v\n", err)
		return
	}
	configDir := filepath.Join(home, ".config", "ahur-system", "tai")

	// Create provider registry and load provider
	registry := ai.NewProviderRegistry(configDir)
	client, err := registry.CreateClient(providerName)
	if err != nil {
		fmt.Printf("❌ Failed to create client: %v\n", err)

		// Provide helpful error messages
		if strings.Contains(err.Error(), "not found") {
			fmt.Printf("Provider '%s' configuration not found\n", providerName)
			fmt.Printf("Available providers: %v\n", registry.ListProviders())
		} else if strings.Contains(err.Error(), "api_key is required") {
			fmt.Printf("API key not configured for provider '%s'\n", providerName)

			apiKeyEnv := strings.ToUpper(providerName) + "_API_KEY"
			if providerName == "openai" {
				apiKeyEnv = "OPENAI_API_KEY"
			} else if providerName == "anthropic" {
				apiKeyEnv = "ANTHROPIC_API_KEY"
			} else if providerName == "openrouter" {
				apiKeyEnv = "OPENROUTER_API_KEY"
			}

			fmt.Printf("Please set: export %s=your_api_key_here\n", apiKeyEnv)
		}
		return
	}

	provider := client.GetProvider()
	fmt.Printf("✅ Provider configuration loaded\n")
	fmt.Printf("   Name: %s\n", provider.Name)
	fmt.Printf("   Base URL: %s\n", provider.BaseURL)
	fmt.Printf("   Format: %s\n", provider.RequestFormat)
	fmt.Printf("   Models: %d available\n", len(provider.Models))

	// Test API key configuration
	if provider.RequestFormat != "ollama" {
		if provider.APIKey == "" {
			fmt.Printf("⚠️  API key not set\n")
			return
		}
		fmt.Printf("✅ API key configured\n")
	} else {
		fmt.Printf("✅ No API key required (local provider)\n")
	}

	// Test actual connection
	fmt.Printf("⏳ Testing connection...\n")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = client.Test(ctx)
	if err != nil {
		fmt.Printf("❌ Connection test failed: %v\n", err)

		// Provide helpful error messages based on error type
		if strings.Contains(err.Error(), "unauthorized") || strings.Contains(err.Error(), "401") {
			fmt.Printf("   This appears to be an authentication error\n")
			fmt.Printf("   Please verify your API key is correct and has sufficient credits\n")
		} else if strings.Contains(err.Error(), "connection refused") {
			fmt.Printf("   Cannot connect to the API endpoint\n")
			if providerName == "ollama" {
				fmt.Printf("   Make sure Ollama is running: ollama serve\n")
			} else {
				fmt.Printf("   Please check your internet connection\n")
			}
		} else if strings.Contains(err.Error(), "timeout") {
			fmt.Printf("   Request timed out - the service may be slow or unavailable\n")
		}
		return
	}

	fmt.Printf("✅ Connection test successful\n")
	fmt.Printf("🎉 Provider '%s' is ready to use\n", providerName)

	// Show example usage
	fmt.Printf("\nExample usage:\n")
	fmt.Printf("  tai config set default_provider %s\n", providerName)
	if len(provider.Models) > 0 {
		fmt.Printf("  tai ask --model %s \"Your question here\"\n", provider.Models[0])
	}
}

// showTemplates displays available provider templates
func showTemplates() {
	fmt.Println("Available Provider Templates:")
	fmt.Println("============================")

	templates := map[string]string{
		"openai": `OpenAI Provider Template:
  Base URL: https://api.openai.com/v1
  Models: gpt-4, gpt-4-turbo, gpt-3.5-turbo
  API Key: OPENAI_API_KEY environment variable`,

		"anthropic": `Anthropic Provider Template:
  Base URL: https://api.anthropic.com/v1
  Models: claude-3-sonnet, claude-3-opus, claude-3-haiku
  API Key: ANTHROPIC_API_KEY environment variable`,

		"openrouter": `OpenRouter Provider Template:
  Base URL: https://openrouter.ai/api/v1
  Models: Multiple providers (anthropic/claude-3-sonnet, openai/gpt-4)
  API Key: OPENROUTER_API_KEY environment variable`,

		"ollama": `Ollama Provider Template:
  Base URL: http://localhost:11434
  Models: Local models (llama2, codellama, mistral)
  API Key: Not required (local installation)`,
	}

	for name, template := range templates {
		fmt.Printf("\n%s:\n", strings.ToUpper(name))
		fmt.Printf("%s\n", template)
	}

	fmt.Println("\nNote: Provider template installation will be available in version 0.1.0")
	fmt.Println("Templates will be automatically created in ~/.config/ahur-system/tai/providers/")
}

// getProviderStatus returns the status of a provider
func getProviderStatus(provider string) string {
	if isAPIKeyConfigured(provider) {
		return "✅ Configured"
	}

	// Special case for ollama (local, no API key needed)
	if provider == "ollama" {
		return "🔧 Local (no API key required)"
	}

	return "⚠️  API key not set"
}
