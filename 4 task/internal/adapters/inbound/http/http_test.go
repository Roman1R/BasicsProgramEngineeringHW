package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sms-parser/internal/application"
	"sms-parser/internal/domain"
)

type stubParser func(context.Context, string, string) (domain.Attempt, error)

func (p stubParser) Execute(ctx context.Context, id, text string) (domain.Attempt, error) {
	return p(ctx, id, text)
}

func testHandler(parser Parser) *Handler {
	return New(Config{
		GatewayToken: "gateway", MonitoringToken: "monitoring",
		MaxInFlight: 1, LatencyTarget: 200 * time.Millisecond,
	}, parser, func() bool { return true }, slog.New(slog.NewJSONHandler(io.Discard, nil)))
}

func doRequest(routes http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	routes.ServeHTTP(w, r)
	return w
}

func TestParseContract(t *testing.T) {
	h := testHandler(stubParser(func(_ context.Context, id string, text string) (domain.Attempt, error) {
		if text == "failure" {
			return domain.Attempt{}, errors.New("private failure")
		}
		if text == "storage failure" {
			return domain.Attempt{}, errors.Join(application.ErrStoreUnavailable, errors.New("private failure"))
		}
		return domain.Attempt{MessageID: id, Result: (domain.Rules{}).Extract(text)}, nil
	}))
	routes := h.Routes()
	const path = "/api/v1/sms/parse"
	const parsed = `{"message_id":"one","text":"Разблокируйте карту 1111222233330007"}`
	if w := doRequest(routes, "POST", path, "gateway", parsed); w.Code != 503 || !strings.Contains(w.Body.String(), `"service_unavailable"`) {
		t.Fatalf("before readiness: %d %s", w.Code, w.Body)
	}
	h.SetReady(true)
	tests := []struct {
		name, token, input, want string
		status                   int
	}{
		{"parsed", "gateway", parsed, `"card_last4":"0007"`, 200},
		{"manual", "gateway", `{"message_id":"one","text":"не блокируйте карту 1234"}`, `"reason":"negated_operation"`, 200},
		{"no token", "", parsed, `"unauthenticated"`, 401},
		{"other role", "monitoring", parsed, `"forbidden"`, 403},
		{"duplicate", "gateway", `{"message_id":"one","text":"a","text":"b"}`, `"invalid_request"`, 400},
		{"extra", "gateway", `{"message_id":"one","text":"a","phone":"b"}`, `"invalid_request"`, 400},
		{"blank", "gateway", `{"message_id":"one","text":"\u00a0"}`, `"invalid_request"`, 400},
		{"broken JSON", "gateway", `{"message_id":"one","text":`, `"invalid_request"`, 400},
		{"storage failure", "gateway", `{"message_id":"one","text":"storage failure"}`, `"service_unavailable"`, 503},
		{"failure", "gateway", `{"message_id":"one","text":"failure"}`, `"internal_error"`, 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := doRequest(routes, "POST", path, tc.token, tc.input)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
				t.Fatalf("got %d %s, want %d with %q", w.Code, w.Body, tc.status, tc.want)
			}
			if strings.Contains(w.Body.String(), "1111222233330007") || strings.Contains(w.Body.String(), "private failure") {
				t.Fatalf("private data in %s", w.Body)
			}
		})
	}
	w := doRequest(routes, "GET", "/metrics", "monitoring", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `status="403",outcome="forbidden"} 1`) || !strings.Contains(w.Body.String(), `sms_parser_http_duration_seconds_count 2`) {
		t.Fatalf("metrics: %d %s", w.Code, w.Body)
	}
}

func TestParseV1Limits(t *testing.T) {
	h := testHandler(stubParser(func(_ context.Context, id, text string) (domain.Attempt, error) {
		return domain.Attempt{MessageID: id, Result: (domain.Rules{}).Extract(text)}, nil
	}))
	h.SetReady(true)
	routes := h.Routes()
	const smallBody = `{"message_id":"one","text":"а"}`
	textBody := func(runes int) string {
		return `{"message_id":"one","text":"` + strings.Repeat("😀", runes) + `"}`
	}
	sizedBody := func(bytes int) string {
		return smallBody + strings.Repeat(" ", bytes-len(smallBody))
	}
	tests := []struct {
		name, body string
		status     int
	}{
		{"2048 Unicode runes", textBody(2048), http.StatusOK},
		{"2049 Unicode runes", textBody(2049), http.StatusBadRequest},
		{"32768 request bytes", sizedBody(32768), http.StatusOK},
		{"32769 request bytes", sizedBody(32769), http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := doRequest(routes, "POST", parsePath, "gateway", tc.body)
			want := `"reason":"unknown_operation"`
			if tc.status == http.StatusBadRequest {
				want = `"code":"invalid_request"`
			}
			if w.Code != tc.status || !strings.Contains(w.Body.String(), want) {
				t.Fatalf("got %d %s, want %d with %q", w.Code, w.Body, tc.status, want)
			}
		})
	}
}

func TestParseLimitsConcurrentRequests(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	h := testHandler(stubParser(func(_ context.Context, id, _ string) (domain.Attempt, error) {
		close(entered)
		<-release
		return domain.Attempt{MessageID: id, Result: domain.Result{Status: "manual_review", Reason: "unknown_operation"}}, nil
	}))
	h.SetReady(true)
	routes := h.Routes()
	first := make(chan *httptest.ResponseRecorder, 1)
	const path = "/api/v1/sms/parse"
	const body = `{"message_id":"one","text":"текст"}`
	go func() { first <- doRequest(routes, "POST", path, "gateway", body) }()
	<-entered
	second := doRequest(routes, "POST", path, "gateway", body)
	close(release)
	if w := <-first; w.Code != 200 {
		t.Fatalf("first got %d", w.Code)
	}
	if second.Code != 429 || !strings.Contains(second.Body.String(), `"rate_limited"`) {
		t.Fatalf("second got %d %s", second.Code, second.Body)
	}
}
func TestSensitiveIDAndUnrecognizedRouteResponses(t *testing.T) {
	h := testHandler(stubParser(func(_ context.Context, id, _ string) (domain.Attempt, error) {
		return domain.Attempt{MessageID: id, Result: domain.Result{Status: "manual_review", Reason: "unknown_operation"}}, nil
	}))
	h.SetReady(true)
	routes := h.Routes()

	for i, id := range []string{
		"gateway", "monitoring", "1111222233330007", "09990000007",
		"msg-1111.2222_3333-0007", "msg0-999-000-00-07", "abc1111222233330007xyz",
		"1111222233330007-550e8400-e29b-41d4-a716-a01234567890",
		"invalid id", "invalid\n",
	} {
		body, err := json.Marshal(parseRequest{MessageID: id, Text: "Тест"})
		if err != nil {
			t.Fatal(err)
		}
		w := doRequest(routes, "POST", parsePath, "gateway", string(body))
		var payload map[string]string
		err = json.Unmarshal(w.Body.Bytes(), &payload)
		if w.Code != http.StatusBadRequest || err != nil ||
			len(payload) != 2 || payload["code"] != "invalid_request" ||
			!strings.HasPrefix(payload["request_id"], "req-") || strings.Contains(w.Body.String(), id) {
			t.Fatalf("invalid ID case %d: unexpected response status %d or fields", i, w.Code)
		}
	}
	for i, id := range []string{"0007", "rpc-42.ver_2", "550e8400-e29b-41d4-a716-a01234567890", "sms-550e8400-e29b-41d4-a716-a01234567890"} {
		body, err := json.Marshal(parseRequest{MessageID: id, Text: "Тест"})
		if err != nil {
			t.Fatal(err)
		}
		w := doRequest(routes, "POST", parsePath, "gateway", string(body))
		var payload map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || w.Code != http.StatusOK || payload["message_id"] != id {
			t.Fatalf("opaque ID case %d: unexpected response status %d or fields", i, w.Code)
		}
	}
	for _, path := range []string{"//api/v1/sms/parse", "/private-marker/../api/v1/sms/parse"} {
		w := doRequest(routes, "POST", path+"?private-marker", "gateway", `{}`)
		if w.Code != http.StatusNotFound || w.Header().Get("Location") != "" ||
			w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "private-marker") {
			t.Fatalf("path variant returned status %d or reflected request data", w.Code)
		}
	}
}

func TestMultipleAuthorizationHeadersRejected(t *testing.T) {
	h := testHandler(stubParser(func(context.Context, string, string) (domain.Attempt, error) {
		t.Fatal("request with multiple credentials reached the parser")
		return domain.Attempt{}, nil
	}))
	h.SetReady(true)
	r := httptest.NewRequest("POST", parsePath, strings.NewReader(`{"message_id":"sms-42","text":"Тест"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Add("Authorization", "Bearer gateway")
	r.Header.Add("Authorization", "Bearer monitoring")
	w := httptest.NewRecorder()
	h.Routes().ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("status %d or missing authentication challenge", w.Code)
	}
	for _, marker := range []string{"gateway", "monitoring", "sms-42"} {
		if strings.Contains(w.Body.String(), marker) {
			t.Fatal("private marker in authentication error")
		}
	}
}

func TestInvalidParserFieldsAreRedacted(t *testing.T) {
	for name, attempt := range map[string]domain.Attempt{
		"unexpected ID": {MessageID: "private-marker", Result: domain.Result{Status: "parsed", Operation: "block", CardLast4: "0007"}},
		"operation":     {MessageID: "sms-42", Result: domain.Result{Status: "parsed", Operation: "private-marker", CardLast4: "0007"}},
		"card field":    {MessageID: "sms-42", Result: domain.Result{Status: "parsed", Operation: "block", CardLast4: "private-marker"}},
		"reason":        {MessageID: "sms-42", Result: domain.Result{Status: "manual_review", Reason: "private-marker"}},
	} {
		t.Run(name, func(t *testing.T) {
			h := testHandler(stubParser(func(context.Context, string, string) (domain.Attempt, error) {
				return attempt, nil
			}))
			h.SetReady(true)
			w := doRequest(h.Routes(), "POST", parsePath, "gateway", `{"message_id":"sms-42","text":"Тест"}`)
			var payload map[string]string
			err := json.Unmarshal(w.Body.Bytes(), &payload)
			if w.Code != http.StatusInternalServerError || err != nil || len(payload) != 2 ||
				payload["code"] != "internal_error" || strings.Contains(w.Body.String(), "private-marker") {
				t.Fatalf("unexpected response status %d or fields", w.Code)
			}
		})
	}
}
