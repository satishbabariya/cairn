package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/satishbabariya/cairn/internal/server/middleware"
)

func TestMetrics_IncrementsCounters(t *testing.T) {
	reg := prometheus.NewRegistry()
	mw := middleware.Metrics(reg)

	wrapped := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/x", nil)
		rr := httptest.NewRecorder()
		wrapped.ServeHTTP(rr, req)
	}

	rr := httptest.NewRecorder()
	promhttp.HandlerFor(reg, promhttp.HandlerOpts{}).ServeHTTP(rr, httptest.NewRequest("GET", "/+metrics", nil))
	body := rr.Body.String()
	if !strings.Contains(body, `cairn_requests_total{handler="/x",status="200"} 3`) {
		t.Fatalf("counter line missing or wrong:\n%s", body)
	}
	if !strings.Contains(body, "cairn_request_duration_seconds_bucket") {
		t.Fatalf("histogram missing:\n%s", body)
	}
}
