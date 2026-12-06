package telemetry

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

// Metrics holds the Prometheus metrics for the C2 server.
type Metrics struct {
	DevicesTotal       *prometheus.GaugeVec
	CommandsTotal      *prometheus.CounterVec
	CommandsDelivered  *prometheus.CounterVec
	CommandsPending    *prometheus.GaugeVec
	HTTPRequestsTotal  *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
	WSConnections      *prometheus.GaugeVec
}

var (
	// Global metrics instance
	globalMetrics *Metrics
)

// Init initializes Prometheus metrics.
func Init() {
	globalMetrics = &Metrics{
		DevicesTotal: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "wuzengo_devices_total",
			Help: "Total number of registered devices",
		}, []string{"status"}),

		CommandsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "wuzengo_commands_total",
			Help: "Total number of commands created",
		}, []string{"type"}),

		CommandsDelivered: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "wuzengo_commands_delivered_total",
			Help: "Total number of commands delivered",
		}, []string{"type"}),

		CommandsPending: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "wuzengo_commands_pending",
			Help: "Number of pending commands",
		}, []string{"device_id"}),

		HTTPRequestsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "wuzengo_http_requests_total",
			Help: "Total number of HTTP requests",
		}, []string{"method", "path", "status"}),

		HTTPRequestDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "wuzengo_http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),

		WSConnections: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "wuzengo_ws_connections",
			Help: "Number of active WebSocket connections",
		}, []string{"device_id"}),
	}

	log.Info().Msg("telemetry initialized")
}

// GetMetrics returns the global metrics instance.
func GetMetrics() *Metrics {
	return globalMetrics
}
