package main

import (
	"context"
	"log/slog"
	"os"

	"tailscale-cloudflare-dns/internal/apiclient"
	"tailscale-cloudflare-dns/internal/config"
	"tailscale-cloudflare-dns/internal/cloudflare"
	"tailscale-cloudflare-dns/internal/syncer"
	"tailscale-cloudflare-dns/internal/tailscale"
	"tailscale-cloudflare-dns/internal/metrics"
)

func main() {
	// 1. Initialize the logger.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. Load configuration.
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Start the metrics server.
	metrics.StartServer(cfg.MetricsAddr)

	// 3. Create clients.
	// We'll create a single resilient client and share it between the API clients.
	resilientClient := apiclient.New(cfg.RateLimitRPS, cfg.RateLimitBurst)

	tsClient := tailscale.NewClient(cfg.TailscaleAPIKey, cfg.Tailnet, cfg.TailscaleTag, cfg.TailscaleAPIURL, resilientClient)

	cfClient, err := cloudflare.NewClient(cfg.CloudflareAPIToken, resilientClient)
	if err != nil {
		slog.Error("failed to create cloudflare client", "error", err)
		os.Exit(1)
	}

	// 4. Create and run the syncer.
	dnsSyncer := syncer.New(tsClient, cfClient.API(), cfg.ZoneID, cfg.DomainName, cfg.DryRun)
	if err := dnsSyncer.Sync(context.Background()); err != nil {
		slog.Error("failed to sync DNS records", "error", err)
		os.Exit(1)
	}

	slog.Info("Application finished successfully.")
}
