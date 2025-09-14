package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// HTTPClient wraps http.Client with retry logic and error handling
type HTTPClient struct {
	client     *http.Client
	config     *Config
	provider   *Provider
	httpClient *http.Client
}

// NewHTTPClient creates a new HTTP client for AI providers
func NewHTTPClient(provider *Provider, config *Config) *HTTPClient {
	if config == nil {
		config = DefaultConfig()
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	return &HTTPClient{
		client:     httpClient,
		config:     config,
		provider:   provider,
		httpClient: httpClient,
	}
}

// Chat sends a chat completion request to the AI provider
func (c *HTTPClient) Chat(ctx context.Context, request ChatRequest) (*ChatResponse, error) {
	switch c.provider.RequestFormat {
	case "openai":
		return c.chatOpenAI(ctx, request)
	case "anthropic":
		return c.chatAnthropic(ctx, request)
	case "ollama":
		return c.chatOllama(ctx, request)
	default:
		return nil, fmt.Errorf("unsupported request format: %s", c.provider.RequestFormat)
	}
}

// GetModels returns the list of available models
func (c *HTTPClient) GetModels(ctx context.Context) ([]string, error) {
	return c.provider.Models, nil
}

// Test tests the connection to the provider
func (c *HTTPClient) Test(ctx context.Context) error {
	switch c.provider.RequestFormat {
	case "openai":
		return c.testOpenAI(ctx)
	case "anthropic":
		return c.testAnthropic(ctx)
	case "ollama":
		return c.testOllama(ctx)
	default:
		return fmt.Errorf("unsupported request format: %s", c.provider.RequestFormat)
	}
}

// GetProvider returns the provider configuration
func (c *HTTPClient) GetProvider() *Provider {
	return c.provider
}

// chatOpenAI handles OpenAI-format chat requests
func (c *HTTPClient) chatOpenAI(ctx context.Context, request ChatRequest) (*ChatResponse, error) {
	url := c.provider.BaseURL + "/chat/completions"

	// Set default values if not provided
	if request.Temperature == 0 {
		request.Temperature = 0.7
	}
	if request.MaxTokens == 0 {
		request.MaxTokens = 2048
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.makeRequest(ctx, "POST", url, jsonData)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp.StatusCode, body)
	}

	var response ChatResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &response, nil
}

// chatAnthropic handles Anthropic-format chat requests
func (c *HTTPClient) chatAnthropic(ctx context.Context, request ChatRequest) (*ChatResponse, error) {
	url := c.provider.BaseURL + "/messages"

	// Convert to Anthropic format
	anthropicReq := AnthropicRequest{
		Model:       request.Model,
		MaxTokens:   request.MaxTokens,
		Messages:    request.Messages,
		Temperature: request.Temperature,
	}

	if anthropicReq.MaxTokens == 0 {
		anthropicReq.MaxTokens = 4096
	}
	if anthropicReq.Temperature == 0 {
		anthropicReq.Temperature = 0.7
	}

	jsonData, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.makeRequest(ctx, "POST", url, jsonData)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp.StatusCode, body)
	}

	var anthropicResp AnthropicResponse
	if err := json.Unmarshal(body, &anthropicResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Convert Anthropic response to OpenAI format for consistency
	response := &ChatResponse{
		ID:      anthropicResp.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   anthropicResp.Model,
		Choices: []struct {
			Index   int `json:"index"`
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		}{
			{
				Index: 0,
				Message: struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				}{
					Role:    "assistant",
					Content: anthropicResp.Content[0].Text,
				},
				FinishReason: anthropicResp.StopReason,
			},
		},
		Usage: struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		}{
			PromptTokens:     anthropicResp.Usage.InputTokens,
			CompletionTokens: anthropicResp.Usage.OutputTokens,
			TotalTokens:      anthropicResp.Usage.InputTokens + anthropicResp.Usage.OutputTokens,
		},
	}

	return response, nil
}

// chatOllama handles Ollama-format chat requests
func (c *HTTPClient) chatOllama(ctx context.Context, request ChatRequest) (*ChatResponse, error) {
	url := c.provider.BaseURL + "/api/generate"

	// Convert chat messages to a single prompt
	prompt := c.formatOllamaPrompt(request.Messages)

	ollamaReq := OllamaRequest{
		Model:  request.Model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(ollamaReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.makeRequest(ctx, "POST", url, jsonData)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp.StatusCode, body)
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Convert Ollama response to OpenAI format for consistency
	response := &ChatResponse{
		ID:      fmt.Sprintf("ollama-%d", time.Now().Unix()),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   ollamaResp.Model,
		Choices: []struct {
			Index   int `json:"index"`
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		}{
			{
				Index: 0,
				Message: struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				}{
					Role:    "assistant",
					Content: ollamaResp.Response,
				},
				FinishReason: "stop",
			},
		},
	}

	return response, nil
}

// formatOllamaPrompt converts chat messages to Ollama prompt format
func (c *HTTPClient) formatOllamaPrompt(messages []ChatMessage) string {
	var prompt strings.Builder

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			prompt.WriteString("System: " + msg.Content + "\n\n")
		case "user":
			prompt.WriteString("User: " + msg.Content + "\n\n")
		case "assistant":
			prompt.WriteString("Assistant: " + msg.Content + "\n\n")
		}
	}

	prompt.WriteString("Assistant: ")
	return prompt.String()
}

// makeRequest makes an HTTP request with retry logic
func (c *HTTPClient) makeRequest(ctx context.Context, method, url string, body []byte) (*http.Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(c.config.RetryDelay * time.Duration(attempt)):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Set headers from provider config
		for key, value := range c.provider.Headers {
			// Replace variables in header values
			value = c.expandVariables(value)
			req.Header.Set(key, value)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed (attempt %d/%d): %w", attempt+1, c.config.MaxRetries+1, err)
			continue
		}

		// Don't retry on client errors (4xx) except 429
		if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 429 {
			return resp, nil
		}

		// Don't retry on success
		if resp.StatusCode < 400 {
			return resp, nil
		}

		// Retry on server errors (5xx) and 429
		resp.Body.Close()
		lastErr = fmt.Errorf("server error %d (attempt %d/%d)", resp.StatusCode, attempt+1, c.config.MaxRetries+1)
	}

	return nil, lastErr
}

// expandVariables replaces variables like ${api_key} in strings
func (c *HTTPClient) expandVariables(value string) string {
	// Replace ${api_key} with actual API key
	value = strings.ReplaceAll(value, "${api_key}", c.provider.APIKey)

	// Replace environment variables like ${OPENAI_API_KEY}
	if strings.Contains(value, "${") {
		// Simple variable replacement
		for envKey, envValue := range map[string]string{
			"${OPENAI_API_KEY}":     os.Getenv("OPENAI_API_KEY"),
			"${ANTHROPIC_API_KEY}":  os.Getenv("ANTHROPIC_API_KEY"),
			"${OPENROUTER_API_KEY}": os.Getenv("OPENROUTER_API_KEY"),
		} {
			value = strings.ReplaceAll(value, envKey, envValue)
		}
	}

	return value
}

// parseError parses API error responses
func (c *HTTPClient) parseError(statusCode int, body []byte) error {
	var errorResp ErrorResponse
	if err := json.Unmarshal(body, &errorResp); err != nil {
		return &APIError{
			StatusCode: statusCode,
			Message:    string(body),
		}
	}

	return &APIError{
		StatusCode: statusCode,
		Message:    errorResp.Error.Message,
		Type:       errorResp.Error.Type,
		Code:       errorResp.Error.Code,
	}
}

// Test methods for each provider type
func (c *HTTPClient) testOpenAI(ctx context.Context) error {
	url := c.provider.BaseURL + "/models"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create test request: %w", err)
	}

	// Set headers
	for key, value := range c.provider.Headers {
		value = c.expandVariables(value)
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("test request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("test failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *HTTPClient) testAnthropic(ctx context.Context) error {
	// Simple test with a minimal request
	messages := []ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	request := ChatRequest{
		Messages:  messages,
		Model:     c.provider.Models[0], // Use first available model
		MaxTokens: 10,
	}

	_, err := c.chatAnthropic(ctx, request)
	return err
}

func (c *HTTPClient) testOllama(ctx context.Context) error {
	url := c.provider.BaseURL + "/api/tags"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create test request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("test request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("test failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
