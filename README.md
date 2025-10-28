# Tailscale to Cloudflare DNS Sync

This Go tool automatically updates Cloudflare DNS records to point to your Tailscale devices' internal IP addresses. It's a simple and effective way to manage internal DNS for your tailnet.

## Overview

The tool performs the following steps:

1.  **Fetches Devices:** It queries the Tailscale API to get a list of all devices in your tailnet.
2.  **Syncs DNS Records:** It then connects to the Cloudflare API and creates, updates, or deletes DNS records for each device, using the device's hostname and Tailscale IP.

## Features

- **Concurrent Operations:** DNS updates are performed concurrently for improved performance.
- **Structured Logging:** The application uses structured JSON logging for better observability.
- **Tag-Based Filtering:** Sync only the devices that have a specific Tailscale tag.
- **Dry-Run Mode:** Preview the changes without making any actual modifications to your DNS records.
- **Resilient API Clients:** The tool automatically retries failed API requests with exponential backoff and respects API rate limits.
- **Prometheus Metrics:** Exposes a `/metrics` endpoint for monitoring.
- **Flexible Configuration:** Configure via a `config.yaml` file, environment variables, or command-line flags.

## Configuration

The order of precedence for settings is: Flags > Environment Variables > Config File.

### Configuration File

Create a `config.yaml` file in the current directory or in `/etc/tailscale-cloudflare-dns/`.

```yaml
tailscale_api_key: "your-tailscale-key"
cloudflare_api_token: "your-cloudflare-token"
tailnet: "your-tailnet-name"
zone_id: "your-zone-id"
domain_name: "your-domain.com"
tailscale_tag: "" # Optional: "tag:your-tag"
metrics_addr: ":8080"
rate_limit_rps: 4
rate_limit_burst: 1
tailscale_api_url: "https://api.tailscale.com"
```

### Environment Variables

All configuration options can be set via environment variables. For example, `TAILSCALE_API_KEY`.

### Command-Line Flags

- `--dry-run`: Enable dry-run mode.
- `--tailscale-tag`: Tailscale tag to filter devices by.
- `--metrics-addr`: Address to listen on for metrics.
- `--rate-limit-rps`: Rate limit in requests per second.
- `--rate-limit-burst`: Rate limit burst.
- `--tailscale-api-url`: Tailscale API URL.

## Getting Started

### Prerequisites

- Go 1.24 or later
- A Tailscale account with an API key
- A Cloudflare account with an API token

### Building and Running

1.  **Clone the repository:**
    ```bash
    git clone <repository-url>
    cd tailscale-cloudflare-dns
    ```

2.  **Configure the application** using one of the methods described above.

3.  **Run the tool:**
    ```bash
    go run main.go
    ```

## Testing

The project includes both unit and integration tests.

### Unit Tests

```bash
go test -v ./...
```

### Integration Tests

The integration test runs against the live Tailscale and Cloudflare APIs.

```bash
go test -v -tags=integration ./...
```

## Prometheus Metrics

The application exposes the following Prometheus metrics on the `/metrics` endpoint:

- `dns_records_created_total`
- `dns_records_updated_total`
- `dns_records_deleted_total`
- `sync_duration_seconds`
- `sync_total`
- `sync_errors_total`
