package httpadapter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"sms-parser/internal/adapters/outbound"
	"sms-parser/internal/application"
	"sms-parser/internal/domain"
)

const (
	parsePath = "/api/v1/sms/parse"
	gateway   = "test-gateway-secret"
	monitor   = "test-monitor-secret"
)

func wiredHandler(journal *outbound.Journal, diagnostics *bytes.Buffer) http.Handler {
	cfg := Config{GatewayToken: gateway, MonitoringToken: monitor, MaxInFlight: 64, LatencyTarget: 200 * time.Millisecond}
	parser := application.Parse{Extractor: domain.Rules{}, Store: journal}
	h := New(cfg, parser, journal.Ready, slog.New(slog.NewJSONHandler(diagnostics, nil)))
	h.SetReady(true)
	return h.Routes()
}

func openTestJournal(t *testing.T) (*outbound.Journal, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	store, err := outbound.OpenJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store, path
}

func TestAuditResultsInHTTPAndJSONL(t *testing.T) {
	journal, path := openTestJournal(t)
	var diagnostics bytes.Buffer
	routes := wiredHandler(journal, &diagnostics)

	tests := []struct {
		id, text string
		fields   map[string]string
	}{
		{"negative", "Не нужно сейчас блокировать карту 1234", map[string]string{"status": "manual_review", "reason": "negated_operation"}},
		{"negated-intent", "Не очень хочу блокировать карту 1234", map[string]string{"status": "manual_review", "reason": "negated_operation"}},
		{"reformatted-repeat", "Заблокируйте карту 1111222233330007 и карту 1111 2222 3333 0007", map[string]string{"status": "parsed", "operation": "block", "card_last4": "0007"}},
		{"list", "Заблокируйте карты 1234 и 5678", map[string]string{"status": "manual_review", "reason": "ambiguous_card"}},
		{"mixed", "Заблокируйте карту 0007 и карту 1111 2222 3333 5678", map[string]string{"status": "manual_review", "reason": "ambiguous_card"}},
		{"unsupported", "Заблокируйте карту 1111 2222 3333 5678", map[string]string{"status": "manual_review", "reason": "missing_card"}},
		{"positive", "Разблокируйте карту 0007", map[string]string{"status": "parsed", "operation": "unblock", "card_last4": "0007"}},
	}
	checkFields := func(t *testing.T, data []byte, want map[string]string) {
		t.Helper()
		var got map[string]string
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got fields %v, want %v", got, want)
		}
	}
	for _, tc := range tests {
		tc.fields["message_id"] = tc.id
		t.Run("HTTP/"+tc.id, func(t *testing.T) {
			body, err := json.Marshal(parseRequest{MessageID: tc.id, Text: tc.text})
			if err != nil {
				t.Fatal(err)
			}
			w := doRequest(routes, "POST", parsePath, gateway, string(body))
			if w.Code != http.StatusOK {
				t.Fatalf("HTTP %d, want %d", w.Code, http.StatusOK)
			}
			checkFields(t, w.Body.Bytes(), tc.fields)
		})
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(raw, []byte("\n"))
	if len(lines) != len(tests)+1 || len(lines[len(lines)-1]) != 0 {
		t.Fatalf("expected %d newline-terminated JSONL rows, got %q", len(tests), raw)
	}
	for i, tc := range tests {
		t.Run("JSONL/"+tc.id, func(t *testing.T) {
			checkFields(t, lines[i], tc.fields)
		})
	}
}

func TestFieldsAndTelemetryFor50SyntheticSMS(t *testing.T) {
	journal, path := openTestJournal(t)
	var diagnostics bytes.Buffer
	routes := wiredHandler(journal, &diagnostics)

	var secrets, messageIDs []string
	var responses strings.Builder
	const n = 50
	expectedRows := make(map[string]map[string]string)
	for i := 0; i < n; i++ {
		marker := fmt.Sprintf("PRIVATE_SMS_%02d", i)
		pan := fmt.Sprintf("111122223333%04d", i)
		phone := fmt.Sprintf("+0999000%04d", i)
		id := fmt.Sprintf("sms-synthetic-%02d", i)
		text := fmt.Sprintf("Разблокируйте карту %s, телефон %s %s", pan, phone, marker)
		token, httpCode := gateway, http.StatusOK
		if i%5 == 1 {
			text += ", также карту 5678"
		}
		body, err := json.Marshal(parseRequest{MessageID: id, Text: text})
		if err != nil {
			t.Fatal(err)
		}
		switch i % 5 {
		case 2:
			token, httpCode = "", http.StatusUnauthorized
		case 3:
			token, httpCode = monitor, http.StatusForbidden
		case 4:
			httpCode = http.StatusBadRequest
			switch (i / 5) % 4 {
			case 0:
				body = body[:len(body)-1]
			case 1:
				body = bytes.Replace(body, []byte(id), []byte(pan), 1)
			case 2:
				body = bytes.Replace(body, []byte(id), []byte("ref-"+strings.TrimPrefix(phone, "+")), 1)
			case 3:
				body = append(append([]byte(nil), body[:len(body)-1]...), []byte(fmt.Sprintf(`,"%s":"%s"}`, marker, phone))...)
			}
		}
		w := doRequest(routes, "POST", parsePath, token, string(body))
		if w.Code != httpCode {
			t.Fatalf("request %d gave %d, want %d", i, w.Code, httpCode)
		}
		if i%5 == 0 {
			expectedRows[id] = map[string]string{"message_id": id, "status": "parsed",
				"operation": "unblock", "card_last4": fmt.Sprintf("%04d", i)}
		} else if i%5 == 1 {
			expectedRows[id] = map[string]string{"message_id": id, "status": "manual_review", "reason": "ambiguous_card"}
		}
		var payload map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if expected, ok := expectedRows[id]; ok {
			if !reflect.DeepEqual(payload, expected) {
				t.Fatalf("request %d returned %+v, want %+v", i, payload, expected)
			}
		} else if len(payload) != 2 || !strings.HasPrefix(payload["request_id"], "req-") {
			t.Fatalf("request %d has unexpected error fields", i)
		}
		secrets = append(secrets, text, marker, pan, phone)
		messageIDs = append(messageIDs, id)
		responses.Write(w.Body.Bytes())
	}
	rawJournal, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(rawJournal, []byte("\n")), []byte("\n"))
	if len(lines) != len(expectedRows) {
		t.Fatalf("got %d saved attempts, want %d", len(lines), len(expectedRows))
	}
	for _, line := range lines {
		var row map[string]string
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		id := row["message_id"]
		if !reflect.DeepEqual(row, expectedRows[id]) {
			t.Fatalf("unexpected or repeated row for %s", id)
		}
		delete(expectedRows, id)
	}

	metrics := doRequest(routes, "GET", "/metrics", monitor, "")
	logs := bytes.Split(bytes.TrimSuffix(diagnostics.Bytes(), []byte("\n")), []byte("\n"))
	if metrics.Code != http.StatusOK || len(logs) != n {
		t.Fatalf("metrics HTTP %d, diagnostic records %d", metrics.Code, len(logs))
	}
	for _, pair := range []string{
		`status="200",outcome="parsed"} 10`,
		`status="200",outcome="manual_review"} 10`,
		`status="400",outcome="invalid_request"} 10`,
		`status="401",outcome="unauthenticated"} 10`,
		`status="403",outcome="forbidden"} 10`,
	} {
		if !strings.Contains(metrics.Body.String(), "sms_parser_http_requests_total{"+pair+"\n") {
			t.Fatalf("metrics missing %s", pair)
		}
	}
	for i, secret := range secrets {
		if bytes.Contains(diagnostics.Bytes(), []byte(secret)) || strings.Contains(metrics.Body.String(), secret) {
			t.Fatalf("private marker %d in diagnostics or metrics", i)
		}
		if bytes.Contains(rawJournal, []byte(secret)) || strings.Contains(responses.String(), secret) {
			t.Fatalf("private marker %d in file or response", i)
		}
	}
	for _, id := range messageIDs {
		if bytes.Contains(diagnostics.Bytes(), []byte(id)) || strings.Contains(metrics.Body.String(), id) {
			t.Fatal("gateway ID exposed in diagnostics")
		}
	}
	for _, token := range []string{gateway, monitor} {
		if bytes.Contains(rawJournal, []byte(token)) || bytes.Contains(diagnostics.Bytes(), []byte(token)) ||
			strings.Contains(metrics.Body.String(), token) || strings.Contains(responses.String(), token) {
			t.Fatal("token exposed")
		}
	}
}

type lostResponse struct{ *httptest.ResponseRecorder }

func (lostResponse) Write([]byte) (int, error) { return 0, fmt.Errorf("test connection lost") }

func TestGatewayRetryAfterResponseWriteFailure(t *testing.T) {
	journal, path := openTestJournal(t)
	var diagnostics bytes.Buffer
	routes := wiredHandler(journal, &diagnostics)
	const body = `{"message_id":"sms-42","text":"Разблокируйте карту 0007"}`
	req := httptest.NewRequest("POST", parsePath, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+gateway)
	routes.ServeHTTP(lostResponse{httptest.NewRecorder()}, req)

	retry := doRequest(routes, "POST", parsePath, gateway, body)
	const want = "{\"message_id\":\"sms-42\",\"status\":\"parsed\",\"operation\":\"unblock\",\"card_last4\":\"0007\"}\n"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if retry.Code != http.StatusOK || retry.Body.String() != want || string(raw) != want+want {
		t.Fatalf("retry status %d, response %s, file %s", retry.Code, retry.Body, raw)
	}
	if !strings.Contains(diagnostics.String(), "parsed_response_write_failed") {
		t.Fatal("missing failed-delivery outcome")
	}
}

func TestHTTPStorageFailureAndReadiness(t *testing.T) {
	journal, _ := openTestJournal(t)
	var diagnostics bytes.Buffer
	routes := wiredHandler(journal, &diagnostics)
	if w := doRequest(routes, "GET", "/ready", "", ""); w.Code != http.StatusOK {
		t.Fatalf("initial readiness: %d", w.Code)
	}
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
	parsed := doRequest(routes, "POST", parsePath, gateway, `{"message_id":"sms-42","text":"Разблокируйте карту 0007"}`)
	ready := doRequest(routes, "GET", "/ready", "", "")
	alive := doRequest(routes, "GET", "/health", "", "")
	if parsed.Code != 503 || ready.Code != 503 || alive.Code != 200 ||
		!strings.Contains(parsed.Body.String(), "service_unavailable") || !strings.Contains(ready.Body.String(), "not_ready") {
		t.Fatalf("parse %d, readiness %d, health %d", parsed.Code, ready.Code, alive.Code)
	}
}
