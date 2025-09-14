package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// profilesCmd represents the profiles command
var profilesCmd = &cobra.Command{
	Use:   "profiles",
	Short: "Manage configuration profiles",
	Long: `Manage TAI configuration profiles for different use cases.

Profiles allow you to switch between different provider and model combinations
quickly. For example, you might have a 'coding' profile with Claude, a 'default'
profile with GPT-4, and a 'local' profile with Ollama.

Examples:
  tai profiles list              # List available profiles
  tai profiles show default      # Show profile details
  tai profiles switch coding     # Switch to coding profile
  tai profiles create fast       # Create a new profile`,
}

var profilesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available profiles",
	Long:  "Display all configured profiles and their settings.",
	Run: func(cmd *cobra.Command, args []string) {
		listProfiles()
	},
}

var profilesShowCmd = &cobra.Command{
	Use:   "show <profile>",
	Short: "Show details for a specific profile",
	Long:  "Display detailed configuration for a specific profile.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		showProfile(args[0])
	},
}

var profilesSwitchCmd = &cobra.Command{
	Use:   "switch <profile>",
	Short: "Switch to a specific profile",
	Long:  "Change the current active profile.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		switchProfile(args[0])
	},
}

var profilesCreateCmd = &cobra.Command{
	Use:   "create <profile> <provider> <model>",
	Short: "Create a new profile",
	Long: `Create a new configuration profile with specified provider and model.

Examples:
  tai profiles create fast openai gpt-3.5-turbo
  tai profiles create coding anthropic claude-3-sonnet-20240229
  tai profiles create local ollama llama3.1:8b`,
	Args: cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		createProfile(args[0], args[1], args[2])
	},
}

var profilesDeleteCmd = &cobra.Command{
	Use:   "delete <profile>",
	Short: "Delete a profile",
	Long:  "Remove a configuration profile. The 'default' profile cannot be deleted.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		deleteProfile(args[0])
	},
}

func init() {
	rootCmd.AddCommand(profilesCmd)
	profilesCmd.AddCommand(profilesListCmd)
	profilesCmd.AddCommand(profilesShowCmd)
	profilesCmd.AddCommand(profilesSwitchCmd)
	profilesCmd.AddCommand(profilesCreateCmd)
	profilesCmd.AddCommand(profilesDeleteCmd)
}

// listProfiles displays all available profiles
func listProfiles() {
	fmt.Println("Available Profiles:")
	fmt.Println("==================")

	currentProfile := viper.GetString("current_profile")
	if currentProfile == "" {
		currentProfile = "default"
	}

	// Get all profiles from config
	profiles := viper.GetStringMap("profiles")
	if len(profiles) == 0 {
		fmt.Println("No profiles configured. Run 'tai config init' to create default profiles.")
		return
	}

	for profileName := range profiles {
		provider := viper.GetString(fmt.Sprintf("profiles.%s.provider", profileName))
		model := viper.GetString(fmt.Sprintf("profiles.%s.model", profileName))

		marker := "  "
		if profileName == currentProfile {
			marker = "* "
		}

		fmt.Printf("%s%-12s - Provider: %-12s Model: %s\n", marker, profileName, provider, model)
	}

	fmt.Printf("\nCurrent profile: %s\n", currentProfile)
	fmt.Println("Use 'tai profiles switch <name>' to change active profile")
}

// showProfile displays details for a specific profile
func showProfile(profileName string) {
	provider := viper.GetString(fmt.Sprintf("profiles.%s.provider", profileName))
	model := viper.GetString(fmt.Sprintf("profiles.%s.model", profileName))

	if provider == "" && model == "" {
		fmt.Printf("Profile '%s' not found\n", profileName)
		fmt.Println("Use 'tai profiles list' to see available profiles")
		return
	}

	currentProfile := viper.GetString("current_profile")
	if currentProfile == "" {
		currentProfile = "default"
	}

	fmt.Printf("Profile: %s\n", profileName)
	fmt.Printf("Provider: %s\n", provider)
	fmt.Printf("Model: %s\n", model)

	if profileName == currentProfile {
		fmt.Printf("Status: Active (current profile)\n")
	} else {
		fmt.Printf("Status: Available\n")
	}

	// Check if API key is configured for this provider
	apiKeyStatus := getProviderAPIKeyStatus(provider)
	fmt.Printf("API Key: %s\n", apiKeyStatus)
}

// switchProfile changes the current active profile
func switchProfile(profileName string) {
	// Check if profile exists
	provider := viper.GetString(fmt.Sprintf("profiles.%s.provider", profileName))
	if provider == "" {
		fmt.Printf("Profile '%s' not found\n", profileName)
		fmt.Println("Use 'tai profiles list' to see available profiles")
		fmt.Println("Or create it with 'tai profiles create <name> <provider> <model>'")
		return
	}

	// Set the current profile
	viper.Set("current_profile", profileName)

	// Save the configuration
	if err := viper.WriteConfig(); err != nil {
		fmt.Printf("Error saving configuration: %v\n", err)
		os.Exit(1)
	}

	model := viper.GetString(fmt.Sprintf("profiles.%s.model", profileName))
	fmt.Printf("Switched to profile '%s' (Provider: %s, Model: %s)\n", profileName, provider, model)
}

// createProfile creates a new configuration profile
func createProfile(profileName, provider, model string) {
	// Check if profile already exists
	existingProvider := viper.GetString(fmt.Sprintf("profiles.%s.provider", profileName))
	if existingProvider != "" {
		fmt.Printf("Profile '%s' already exists\n", profileName)
		fmt.Printf("Current settings: Provider: %s, Model: %s\n",
			existingProvider,
			viper.GetString(fmt.Sprintf("profiles.%s.model", profileName)))
		fmt.Println("Use 'tai profiles delete <name>' first if you want to recreate it")
		return
	}

	// Validate provider (basic check)
	validProviders := []string{"openai", "anthropic", "openrouter", "ollama"}
	isValidProvider := false
	for _, validProvider := range validProviders {
		if provider == validProvider {
			isValidProvider = true
			break
		}
	}

	if !isValidProvider {
		fmt.Printf("Warning: Provider '%s' is not a built-in provider\n", provider)
		fmt.Println("Built-in providers: openai, anthropic, openrouter, ollama")
		fmt.Println("You can still create this profile if you have a custom provider configured")
	}

	// Set the profile configuration
	viper.Set(fmt.Sprintf("profiles.%s.provider", profileName), provider)
	viper.Set(fmt.Sprintf("profiles.%s.model", profileName), model)

	// Save the configuration
	if err := viper.WriteConfig(); err != nil {
		fmt.Printf("Error saving configuration: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created profile '%s'\n", profileName)
	fmt.Printf("  Provider: %s\n", provider)
	fmt.Printf("  Model: %s\n", model)
	fmt.Printf("\nUse 'tai profiles switch %s' to activate this profile\n", profileName)
}

// deleteProfile removes a configuration profile
func deleteProfile(profileName string) {
	// Prevent deletion of default profile
	if profileName == "default" {
		fmt.Println("Error: Cannot delete the 'default' profile")
		return
	}

	// Check if profile exists
	provider := viper.GetString(fmt.Sprintf("profiles.%s.provider", profileName))
	if provider == "" {
		fmt.Printf("Profile '%s' not found\n", profileName)
		return
	}

	currentProfile := viper.GetString("current_profile")
	if currentProfile == profileName {
		fmt.Printf("Warning: You are about to delete the currently active profile '%s'\n", profileName)
		fmt.Println("The profile will be switched to 'default' after deletion")
		viper.Set("current_profile", "default")
	}

	// Remove the profile from configuration
	profiles := viper.GetStringMap("profiles")
	delete(profiles, profileName)
	viper.Set("profiles", profiles)

	// Save the configuration
	if err := viper.WriteConfig(); err != nil {
		fmt.Printf("Error saving configuration: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Deleted profile '%s'\n", profileName)
	if currentProfile == profileName {
		fmt.Println("Switched to 'default' profile")
	}
}

// getProviderAPIKeyStatus checks if API key is configured for a provider
func getProviderAPIKeyStatus(provider string) string {
	switch provider {
	case "openai":
		if os.Getenv("OPENAI_API_KEY") != "" {
			return "✅ Configured"
		}
		return "⚠️  Not configured (set OPENAI_API_KEY)"
	case "anthropic":
		if os.Getenv("ANTHROPIC_API_KEY") != "" {
			return "✅ Configured"
		}
		return "⚠️  Not configured (set ANTHROPIC_API_KEY)"
	case "openrouter":
		if os.Getenv("OPENROUTER_API_KEY") != "" {
			return "✅ Configured"
		}
		return "⚠️  Not configured (set OPENROUTER_API_KEY)"
	case "ollama":
		return "✅ No API key required (local)"
	default:
		// Check for custom provider API key
		apiKeyEnv := fmt.Sprintf("%s_API_KEY", provider)
		if os.Getenv(apiKeyEnv) != "" {
			return "✅ Configured"
		}
		return fmt.Sprintf("⚠️  Not configured (set %s)", apiKeyEnv)
	}
}
