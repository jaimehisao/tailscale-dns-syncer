package metrics

import (
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	RecordsCreated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "dns_records_created_total",
		Help: "The total number of DNS records created.",
	})
	RecordsUpdated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "dns_records_updated_total",
		Help: "The total number of DNS records updated.",
	})
	RecordsDeleted = promauto.NewCounter(prometheus.CounterOpts{
		Name: "dns_records_deleted_total",
		Help: "The total number of DNS records deleted.",
	})
	SyncDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "sync_duration_seconds",
		Help:    "The duration of the sync process.",
		Buckets: prometheus.LinearBuckets(1, 1, 10),
	})
	SyncTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "sync_total",
		Help: "The total number of sync operations.",
	})
	SyncErrors = promauto.NewCounter(prometheus.CounterOpts{
		Name: "sync_errors_total",
		Help: "The total number of sync errors.",
	})
)

// StartServer starts the Prometheus metrics server.
func StartServer(addr string) {
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		slog.Info("Metrics server starting", "addr", addr)
		if err := http.ListenAndServe(addr, nil); err != nil {
			slog.Error("Metrics server failed", "error", err)
		}
	}()
}
