package tailscale

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"tailscale-cloudflare-dns/internal/apiclient"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_GetDevices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v2/tailnet/my-tailnet/devices?fields=all", r.URL.String())

		user, pass, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "fake-api-key", user)
		assert.Equal(t, "", pass)

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{
			"devices": [
				{"hostname": "device-1", "addresses": ["100.64.0.1"], "tags": ["tag:prod"]},
				{"hostname": "device-2", "addresses": ["100.64.0.2"], "tags": ["tag:dev"]},
				{"hostname": "device-3", "addresses": ["100.64.0.3"], "tags": ["tag:prod"]}
			]
		}`)
	}))
	defer server.Close()

	resilientClient := apiclient.New(4,1)

	// Test without tag filter
	client := NewClient("fake-api-key", "my-tailnet", "", server.URL, resilientClient)
	devices, err := client.GetDevices()
	require.NoError(t, err)
	require.Len(t, devices, 3)

	// Test with tag filter
	clientWithTag := NewClient("fake-api-key", "my-tailnet", "tag:prod", server.URL, resilientClient)
	devicesWithTag, err := clientWithTag.GetDevices()
	require.NoError(t, err)
	require.Len(t, devicesWithTag, 2)
	assert.Equal(t, "device-1", devicesWithTag[0].Name)
	assert.Equal(t, "device-3", devicesWithTag[1].Name)
}
