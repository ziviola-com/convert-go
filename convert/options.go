package convert

import "time"

type config struct {
	apiKey      string
	accessToken string
	baseURL     string
	timeout     time.Duration
}

// Option configures the Convert client.
type Option func(*config)

// WithAPIKey sets the API key.
func WithAPIKey(key string) Option { return func(c *config) { c.apiKey = key } }

// WithAccessToken sets the bearer access token.
func WithAccessToken(token string) Option { return func(c *config) { c.accessToken = token } }

// WithBaseURL overrides the API base URL.
func WithBaseURL(url string) Option { return func(c *config) { c.baseURL = url } }

// WithTimeout sets the HTTP client timeout.
func WithTimeout(d time.Duration) Option { return func(c *config) { c.timeout = d } }
