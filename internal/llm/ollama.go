package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// OllamaClient handles communication with Ollama API
// Uses connection pooling for optimal performance
type OllamaClient struct {
	Endpoint    string
	Model       string
	MaxTokens   int
	Temperature float64
	httpClient  *http.Client
}

// GenerateRequest matches Ollama API format for generate endpoint
type GenerateRequest struct {
	Model   string                 `json:"model"`
	Prompt  string                 `json:"prompt"`
	Stream  bool                   `json:"stream"`
	Options map[string]interface{} `json:"options,omitempty"`
}

// GenerateResponse matches Ollama API response format
type GenerateResponse struct {
	Model         string `json:"model"`
	Response      string `json:"response"`
	Done          bool   `json:"done"`
	Context       []int  `json:"context,omitempty"`
	TotalDuration int64  `json:"total_duration,omitempty"`
}

// NewOllamaClient creates a new Ollama client with optimized HTTP settings
// Connection pooling is configured for high concurrency (100 idle connections)
func NewOllamaClient(endpoint, model string, maxTokens int, temperature float64) *OllamaClient {
	return &OllamaClient{
		Endpoint:    endpoint,
		Model:       model,
		MaxTokens:   maxTokens,
		Temperature: temperature,
		httpClient: &http.Client{
			Timeout: 120 * time.Second, // 2 minute timeout for LLM responses
			Transport: &http.Transport{
				MaxIdleConns:        100, // High for concurrent requests
				MaxIdleConnsPerHost: 100, // Reuse connections to same host
				IdleConnTimeout:     90 * time.Second,
				DisableCompression:  false,
				DisableKeepAlives:   false, // Keep connections alive
			},
		},
	}
}

// Summarize sends text to Ollama and returns a summary
// Uses context for cancellation support
func (c *OllamaClient) Summarize(ctx context.Context, text string) (string, error) {
	// Create optimized prompt for summarization
	prompt := fmt.Sprintf(
		"Summarize the following text concisely in %d tokens or less. Focus on key points only:\n\n%s\n\nSummary:",
		c.MaxTokens,
		text,
	)

	// Build request with performance-optimized parameters
	reqBody := GenerateRequest{
		Model:  c.Model,
		Prompt: prompt,
		Stream: false, // Non-streaming for simplicity and reliability
		Options: map[string]interface{}{
			"num_predict": c.MaxTokens,
			"temperature": c.Temperature,
			"top_p":       0.9,
			"top_k":       40,
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request with context for cancellation
	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		c.Endpoint+"/api/generate",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	// Parse response
	var genResp GenerateResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return genResp.Response, nil
}

// Ping checks if Ollama is available and responsive
// Used for health checks before starting processing
func (c *OllamaClient) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.Endpoint+"/api/tags", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ollama not reachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	return nil
}
