package cloudflare

import (
	"context"
	"tailscale-cloudflare-dns/internal/apiclient"

	"github.com/cloudflare/cloudflare-go"
)

// API defines the interface for Cloudflare API operations.
type API interface {
	ListDNSRecords(ctx context.Context, rc *cloudflare.ResourceContainer, params cloudflare.ListDNSRecordsParams) ([]cloudflare.DNSRecord, *cloudflare.ResultInfo, error)
	CreateDNSRecord(ctx context.Context, rc *cloudflare.ResourceContainer, params cloudflare.CreateDNSRecordParams) (cloudflare.DNSRecord, error)
	UpdateDNSRecord(ctx context.Context, rc *cloudflare.ResourceContainer, params cloudflare.UpdateDNSRecordParams) (cloudflare.DNSRecord, error)
	DeleteDNSRecord(ctx context.Context, rc *cloudflare.ResourceContainer, recordID string) error
}

// Client is a client for the Cloudflare API.
type Client struct {
	api API
}

// API returns the underlying Cloudflare API implementation.
func (c *Client) API() API {
	return c.api
}

// NewClient creates a new Cloudflare API client.
func NewClient(apiToken string, httpClient *apiclient.ResilientClient) (*Client, error) {
	opts := []cloudflare.Option{
		cloudflare.HTTPClient(httpClient.StandardClient()),
	}

	api, err := cloudflare.NewWithAPIToken(apiToken, opts...)
	if err != nil {
		return nil, err
	}

	return &Client{api: api}, nil
}

// Ensure the real API implementation satisfies the interface.
var _ API = &cloudflare.API{}
