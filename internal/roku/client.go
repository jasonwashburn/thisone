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
	baseURL    *url.URL
	httpClient *http.Client
	keyDelay   time.Duration
}

// ClientConfig holds settings for the Roku client.
type ClientConfig struct {
	BaseURL     string
	HTTPTimeout time.Duration
	KeyDelay    time.Duration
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

	return &Client{
		baseURL: parsed,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		keyDelay: delay,
	}, nil
}

// SendKey issues a single ECP keypress.
func (c *Client) SendKey(ctx context.Context, key string) error {
	if key == "" {
		return fmt.Errorf("key cannot be empty")
	}

	rel := &url.URL{Path: fmt.Sprintf("keypress/%s", key)}
	endpoint := c.baseURL.ResolveReference(rel)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), http.NoBody)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send key %s: %w", key, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("roku error for key %s: status %d", key, resp.StatusCode)
	}

	return nil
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
