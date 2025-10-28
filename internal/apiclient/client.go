package apiclient

import (
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"golang.org/x/time/rate"
)

// ResilientClient is an HTTP client with retries and rate limiting.
type ResilientClient struct {
	httpClient *http.Client
	limiter    *rate.Limiter
}

// New creates a new ResilientClient.
func New(rps int, burst int) *ResilientClient {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = 5
	retryClient.Logger = nil // Disable verbose logging

	return &ResilientClient{
		httpClient: retryClient.StandardClient(),
		limiter:    rate.NewLimiter(rate.Every(time.Second/time.Duration(rps)), burst),
	}
}

// Do executes an HTTP request, respecting the rate limit and retrying on failure.
func (c *ResilientClient) Do(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	return c.httpClient.Do(req)
}

// StandardClient returns the underlying *http.Client.
// This is needed for libraries that expect a standard http.Client.
func (c *ResilientClient) StandardClient() *http.Client {
	return c.httpClient
}
