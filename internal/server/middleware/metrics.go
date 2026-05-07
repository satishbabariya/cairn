package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Metrics returns a middleware that records cairn_requests_total and
// cairn_request_duration_seconds for every request, registered into reg.
func Metrics(reg prometheus.Registerer) func(http.Handler) http.Handler {
	requests := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cairn_requests_total",
			Help: "Total HTTP requests processed by cairn.",
		},
		[]string{"handler", "status"},
	)
	duration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cairn_request_duration_seconds",
			Help:    "Request duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"handler"},
	)
	reg.MustRegister(requests, duration)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, code: 200}
			next.ServeHTTP(rec, r)
			elapsed := time.Since(start).Seconds()
			handler := r.URL.Path
			requests.WithLabelValues(handler, strconv.Itoa(rec.code)).Inc()
			duration.WithLabelValues(handler).Observe(elapsed)
		})
	}
}
