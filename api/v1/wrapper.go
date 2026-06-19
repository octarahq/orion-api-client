package v1

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Option func(*ClientConfig)

type ClientConfig struct {
	HttpClient *http.Client
	BaseURL    string
	APIKey     string
}

func WithCustomHTTPClient(c *http.Client) Option {
	return func(cfg *ClientConfig) {
		cfg.HttpClient = c
	}
}

func WithAPIKey(key string) Option {
	return func(cfg *ClientConfig) {
		cfg.APIKey = key
	}
}

func WithCustomBaseURL(url string) Option {
	return func(cfg *ClientConfig) {
		cfg.BaseURL = url
	}
}

func NewAPIClient(opts ...Option) (*ClientWithResponses, error) {
	cfg := &ClientConfig{
		HttpClient: &http.Client{Timeout: 10 * time.Second},
		BaseURL:    "https://api.orionhost.xyz",
	}

	for _, opt := range opts {
		opt(cfg)
	}

	authProvider := func(ctx context.Context, req *http.Request) error {
		req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg.APIKey))
		return nil
	}

	return NewClientWithResponses(cfg.BaseURL, WithHTTPClient(cfg.HttpClient), WithRequestEditorFn(authProvider))
}
