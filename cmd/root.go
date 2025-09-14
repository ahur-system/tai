package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "tai",
	Short: "TAI (TerminalAI) - AI-powered terminal assistance",
	Long: `TAI (TerminalAI) is a cross-platform CLI tool that provides AI-powered
terminal assistance and automation. Built as a single binary with extensible
AI provider support.

Examples:
  tai chat                    # Start interactive chat mode
  tai ask "how to list files" # Ask a quick question
  tai config show            # Show current configuration
  tai providers list         # List available AI providers`,
	Version: getVersion(),
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.config/ahur-system/tai/config.yaml)")
	rootCmd.PersistentFlags().StringP("provider", "p", "", "AI provider to use (overrides config)")
	rootCmd.PersistentFlags().StringP("model", "m", "", "model to use (overrides config)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")

	// Bind flags to viper
	viper.BindPFlag("override_provider", rootCmd.PersistentFlags().Lookup("provider"))
	viper.BindPFlag("override_model", rootCmd.PersistentFlags().Lookup("model"))
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in ahur-system directory structure
		configDir := fmt.Sprintf("%s/.config/ahur-system/tai", home)
		viper.AddConfigPath(configDir)
		viper.AddConfigPath("/etc/ahur-system/tai") // System config
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// Environment variables
	viper.SetEnvPrefix("TAI")
	viper.AutomaticEnv()

	// Read in environment variables that match
	viper.BindEnv("override_provider", "TAI_PROVIDER")
	viper.BindEnv("current_profile", "TAI_PROFILE")
	viper.BindEnv("openai.api_key", "OPENAI_API_KEY")
	viper.BindEnv("anthropic.api_key", "ANTHROPIC_API_KEY")
	viper.BindEnv("openrouter.api_key", "OPENROUTER_API_KEY")

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		if viper.GetBool("verbose") {
			fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
		}
	}
}

// getVersion returns the version from main package
func getVersion() string {
	return "0.1.0"
}

// getCurrentProvider returns the current provider based on config hierarchy
func getCurrentProvider() string {
	// 1. Check for command line override
	if provider := viper.GetString("override_provider"); provider != "" {
		return provider
	}

	// 2. Check for environment override
	if provider := viper.GetString("TAI_PROVIDER"); provider != "" {
		return provider
	}

	// 3. Get current profile (default to "default")
	currentProfile := viper.GetString("current_profile")
	if currentProfile == "" {
		currentProfile = "default"
	}

	// 4. Get provider from current profile
	profileProvider := viper.GetString(fmt.Sprintf("profiles.%s.provider", currentProfile))
	if profileProvider != "" {
		return profileProvider
	}

	// 5. Fall back to default_provider
	defaultProvider := viper.GetString("default_provider")
	if defaultProvider != "" {
		return defaultProvider
	}

	// 6. Final fallback
	return "openai"
}

// getCurrentModel returns the current model based on config hierarchy
func getCurrentModel() string {
	// 1. Check for command line override
	if model := viper.GetString("override_model"); model != "" {
		return model
	}

	// 2. Get current profile (default to "default")
	currentProfile := viper.GetString("current_profile")
	if currentProfile == "" {
		currentProfile = "default"
	}

	// 3. Get model from current profile
	profileModel := viper.GetString(fmt.Sprintf("profiles.%s.model", currentProfile))
	if profileModel != "" {
		return profileModel
	}

	// 4. Final fallback
	return "gpt-4o"
}
