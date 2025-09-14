package ai

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ProviderRegistry manages loading and caching of provider configurations
type ProviderRegistry struct {
	providers map[string]*Provider
	configDir string
}

// NewProviderRegistry creates a new provider registry
func NewProviderRegistry(configDir string) *ProviderRegistry {
	return &ProviderRegistry{
		providers: make(map[string]*Provider),
		configDir: configDir,
	}
}

// LoadProvider loads a provider configuration by name
func (r *ProviderRegistry) LoadProvider(name string) (*Provider, error) {
	// Check cache first
	if provider, exists := r.providers[name]; exists {
		return provider, nil
	}

	// Look for provider config file
	configPaths := []string{
		filepath.Join(r.configDir, "providers", name+".yaml"),
		filepath.Join(r.configDir, "providers", name+".yml"),
		filepath.Join("/etc/ahur-system/tai/providers", name+".yaml"),
		filepath.Join("/etc/ahur-system/tai/providers", name+".yml"),
	}

	var provider *Provider
	var err error

	for _, configPath := range configPaths {
		provider, err = r.loadProviderFromFile(configPath)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load provider config from %s: %w", configPath, err)
		}
	}

	if provider == nil {
		return nil, fmt.Errorf("provider '%s' not found in any config directory", name)
	}

	// Validate provider configuration
	if err := r.validateProvider(provider); err != nil {
		return nil, fmt.Errorf("invalid provider configuration for '%s': %w", name, err)
	}

	// Process API key from environment if needed
	provider.APIKey = r.expandEnvironmentVariables(provider.APIKey)

	// Cache the provider
	r.providers[name] = provider

	return provider, nil
}

// LoadAllProviders loads all provider configurations from the providers directory
func (r *ProviderRegistry) LoadAllProviders() (map[string]*Provider, error) {
	providersDir := filepath.Join(r.configDir, "providers")

	// Check if providers directory exists
	if _, err := os.Stat(providersDir); os.IsNotExist(err) {
		return r.providers, nil // Return empty map if no providers directory
	}

	err := filepath.WalkDir(providersDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		// Only process YAML files
		if !strings.HasSuffix(strings.ToLower(path), ".yaml") && !strings.HasSuffix(strings.ToLower(path), ".yml") {
			return nil
		}

		// Extract provider name from filename
		filename := d.Name()
		providerName := strings.TrimSuffix(strings.TrimSuffix(filename, ".yaml"), ".yml")

		// Load the provider
		provider, loadErr := r.loadProviderFromFile(path)
		if loadErr != nil {
			fmt.Printf("Warning: Failed to load provider '%s': %v\n", providerName, loadErr)
			return nil // Continue processing other files
		}

		// Validate provider
		if validateErr := r.validateProvider(provider); validateErr != nil {
			fmt.Printf("Warning: Invalid provider configuration for '%s': %v\n", providerName, validateErr)
			return nil
		}

		// Process API key from environment
		provider.APIKey = r.expandEnvironmentVariables(provider.APIKey)

		// Cache the provider
		r.providers[providerName] = provider

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan providers directory: %w", err)
	}

	return r.providers, nil
}

// GetProvider returns a cached provider or loads it if not cached
func (r *ProviderRegistry) GetProvider(name string) (*Provider, error) {
	if provider, exists := r.providers[name]; exists {
		return provider, nil
	}
	return r.LoadProvider(name)
}

// ListProviders returns the names of all available providers
func (r *ProviderRegistry) ListProviders() []string {
	var names []string
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}

// CreateClient creates a new AI client for the specified provider
func (r *ProviderRegistry) CreateClient(providerName string) (AIClient, error) {
	provider, err := r.GetProvider(providerName)
	if err != nil {
		return nil, err
	}

	config := DefaultConfig()
	return NewHTTPClient(provider, config), nil
}

// loadProviderFromFile loads a provider configuration from a YAML file
func (r *ProviderRegistry) loadProviderFromFile(configPath string) (*Provider, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var provider Provider
	if err := yaml.Unmarshal(data, &provider); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return &provider, nil
}

// validateProvider validates a provider configuration
func (r *ProviderRegistry) validateProvider(provider *Provider) error {
	if provider.Name == "" {
		return fmt.Errorf("provider name is required")
	}

	if provider.BaseURL == "" {
		return fmt.Errorf("base_url is required")
	}

	if provider.RequestFormat == "" {
		return fmt.Errorf("request_format is required")
	}

	// Validate request format
	validFormats := []string{"openai", "anthropic", "ollama"}
	isValidFormat := false
	for _, format := range validFormats {
		if provider.RequestFormat == format {
			isValidFormat = true
			break
		}
	}

	if !isValidFormat {
		return fmt.Errorf("invalid request_format '%s', must be one of: %s",
			provider.RequestFormat, strings.Join(validFormats, ", "))
	}

	// Validate that at least one model is specified
	if len(provider.Models) == 0 {
		return fmt.Errorf("at least one model must be specified")
	}

	// For non-ollama providers, API key is required
	if provider.RequestFormat != "ollama" && provider.APIKey == "" {
		return fmt.Errorf("api_key is required for non-local providers")
	}

	return nil
}

// expandEnvironmentVariables expands environment variables in strings
func (r *ProviderRegistry) expandEnvironmentVariables(value string) string {
	if value == "" {
		return value
	}

	// Handle ${VARIABLE_NAME} format
	if strings.HasPrefix(value, "${") && strings.HasSuffix(value, "}") {
		envVar := value[2 : len(value)-1]
		return os.Getenv(envVar)
	}

	// Handle other variable formats as needed
	replacements := map[string]string{
		"${OPENAI_API_KEY}":     os.Getenv("OPENAI_API_KEY"),
		"${ANTHROPIC_API_KEY}":  os.Getenv("ANTHROPIC_API_KEY"),
		"${OPENROUTER_API_KEY}": os.Getenv("OPENROUTER_API_KEY"),
	}

	for placeholder, envValue := range replacements {
		value = strings.ReplaceAll(value, placeholder, envValue)
	}

	return value
}

// RefreshProvider reloads a provider configuration from disk
func (r *ProviderRegistry) RefreshProvider(name string) error {
	// Remove from cache
	delete(r.providers, name)

	// Reload from disk
	_, err := r.LoadProvider(name)
	return err
}

// GetDefaultConfigDir returns the default configuration directory
func GetDefaultConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "/tmp/tai" // Fallback
	}
	return filepath.Join(home, ".config", "ahur-system", "tai")
}

// GetProviderConfigPath returns the full path to a provider configuration file
func (r *ProviderRegistry) GetProviderConfigPath(name string) string {
	return filepath.Join(r.configDir, "providers", name+".yaml")
}

// ProviderExists checks if a provider configuration exists
func (r *ProviderRegistry) ProviderExists(name string) bool {
	configPath := r.GetProviderConfigPath(name)
	_, err := os.Stat(configPath)
	return err == nil
}
