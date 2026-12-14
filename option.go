package owlvigil

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultGatewayBaseURL deliberately omits /v1 because Gateway client
	// methods include their versioned paths.
	DefaultGatewayBaseURL = "https://gateway.owlvigil.com"
	// DefaultManagementBaseURL is the production Management API base URL.
	DefaultManagementBaseURL = "https://api.owlvigil.com/v1"
	// DefaultHTTPTimeout is the default timeout for SDK HTTP requests.
	DefaultHTTPTimeout = 60 * time.Second
)

// Environment represents the API environment.
type Environment string

const (
	// EnvironmentProduction is the production environment (default).
	EnvironmentProduction Environment = "production"

	// EnvironmentLocal is the local development environment.
	EnvironmentLocal Environment = "local"
)

// Config contains shared SDK client configuration.
type Config struct {
	BaseURL             string
	HTTPClient          *http.Client
	UserAgent           string
	APIKey              string
	AccessToken         string
	APIKeyProvider      TokenProvider
	AccessTokenProvider TokenProvider
	RetryMax            int
	RetryWait           time.Duration
	invalidEnvironment  Environment
}

// Option configures SDK clients.
type Option func(*Config)

// TokenProvider returns an authentication token for a request.
type TokenProvider func(context.Context) (string, error)

// Validate reports configuration errors that would make an SDK request unsafe
// or invalid.
func (c Config) Validate() error {
	if c.invalidEnvironment != "" {
		return fmt.Errorf("unsupported environment %q", c.invalidEnvironment)
	}
	return nil
}

// DefaultConfig returns conservative default client configuration.
// The baseURL parameter must be a valid HTTP(S) URL.
func DefaultConfig(baseURL string) Config {
	// Validate baseURL is not empty
	if baseURL == "" {
		baseURL = DefaultGatewayBaseURL
	}
	return Config{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: DefaultHTTPTimeout},
		UserAgent:  UserAgent(),
		RetryMax:   2,
		RetryWait:  200 * time.Millisecond,
	}
}

// WithBaseURL overrides the default API base URL.
func WithBaseURL(baseURL string) Option {
	return func(c *Config) {
		c.BaseURL = baseURL
	}
}

// WithEnvironment sets the SDK environment.
//
// Supported environments:
//   - EnvironmentProduction (default): Production environment
//   - EnvironmentLocal: Local development environment
//
// Note: WithEnvironment modifies the BaseURL. If you also use WithBaseURL,
// call WithEnvironment first, or WithBaseURL will override the environment setting.
func WithEnvironment(env Environment) Option {
	return func(c *Config) {
		switch env {
		case EnvironmentProduction, EnvironmentLocal:
			c.invalidEnvironment = ""
		default:
			c.invalidEnvironment = env
			return
		}

		if c.BaseURL == "" {
			return
		}
		switch env {
		case EnvironmentLocal:
			c.BaseURL = convertToLocalURL(c.BaseURL)
		case EnvironmentProduction:
			// Production is default, no change needed
		}
	}
}

// WithEnvironmentFromEnv reads the environment from the OWLVIGIL_ENV environment variable.
//
// Valid values:
//   - "production" or empty: Production environment (default)
//   - "local": Local development environment
func WithEnvironmentFromEnv() Option {
	env := os.Getenv("OWLVIGIL_ENV")
	if env == "" {
		return func(*Config) {} // No-op; use the default environment.
	}
	return WithEnvironment(Environment(env))
}

// convertToLocalURL converts a production URL to local development URL.
func convertToLocalURL(prodURL string) string {
	u, err := url.Parse(prodURL)
	if err != nil {
		if strings.Contains(prodURL, "/v1") || strings.Contains(prodURL, "api.owlvigil.com") {
			return "http://localhost:8081/v1"
		}
		return "http://localhost:8080"
	}

	if strings.HasPrefix(u.Path, "/v1") {
		return "http://localhost:8081/v1"
	}

	switch u.Host {
	case "gateway.owlvigil.com":
		return "http://localhost:8080"
	case "api.owlvigil.com":
		return "http://localhost:8081/v1"
	default:
		return "http://localhost:8080"
	}
}

// WithHTTPClient overrides the HTTP client used for requests.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Config) {
		if client != nil {
			c.HTTPClient = client
		}
	}
}

// WithTimeout sets the timeout on the SDK HTTP client.
// Note: This creates a shallow copy of the HTTP client. The Transport and other
// pointer fields will be shared with the original client.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Config) {
		if timeout <= 0 {
			return
		}
		client := &http.Client{}
		if c.HTTPClient != nil {
			copyClient := *c.HTTPClient
			client = &copyClient
		}
		client.Timeout = timeout
		c.HTTPClient = client
	}
}

// WithUserAgent overrides the SDK User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(c *Config) {
		c.UserAgent = userAgent
	}
}

// WithAPIKey configures API key authentication.
func WithAPIKey(apiKey string) Option {
	return func(c *Config) {
		c.APIKey = apiKey
	}
}

// WithAPIKeyProvider configures dynamic API key authentication.
func WithAPIKeyProvider(provider TokenProvider) Option {
	return func(c *Config) {
		c.APIKeyProvider = provider
	}
}

// WithAccessToken configures OAuth2 access-token authentication.
func WithAccessToken(token string) Option {
	return func(c *Config) {
		c.AccessToken = token
	}
}

// WithAccessTokenProvider configures dynamic OAuth2 access-token authentication.
func WithAccessTokenProvider(provider TokenProvider) Option {
	return func(c *Config) {
		c.AccessTokenProvider = provider
	}
}

// WithRetry configures the number of retries after the initial request and the
// fixed wait duration between attempts for retryable failures.
func WithRetry(maxRetries int, wait time.Duration) Option {
	return func(c *Config) {
		c.RetryMax = maxRetries
		c.RetryWait = wait
	}
}

// WithoutRetry disables SDK retries.
func WithoutRetry() Option {
	return func(c *Config) {
		c.RetryMax = 0
	}
}

// RequestConfig contains per-request configuration.
type RequestConfig struct {
	IdempotencyKey string
	Headers        http.Header
	Query          map[string]string
}

// RequestOption configures a single SDK request.
type RequestOption func(*RequestConfig)

// WithIdempotencyKey sets the Idempotency-Key header for supported mutating requests.
func WithIdempotencyKey(key string) RequestOption {
	return func(c *RequestConfig) {
		c.IdempotencyKey = key
	}
}

// WithHeader sets an additional request header.
func WithHeader(key, value string) RequestOption {
	return func(c *RequestConfig) {
		if c.Headers == nil {
			c.Headers = make(http.Header)
		}
		c.Headers.Set(key, value)
	}
}

// WithQueryParam adds or overrides a query parameter for a single SDK request.
func WithQueryParam(key, value string) RequestOption {
	return func(c *RequestConfig) {
		if c.Query == nil {
			c.Query = make(map[string]string)
		}
		c.Query[key] = value
	}
}

// WithWorkspaceID selects the workspace for Management routes whose Open API
// contract requires a workspace_id query parameter.
func WithWorkspaceID(workspaceID int64) RequestOption {
	return WithQueryParam("workspace_id", strconv.FormatInt(workspaceID, 10))
}
