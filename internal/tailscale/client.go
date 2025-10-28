package tailscale

import (
	"encoding/json"
	"fmt"
	"net/http"
	"tailscale-cloudflare-dns/internal/apiclient"
)

// Device represents a device in the Tailscale API.
type Device struct {
	Name      string   `json:"hostname"`
	Addresses []string `json:"addresses"`
	Tags      []string `json:"tags"`
}

type apiResponse struct {
	Devices []Device `json:"devices"`
}

// ClientInterface defines the interface for the Tailscale client.
type ClientInterface interface {
	GetDevices() ([]Device, error)
}

// Client is a client for the Tailscale API.
type Client struct {
	apiKey     string
	tailnet    string
	tag        string
	apiURL     string
	httpClient *apiclient.ResilientClient
}

// Ensure Client satisfies the interface.
var _ ClientInterface = &Client{}

// NewClient creates a new Tailscale API client.
func NewClient(apiKey, tailnet, tag, apiURL string, httpClient *apiclient.ResilientClient) *Client {
	return &Client{
		apiKey:     apiKey,
		tailnet:    tailnet,
		tag:        tag,
		apiURL:     apiURL,
		httpClient: httpClient,
	}
}

// GetDevices fetches devices from the Tailscale API.
func (c *Client) GetDevices() ([]Device, error) {
	url := fmt.Sprintf("%s/api/v2/tailnet/%s/devices?fields=all", c.apiURL, c.tailnet)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("could not create request: %w", err)
	}

	req.SetBasicAuth(c.apiKey, "")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not fetch devices: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Tailscale API returned non-200 status: %d", resp.StatusCode)
	}

	var response apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("could not decode API response: %w", err)
	}

	if c.tag == "" {
		return response.Devices, nil
	}

	var filteredDevices []Device
	for _, device := range response.Devices {
		for _, tag := range device.Tags {
			if tag == c.tag {
				filteredDevices = append(filteredDevices, device)
				break
			}
		}
	}

	return filteredDevices, nil
}
