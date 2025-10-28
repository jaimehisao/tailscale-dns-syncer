//go:build integration

package syncer

import (
	"context"
	"fmt"
	"os"
	"testing"
	"tailscale-cloudflare-dns/internal/apiclient"
	"tailscale-cloudflare-dns/internal/cloudflare"
	"tailscale-cloudflare-dns/internal/tailscale"

	cf "github.com/cloudflare/cloudflare-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_Syncer_Sync(t *testing.T) {
	// --- Test Setup ---
	if os.Getenv("TAILSCALE_API_KEY") == "" || os.Getenv("CLOUDFLARE_API_TOKEN") == "" || os.Getenv("TAILSCALE_TAILNET") == "" || os.Getenv("CLOUDFLARE_ZONE_ID") == "" || os.Getenv("CLOUDFLARE_DOMAIN") == "" {
		t.Skip("Skipping integration test: required environment variables are not set.")
	}

	apiKey := os.Getenv("TAILSCALE_API_KEY")
	apiToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	tailnet := os.Getenv("TAILSCALE_TAILNET")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	domainName := os.Getenv("CLOUDFLARE_DOMAIN")

	resilientClient := apiclient.New(4, 1)
	tsClient := tailscale.NewClient(apiKey, tailnet, "", "https://api.tailscale.com", resilientClient)
	cfClient, err := cloudflare.NewClient(apiToken, resilientClient)
	require.NoError(t, err, "Failed to create Cloudflare client")

	// --- Pre-Test Cleanup ---
	cleanupAllTestRecords(t, cfClient.API(), zoneID, domainName)

	// --- Test Execution ---
	syncer := New(tsClient, cfClient.API(), zoneID, domainName, false)
	err = syncer.Sync(context.Background())
	require.NoError(t, err, "Failed to run sync")

	// --- Verification ---
	devices, err := tsClient.GetDevices()
	require.NoError(t, err, "Failed to fetch tailscale devices for verification")

	records, _, err := cfClient.API().ListDNSRecords(context.Background(), cf.ZoneIdentifier(zoneID), cf.ListDNSRecordsParams{})
	require.NoError(t, err, "Failed to list DNS records for verification")

	recordMap := make(map[string]string)
	for _, r := range records {
		recordMap[r.Name] = r.Content
	}

	assert.Equal(t, len(devices), len(records), "Number of DNS records should match number of Tailscale devices")

	for _, device := range devices {
		recordName := fmt.Sprintf("%s.%s", device.Name, domainName)
		ip, ok := recordMap[recordName]
		require.True(t, ok, "DNS record for device %s not found", device.Name)
		assert.Equal(t, device.Addresses[0], ip, "IP address for device %s is incorrect", device.Name)
	}

	// --- Teardown ---
	t.Cleanup(func() {
		cleanupAllTestRecords(t, cfClient.API(), zoneID, domainName)
	})
}

func cleanupAllTestRecords(t *testing.T, api cloudflare.API, zoneID, domainName string) {
	records, _, err := api.ListDNSRecords(context.Background(), cf.ZoneIdentifier(zoneID), cf.ListDNSRecordsParams{})
	require.NoError(t, err, "Failed to list DNS records for cleanup")

	for _, record := range records {
		if record.Name[len(record.Name)-len(domainName):] == domainName {
			fmt.Printf("Cleaning up record: %s\n", record.Name)
			err := api.DeleteDNSRecord(context.Background(), cf.ZoneIdentifier(zoneID), record.ID)
			if err != nil {
				t.Logf("Failed to delete record %s during cleanup: %v", record.Name, err)
			}
		}
	}
}
