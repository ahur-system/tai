package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage TAI configuration",
	Long: `Manage TAI (TerminalAI) configuration settings including providers,
models, and user preferences.

The configuration is stored in the ahur-system directory structure:
  ~/.config/ahur-system/tai/config.yaml

Examples:
  tai config show                    # Show current configuration
  tai config set provider openai     # Set default provider
  tai config set model gpt-4         # Set default model
  tai config get provider            # Get specific setting
  tai config init                    # Initialize configuration`,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Long:  "Display the current TAI configuration settings and their values.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("TAI Configuration:")
		fmt.Println("=================")

		if viper.ConfigFileUsed() != "" {
			fmt.Printf("Config file: %s\n", viper.ConfigFileUsed())
		} else {
			fmt.Println("Config file: Not found (using defaults)")
		}

		fmt.Printf("Default Provider: %s\n", viper.GetString("default_provider"))

		// Show current profile
		currentProfile := viper.GetString("current_profile")
		if currentProfile == "" {
			currentProfile = "default"
		}
		fmt.Printf("Current Profile: %s\n", currentProfile)

		// Show profile settings
		profileProvider := viper.GetString(fmt.Sprintf("profiles.%s.provider", currentProfile))
		profileModel := viper.GetString(fmt.Sprintf("profiles.%s.model", currentProfile))
		fmt.Printf("Profile Provider: %s\n", profileProvider)
		fmt.Printf("Profile Model: %s\n", profileModel)
		fmt.Printf("Verbose: %t\n", viper.GetBool("verbose"))

		fmt.Println("\nEnvironment variables:")
		fmt.Printf("  TAI_PROVIDER: %s\n", os.Getenv("TAI_PROVIDER"))
		fmt.Printf("  OPENAI_API_KEY: %s\n", maskAPIKey(os.Getenv("OPENAI_API_KEY")))
		fmt.Printf("  ANTHROPIC_API_KEY: %s\n", maskAPIKey(os.Getenv("ANTHROPIC_API_KEY")))
		fmt.Printf("  OPENROUTER_API_KEY: %s\n", maskAPIKey(os.Getenv("OPENROUTER_API_KEY")))
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a configuration key to a specific value.

Examples:
  tai config set provider openai
  tai config set model gpt-4
  tai config set verbose true`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		value := args[1]

		// Validate key according to proper config structure
		validKeys := map[string]bool{
			"default_provider": true,
			"verbose":          true,
		}

		// Allow profile settings
		if strings.HasPrefix(key, "profiles.") {
			validKeys[key] = true
		}

		if !validKeys[key] && !strings.HasPrefix(key, "profiles.") {
			fmt.Printf("Error: Invalid config key '%s'\n", key)
			fmt.Println("Valid keys: default_provider, verbose, profiles.<name>.provider, profiles.<name>.model")
			os.Exit(1)
		}

		// Convert string values to appropriate types
		switch key {
		case "verbose":
			if value == "true" {
				viper.Set(key, true)
			} else if value == "false" {
				viper.Set(key, false)
			} else {
				fmt.Printf("Error: verbose must be 'true' or 'false', got '%s'\n", value)
				os.Exit(1)
			}
		default:
			viper.Set(key, value)
		}

		// Ensure config directory exists
		if err := ensureConfigDir(); err != nil {
			fmt.Printf("Error creating config directory: %v\n", err)
			os.Exit(1)
		}

		// Write the updated config
		if err := viper.WriteConfig(); err != nil {
			// If WriteConfig fails, try WriteConfigAs with the default path
			home, _ := os.UserHomeDir()
			configPath := filepath.Join(home, ".config", "ahur-system", "tai", "config.yaml")
			if err := viper.WriteConfigAs(configPath); err != nil {
				fmt.Printf("Error writing config: %v\n", err)
				os.Exit(1)
			}
		}

		fmt.Printf("Set %s = %s\n", key, value)
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a configuration value",
	Long:  "Get the value of a specific configuration key.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		value := viper.GetString(key)
		if value == "" {
			fmt.Printf("%s is not set\n", key)
		} else {
			fmt.Printf("%s = %s\n", key, value)
		}
	},
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize TAI configuration",
	Long: `Initialize TAI configuration with default settings.

This creates the configuration directory and a basic config file with default values.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := ensureConfigDir(); err != nil {
			fmt.Printf("Error creating config directory: %v\n", err)
			os.Exit(1)
		}

		home, _ := os.UserHomeDir()
		configPath := filepath.Join(home, ".config", "ahur-system", "tai", "config.yaml")

		// Check if config already exists
		if _, err := os.Stat(configPath); err == nil {
			fmt.Printf("Configuration already exists at %s\n", configPath)
			return
		}

		// Create proper config structure according to context.md
		configData := map[string]interface{}{
			"default_provider": "openai",
			"profiles": map[string]interface{}{
				"default": map[string]interface{}{
					"provider": "openai",
					"model":    "gpt-4o",
				},
				"coding": map[string]interface{}{
					"provider": "anthropic",
					"model":    "claude-3-sonnet",
				},
				"local": map[string]interface{}{
					"provider": "ollama",
					"model":    "llama3.1:8b",
				},
			},
		}

		// Set the values in viper
		for key, value := range configData {
			viper.Set(key, value)
		}

		// Write the config
		if err := viper.WriteConfigAs(configPath); err != nil {
			fmt.Printf("Error creating config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Configuration initialized at %s\n", configPath)

		// Create providers directory
		providersDir := filepath.Join(home, ".config", "ahur-system", "tai", "providers")
		if err := os.MkdirAll(providersDir, 0755); err != nil {
			fmt.Printf("Warning: Could not create providers directory: %v\n", err)
		} else {
			// Create provider template files
			createProviderTemplates(providersDir)
		}

		fmt.Println("You can now configure your providers:")
		fmt.Println("  tai config set default_provider openai")
		fmt.Println("  tai providers list")
		fmt.Println("  export OPENAI_API_KEY=your_api_key_here")
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configInitCmd)
}

// createProviderTemplates creates basic provider configuration files
func createProviderTemplates(providersDir string) {
	templates := map[string]string{
		"openai.yaml": `name: "OpenAI"
base_url: "https://api.openai.com/v1"
api_key: "${OPENAI_API_KEY}"
request_format: "openai"
models: ["gpt-4o", "gpt-4", "gpt-3.5-turbo"]
headers:
  Authorization: "Bearer ${api_key}"
  Content-Type: "application/json"
`,
		"anthropic.yaml": `name: "Anthropic"
base_url: "https://api.anthropic.com/v1"
api_key: "${ANTHROPIC_API_KEY}"
request_format: "anthropic"
models: ["claude-3-sonnet-20240229", "claude-3-opus-20240229", "claude-3-haiku-20240307"]
headers:
  x-api-key: "${api_key}"
  anthropic-version: "2023-06-01"
  Content-Type: "application/json"
`,
		"openrouter.yaml": `name: "OpenRouter"
base_url: "https://openrouter.ai/api/v1"
api_key: "${OPENROUTER_API_KEY}"
request_format: "openai"
models: ["openai/gpt-4", "anthropic/claude-3-sonnet", "meta-llama/llama-3.1-70b-instruct"]
headers:
  Authorization: "Bearer ${api_key}"
  HTTP-Referer: "https://github.com/ahur-system/tai"
  Content-Type: "application/json"
`,
		"ollama.yaml": `name: "Ollama"
base_url: "http://localhost:11434"
api_key: ""
request_format: "ollama"
models: ["llama3.1:8b", "codellama:7b", "mistral:7b"]
headers:
  Content-Type: "application/json"
`,
	}

	for filename, content := range templates {
		filePath := filepath.Join(providersDir, filename)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			fmt.Printf("Warning: Could not create %s: %v\n", filename, err)
		}
	}

	fmt.Printf("Created provider templates in %s\n", providersDir)
}

// ensureConfigDir creates the config directory if it doesn't exist
func ensureConfigDir() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configDir := filepath.Join(home, ".config", "ahur-system", "tai")
	return os.MkdirAll(configDir, 0755)
}

// maskAPIKey masks an API key for display
func maskAPIKey(key string) string {
	if key == "" {
		return "(not set)"
	}
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}
