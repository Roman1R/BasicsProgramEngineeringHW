package httpadapter

import (
	"bytes"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

type metricKey struct {
	status  int
	outcome string
}

type metrics struct {
	mu                    sync.Mutex
	requests              map[metricKey]uint64
	okTotal, withinTarget uint64
	okSeconds             float64
}

func (m *metrics) observe(status int, outcome string, elapsed, latencyTarget time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.requests == nil {
		m.requests = make(map[metricKey]uint64)
	}
	m.requests[metricKey{status, outcome}]++
	if status == http.StatusOK {
		m.okTotal++
		m.okSeconds += elapsed.Seconds()
		if elapsed <= latencyTarget {
			m.withinTarget++
		}
	}
}

func (h *Handler) metrics(w http.ResponseWriter, r *http.Request) {
	if code, outcome := h.authorize(r, h.config.MonitoringToken, h.config.GatewayToken); code != http.StatusOK {
		h.writeProbe(w, code, outcome, nil)
		return
	}
	var exposition bytes.Buffer
	exposition.WriteString("# TYPE sms_parser_http_requests_total counter\n")
	h.stats.mu.Lock()
	keys := make([]metricKey, 0, len(h.stats.requests))
	for key := range h.stats.requests {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].status == keys[j].status {
			return keys[i].outcome < keys[j].outcome
		}
		return keys[i].status < keys[j].status
	})
	for _, key := range keys {
		fmt.Fprintf(&exposition, "sms_parser_http_requests_total{status=\"%d\",outcome=\"%s\"} %d\n", key.status, key.outcome, h.stats.requests[key])
	}
	exposition.WriteString("# TYPE sms_parser_http_duration_seconds histogram\n")
	fmt.Fprintf(&exposition, "sms_parser_http_duration_seconds_bucket{le=\"%g\"} %d\n", h.config.LatencyTarget.Seconds(), h.stats.withinTarget)
	fmt.Fprintf(&exposition, "sms_parser_http_duration_seconds_bucket{le=\"+Inf\"} %d\n", h.stats.okTotal)
	fmt.Fprintf(&exposition, "sms_parser_http_duration_seconds_sum %g\n", h.stats.okSeconds)
	fmt.Fprintf(&exposition, "sms_parser_http_duration_seconds_count %d\n", h.stats.okTotal)
	h.stats.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	started := time.Now()
	if _, err := w.Write(exposition.Bytes()); err != nil {
		h.logRequest(requestID(), "metrics_response_write_failed", http.StatusOK, time.Since(started))
	}
}
