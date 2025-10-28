package syncer

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"tailscale-cloudflare-dns/internal/cloudflare"
	"tailscale-cloudflare-dns/internal/metrics"
	"tailscale-cloudflare-dns/internal/tailscale"

	cf "github.com/cloudflare/cloudflare-go"
	"github.com/prometheus/client_golang/prometheus"
)

const numWorkers = 5 // Number of concurrent workers for DNS updates

// Syncer is responsible for synchronizing Tailscale devices to Cloudflare DNS.
type Syncer struct {
	tailscaleClient tailscale.ClientInterface
	cloudflareAPI   cloudflare.API
	zoneID          string
	domainName      string
	dryRun          bool
}

// New creates a new Syncer.
func New(tsClient tailscale.ClientInterface, cfAPI cloudflare.API, zoneID, domainName string, dryRun bool) *Syncer {
	return &Syncer{
		tailscaleClient: tsClient,
		cloudflareAPI:   cfAPI,
		zoneID:          zoneID,
		domainName:      domainName,
		dryRun:          dryRun,
	}
}

type job struct {
	recordName string
	ipAddress  string
	record     *cf.DNSRecord // nil if the record should be created
}

// Sync fetches devices from Tailscale and syncs them to Cloudflare DNS concurrently.
func (s *Syncer) Sync(ctx context.Context) error {
	metrics.SyncTotal.Inc()
	timer := prometheus.NewTimer(metrics.SyncDuration)
	defer timer.ObserveDuration()

	if s.dryRun {
		slog.Info("Dry run mode enabled. No changes will be made.")
	}

	devices, err := s.tailscaleClient.GetDevices()
	if err != nil {
		metrics.SyncErrors.Inc()
		return fmt.Errorf("could not get tailscale devices: %w", err)
	}
	slog.Info("Successfully fetched devices from Tailscale", "count", len(devices))

	records, _, err := s.cloudflareAPI.ListDNSRecords(ctx, cf.ZoneIdentifier(s.zoneID), cf.ListDNSRecordsParams{})
	if err != nil {
		metrics.SyncErrors.Inc()
		return fmt.Errorf("could not list DNS records: %w", err)
	}

	existingRecords := make(map[string]cf.DNSRecord)
	for _, record := range records {
		existingRecords[record.Name] = record
	}

	jobs := make(chan job, len(devices))
	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go s.worker(ctx, &wg, w, jobs)
	}

	processedDevices := make(map[string]bool)

	for _, device := range devices {
		if len(device.Addresses) == 0 {
			continue
		}
		recordName := fmt.Sprintf("%s.%s", device.Name, s.domainName)
		processedDevices[recordName] = true

		if existing, ok := existingRecords[recordName]; ok {
			if existing.Content != device.Addresses[0] {
				jobs <- job{recordName: recordName, ipAddress: device.Addresses[0], record: &existing}
			}
		} else {
			jobs <- job{recordName: recordName, ipAddress: device.Addresses[0], record: nil}
		}
	}
	close(jobs)

	wg.Wait()

	for _, record := range records {
		if !processedDevices[record.Name] {
			slog.Info("Deleting stale record", "name", record.Name)
			if !s.dryRun {
				metrics.RecordsDeleted.Inc()
				err := s.cloudflareAPI.DeleteDNSRecord(ctx, cf.ZoneIdentifier(s.zoneID), record.ID)
				if err != nil {
					slog.Error("Could not delete record", "name", record.Name, "error", err)
				}
			}
		}
	}

	slog.Info("DNS sync completed successfully.")
	return nil
}

func (s *Syncer) worker(ctx context.Context, wg *sync.WaitGroup, id int, jobs <-chan job) {
	defer wg.Done()
	slog.Debug("Starting worker", "id", id)
	for j := range jobs {
		if j.record == nil {
			slog.Info("Creating record", "name", j.recordName, "ip", j.ipAddress, "worker", id)
			if !s.dryRun {
				metrics.RecordsCreated.Inc()
				params := cf.CreateDNSRecordParams{
					Name:    j.recordName,
					Type:    "A",
					Content: j.ipAddress,
					TTL:     60,
				}
				_, err := s.cloudflareAPI.CreateDNSRecord(ctx, cf.ZoneIdentifier(s.zoneID), params)
				if err != nil {
					slog.Error("Could not create record", "name", j.recordName, "error", err, "worker", id)
				}
			}
		} else {
			slog.Info("Updating record", "name", j.recordName, "old_ip", j.record.Content, "new_ip", j.ipAddress, "worker", id)
			if !s.dryRun {
				metrics.RecordsUpdated.Inc()
				params := cf.UpdateDNSRecordParams{
					ID:      j.record.ID,
					Content: j.ipAddress,
				}
				_, err := s.cloudflareAPI.UpdateDNSRecord(ctx, cf.ZoneIdentifier(s.zoneID), params)
				if err != nil {
					slog.Error("Could not update record", "name", j.recordName, "error", err, "worker", id)
				}
			}
		}
	}
	slog.Debug("Worker finished", "id", id)
}
