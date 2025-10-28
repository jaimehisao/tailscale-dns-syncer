package syncer

import (
	"context"
	"sync"
	"testing"

	"tailscale-cloudflare-dns/internal/tailscale"

	cf "github.com/cloudflare/cloudflare-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockCloudflareAPI is a mock implementation of the CloudflareAPI interface.
type MockCloudflareAPI struct {
	mu             sync.Mutex
	wg             sync.WaitGroup
	Records        []cf.DNSRecord
	CreatedRecords []cf.CreateDNSRecordParams
	UpdatedRecords []cf.UpdateDNSRecordParams
	DeletedRecords []string
}

func (m *MockCloudflareAPI) ListDNSRecords(ctx context.Context, rc *cf.ResourceContainer, params cf.ListDNSRecordsParams) ([]cf.DNSRecord, *cf.ResultInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Records, &cf.ResultInfo{}, nil
}

func (m *MockCloudflareAPI) CreateDNSRecord(ctx context.Context, rc *cf.ResourceContainer, params cf.CreateDNSRecordParams) (cf.DNSRecord, error) {
	defer m.wg.Done()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CreatedRecords = append(m.CreatedRecords, params)
	return cf.DNSRecord{}, nil
}

func (m *MockCloudflareAPI) UpdateDNSRecord(ctx context.Context, rc *cf.ResourceContainer, params cf.UpdateDNSRecordParams) (cf.DNSRecord, error) {
	defer m.wg.Done()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.UpdatedRecords = append(m.UpdatedRecords, params)
	return cf.DNSRecord{ID: params.ID, Content: params.Content}, nil
}

func (m *MockCloudflareAPI) DeleteDNSRecord(ctx context.Context, rc *cf.ResourceContainer, recordID string) error {
	defer m.wg.Done()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.DeletedRecords = append(m.DeletedRecords, recordID)
	return nil
}

// MockTailscaleClient is a mock implementation of the Tailscale client interface.
type MockTailscaleClient struct {
	Devices []tailscale.Device
}

func (m *MockTailscaleClient) GetDevices() ([]tailscale.Device, error) {
	return m.Devices, nil
}

func TestSyncer_Sync(t *testing.T) {
	mockCF := &MockCloudflareAPI{
		Records: []cf.DNSRecord{
			{ID: "1", Name: "existing-device.example.com", Content: "100.64.0.10", Type: "A"},
			{ID: "2", Name: "stale-device.example.com", Content: "100.64.0.11", Type: "A"},
		},
	}

	mockTS := &MockTailscaleClient{
		Devices: []tailscale.Device{
			{Name: "new-device", Addresses: []string{"100.64.0.1"}},
			{Name: "existing-device", Addresses: []string{"100.64.0.20"}}, // IP has changed
		},
	}

	// We expect 1 create, 1 update, and 1 delete.
	mockCF.wg.Add(3)

	syncer := New(mockTS, mockCF, "zone-123", "example.com", false)
	err := syncer.Sync(context.Background())
	require.NoError(t, err)

	mockCF.wg.Wait() // Wait for all concurrent operations to finish

	// --- Assertions for Created Records ---
	require.Len(t, mockCF.CreatedRecords, 1, "Expected one new record to be created")
	assert.Equal(t, "new-device.example.com", mockCF.CreatedRecords[0].Name)
	assert.Equal(t, "100.64.0.1", mockCF.CreatedRecords[0].Content)

	// --- Assertions for Updated Records ---
	require.Len(t, mockCF.UpdatedRecords, 1, "Expected one record to be updated")
	assert.Equal(t, "1", mockCF.UpdatedRecords[0].ID)

	// --- Assertions for Deleted Records ---
	require.Len(t, mockCF.DeletedRecords, 1, "Expected one record to be deleted")
	assert.Equal(t, "2", mockCF.DeletedRecords[0])
}

func TestSyncer_Sync_DryRun(t *testing.T) {
	mockCF := &MockCloudflareAPI{
		Records: []cf.DNSRecord{
			{ID: "1", Name: "existing-device.example.com", Content: "100.64.0.10", Type: "A"},
			{ID: "2", Name: "stale-device.example.com", Content: "100.64.0.11", Type: "A"},
		},
	}

	mockTS := &MockTailscaleClient{
		Devices: []tailscale.Device{
			{Name: "new-device", Addresses: []string{"100.64.0.1"}},
			{Name: "existing-device", Addresses: []string{"100.64.0.20"}}, // IP has changed
		},
	}

	syncer := New(mockTS, mockCF, "zone-123", "example.com", true) // Dry run enabled
	err := syncer.Sync(context.Background())
	require.NoError(t, err)

	// In dry-run mode, no records should be created, updated, or deleted.
	assert.Empty(t, mockCF.CreatedRecords)
	assert.Empty(t, mockCF.UpdatedRecords)
	assert.Empty(t, mockCF.DeletedRecords)
}
