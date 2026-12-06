package httpadapter

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"sms-parser/internal/adapters/resultjson"
	"sms-parser/internal/application"
	"sms-parser/internal/domain"
)

type Parser interface {
	Execute(context.Context, string, string) (domain.Attempt, error)
}

const (
	OpenAPIMaxBodyBytes = 32 * 1024
	OpenAPIMaxTextRunes = 2048
)

type Config struct {
	GatewayToken, MonitoringToken string
	MaxInFlight                   int
	LatencyTarget                 time.Duration
}

type Handler struct {
	config     Config
	parser     Parser
	storeReady func() bool
	logger     *slog.Logger
	slots      chan struct{}
	ready      atomic.Bool
	stats      metrics
}

func New(config Config, parser Parser, storeReady func() bool, logger *slog.Logger) *Handler {
	return &Handler{config: config, parser: parser, storeReady: storeReady, logger: logger, slots: make(chan struct{}, config.MaxInFlight)}
}

func (h *Handler) SetReady(ready bool) { h.ready.Store(ready) }

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/sms/parse", h.parse)
	mux.HandleFunc("GET /metrics", h.metrics)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		h.writeProbe(w, http.StatusOK, "alive", map[string]string{"status": "alive"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		if !h.ready.Load() || !h.storeReady() {
			h.writeProbe(w, http.StatusServiceUnavailable, "not_ready", nil)
			return
		}
		h.writeProbe(w, http.StatusOK, "ready", map[string]string{"status": "ready"})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.EscapedPath() {
		case "/api/v1/sms/parse", "/metrics", "/health", "/ready":
			mux.ServeHTTP(w, r)
		default:
			w.Header().Set("Cache-Control", "no-store")
			http.NotFound(w, r)
		}
	})
}

type parseRequest struct {
	MessageID string `json:"message_id"`
	Text      string `json:"text"`
}

func (h *Handler) parse(w http.ResponseWriter, r *http.Request) {
	started, id := time.Now(), requestID()
	var response any
	status, outcome := http.StatusInternalServerError, "internal_error"
	writeFailed := false
	defer func() {
		elapsed := time.Since(started)
		h.stats.observe(status, outcome, elapsed, h.config.LatencyTarget)
		if writeFailed {
			outcome += "_response_write_failed"
		}
		h.logRequest(id, outcome, status, elapsed)
	}()

	status, outcome, response = h.process(w, r)
	if response == nil {
		response = errorResponse(outcome, id)
	}
	if err := writeJSON(w, status, response); err != nil {
		// The status describes the outcome chosen by the handler. Delivery can
		// still fail after writing it, in which case the gateway may retry.
		writeFailed = true
	}
}

func (h *Handler) process(w http.ResponseWriter, r *http.Request) (int, string, any) {
	if code, outcome := h.authorize(r, h.config.GatewayToken, h.config.MonitoringToken); code != http.StatusOK {
		return code, outcome, nil
	}
	if !h.ready.Load() {
		return http.StatusServiceUnavailable, "service_unavailable", nil
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		return http.StatusTooManyRequests, "rate_limited", nil
	}
	request, err := h.readRequest(w, r)
	if err != nil {
		return http.StatusBadRequest, "invalid_request", nil
	}
	attempt, err := h.parser.Execute(r.Context(), request.MessageID, request.Text)
	if errors.Is(err, application.ErrStoreUnavailable) {
		return http.StatusServiceUnavailable, "service_unavailable", nil
	}
	if err != nil {
		return http.StatusInternalServerError, "internal_error", nil
	}
	if attempt.MessageID != request.MessageID {
		return http.StatusInternalServerError, "internal_error", nil
	}
	response, err := resultjson.Payload(attempt)
	if err != nil {
		return http.StatusInternalServerError, "internal_error", nil
	}
	return http.StatusOK, attempt.Result.Status, response
}

var invalidRequest = errors.New("invalid request")

func (h *Handler) readRequest(w http.ResponseWriter, r *http.Request) (parseRequest, error) {
	var request parseRequest
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" || (params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
		return request, invalidRequest
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, OpenAPIMaxBodyBytes))
	if err != nil || !utf8.Valid(body) {
		return request, invalidRequest
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return request, invalidRequest
	}
	seen := make(map[string]bool, 2)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return request, invalidRequest
		}
		name, ok := key.(string)
		if !ok || seen[name] || (name != "message_id" && name != "text") {
			return request, invalidRequest
		}
		seen[name] = true
		var value *string
		if err := decoder.Decode(&value); err != nil || value == nil {
			return request, invalidRequest
		}
		if name == "message_id" {
			request.MessageID = *value
		} else {
			request.Text = *value
		}
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim('}') {
		return request, invalidRequest
	}
	if _, err := decoder.Token(); err != io.EOF {
		return request, invalidRequest
	}
	if !domain.ValidMessageID(request.MessageID) ||
		matchToken(request.MessageID, h.config.GatewayToken) || matchToken(request.MessageID, h.config.MonitoringToken) ||
		strings.TrimSpace(request.Text) == "" || utf8.RuneCountInString(request.Text) > OpenAPIMaxTextRunes {
		return request, invalidRequest
	}
	return request, nil
}

func (h *Handler) authorize(r *http.Request, allowed, forbidden string) (int, string) {
	headers := r.Header.Values("Authorization")
	if len(headers) != 1 {
		return http.StatusUnauthorized, "unauthenticated"
	}
	fields := strings.Fields(headers[0])
	if len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
		if matchToken(fields[1], allowed) {
			return http.StatusOK, ""
		}
		if matchToken(fields[1], forbidden) {
			return http.StatusForbidden, "forbidden"
		}
	}
	return http.StatusUnauthorized, "unauthenticated"
}

func matchToken(candidate, token string) bool {
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(token)) == 1
}

func errorResponse(code, id string) map[string]string {
	return map[string]string{"code": code, "request_id": id}
}

func (h *Handler) writeProbe(w http.ResponseWriter, status int, outcome string, payload any) {
	started, id := time.Now(), requestID()
	if payload == nil {
		payload = errorResponse(outcome, id)
	}
	if err := writeJSON(w, status, payload); err != nil {
		h.logRequest(id, outcome+"_response_write_failed", status, time.Since(started))
	}
}

func (h *Handler) logRequest(id, outcome string, status int, elapsed time.Duration) {
	h.logger.Info("http_request",
		"request_id", id, "outcome", outcome, "http_status", status, "duration_ms", elapsed.Seconds()*1000)
}

func writeJSON(w http.ResponseWriter, status int, response any) error {
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(response)
}

var fallbackIDs atomic.Uint64

func requestID() string {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "req-fallback-" + time.Now().UTC().Format("20060102T150405.000000000") +
			"-" + strconv.FormatUint(fallbackIDs.Add(1), 36)
	}
	return "req-" + hex.EncodeToString(id[:])
}
