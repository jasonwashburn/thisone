// Package roku provides helpers for interacting with the Roku External Control Protocol.
package roku

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Client interacts with the Roku External Control Protocol (ECP).
type Client struct {
	baseURL       *url.URL
	httpClient    *http.Client
	keyDelay      time.Duration
	maxRetries    int
	retryDelay    time.Duration
	backoffFactor float64
}

// ClientConfig holds settings for the Roku client.
type ClientConfig struct {
	BaseURL       string
	HTTPTimeout   time.Duration
	KeyDelay      time.Duration
	MaxRetries    int
	RetryDelay    time.Duration
	BackoffFactor float64
}

// NewClient constructs a Roku client.
func NewClient(cfg ClientConfig) (*Client, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("roku base URL required")
	}

	parsed, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid roku base URL: %w", err)
	}

	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}

	delay := cfg.KeyDelay
	if delay <= 0 {
		delay = 250 * time.Millisecond
	}

	maxRetries := cfg.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}

	retryDelay := cfg.RetryDelay
	if retryDelay <= 0 {
		retryDelay = 200 * time.Millisecond
	}

	backoffFactor := cfg.BackoffFactor
	if backoffFactor <= 1 {
		backoffFactor = 1.5
	}

	return &Client{
		baseURL: parsed,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		keyDelay:      delay,
		maxRetries:    maxRetries,
		retryDelay:    retryDelay,
		backoffFactor: backoffFactor,
	}, nil
}

// SendKey issues a single ECP keypress.
func (c *Client) SendKey(ctx context.Context, key string) error {
	if key == "" {
		return fmt.Errorf("key cannot be empty")
	}

	rel := &url.URL{Path: fmt.Sprintf("keypress/%s", key)}
	endpoint := c.baseURL.ResolveReference(rel)

	reqFactory := func() (*http.Request, error) {
		return http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), http.NoBody)
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		req, err := reqFactory()
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}

		resp, err := c.httpClient.Do(req)
		if err == nil {
			if resp.StatusCode < 400 {
				if cerr := resp.Body.Close(); cerr != nil {
					return fmt.Errorf("close response body: %w", cerr)
				}
				return nil
			}
			err = fmt.Errorf("roku error for key %s: status %d", key, resp.StatusCode)
		}

		lastErr = err
		if resp != nil {
			if cerr := resp.Body.Close(); cerr != nil {
				return fmt.Errorf("close response body: %w", cerr)
			}
		}

		if attempt == c.maxRetries {
			break
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(exponentialBackoff(c.retryDelay, c.backoffFactor, attempt)):
		}
	}

	return fmt.Errorf("%w: send key %s: %v", ErrUnavailable, key, lastErr)
}

// SendSequence sends keys in order with delays between them.
func (c *Client) SendSequence(ctx context.Context, keys []string) error {
	for idx, key := range keys {
		if err := c.SendKey(ctx, key); err != nil {
			return fmt.Errorf("sequence step %d (%s): %w", idx, key, err)
		}

		if idx < len(keys)-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.keyDelay):
			}
		}
	}

	return nil
}
