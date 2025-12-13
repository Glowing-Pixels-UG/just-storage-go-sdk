package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultUserAgent is the default user agent string for the SDK
	DefaultUserAgent = "just-storage-go-sdk/1.0"
	// DefaultTimeout is the default HTTP client timeout
	DefaultTimeout = 30 * time.Second
)

// Client is the main client for interacting with the storage API
type Client struct {
	baseURL    string
	httpClient *http.Client
	authToken  string
	authType   AuthType
	userAgent  string
}

// AuthType represents the authentication method
type AuthType int

const (
	AuthTypeNone AuthType = iota
	AuthTypeBearer
	AuthTypeAPIKey
)

// Config configures a new client
type Config struct {
	BaseURL    string
	HTTPClient *http.Client
	AuthToken  string
	AuthType   AuthType
	UserAgent  string
}

// NewClient creates a new storage client
func NewClient(config Config) (*Client, error) {
	if config.BaseURL == "" {
		return nil, fmt.Errorf("baseURL is required")
	}

	// Ensure baseURL doesn't end with a slash
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		return nil, fmt.Errorf("baseURL cannot be empty")
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: DefaultTimeout,
		}
	}

	userAgent := config.UserAgent
	if userAgent == "" {
		userAgent = DefaultUserAgent
	}

	// Validate auth configuration
	if config.AuthType != AuthTypeNone {
		if config.AuthToken == "" {
			return nil, fmt.Errorf("authToken is required when authType is not None")
		}
	}

	return &Client{
		baseURL:    baseURL,
		httpClient: httpClient,
		authToken:  config.AuthToken,
		authType:   config.AuthType,
		userAgent:  userAgent,
	}, nil
}

// NewClientWithBearerToken creates a client with JWT Bearer token authentication
func NewClientWithBearerToken(baseURL, token string) (*Client, error) {
	return NewClient(Config{
		BaseURL:   baseURL,
		AuthToken: token,
		AuthType:  AuthTypeBearer,
	})
}

// NewClientWithAPIKey creates a client with API key authentication
func NewClientWithAPIKey(baseURL, apiKey string) (*Client, error) {
	return NewClient(Config{
		BaseURL:   baseURL,
		AuthToken: apiKey,
		AuthType:  AuthTypeAPIKey,
	})
}

// NewClientWithoutAuth creates a client without authentication (for development)
func NewClientWithoutAuth(baseURL string) (*Client, error) {
	return NewClient(Config{
		BaseURL:  baseURL,
		AuthType: AuthTypeNone,
	})
}

// buildRequest creates an HTTP request with proper authentication
func (c *Client) buildRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is required")
	}

	fullURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add user agent
	req.Header.Set("User-Agent", c.userAgent)

	// Add authentication header
	switch c.authType {
	case AuthTypeBearer:
		req.Header.Set("Authorization", "Bearer "+c.authToken)
	case AuthTypeAPIKey:
		req.Header.Set("Authorization", "ApiKey "+c.authToken)
	}

	return req, nil
}

// doRequest executes an HTTP request and handles the response
func (c *Client) doRequest(ctx context.Context, req *http.Request, result interface{}) error {
	if ctx == nil {
		return fmt.Errorf("context is required")
	}

	// Check if context is already cancelled
	select {
	case <-ctx.Done():
		return fmt.Errorf("request cancelled: %w", ctx.Err())
	default:
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return parseError(resp)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Health checks if the service is healthy
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	req, err := c.buildRequest(ctx, "GET", "/health", nil)
	if err != nil {
		return nil, err
	}

	var health HealthResponse
	if err := c.doRequest(ctx, req, &health); err != nil {
		return nil, err
	}

	return &health, nil
}

// Readiness checks if the service is ready (includes database check)
func (c *Client) Readiness(ctx context.Context) (*ReadinessResponse, error) {
	req, err := c.buildRequest(ctx, "GET", "/health/ready", nil)
	if err != nil {
		return nil, err
	}

	var readiness ReadinessResponse
	if err := c.doRequest(ctx, req, &readiness); err != nil {
		return nil, err
	}

	return &readiness, nil
}

