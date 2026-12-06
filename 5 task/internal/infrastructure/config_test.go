package infrastructure

import (
	"strings"
	"testing"
	"time"
)

func setTestEnvironment(t *testing.T) {
	t.Helper()
	for key, value := range map[string]string{
		"SMS_LISTEN_ADDR": "127.0.0.1:0", "SMS_JOURNAL_PATH": "test.jsonl",
		"SMS_TLS_CERT": "", "SMS_TLS_KEY": "",
		"SMS_GATEWAY_TOKEN": "test-gateway", "SMS_MONITORING_TOKEN": "test-monitoring",
		"SMS_READ_TIMEOUT": "2s", "SMS_WRITE_TIMEOUT": "3s", "SMS_IDLE_TIMEOUT": "4s",
		"SMS_SHUTDOWN_TIMEOUT": "5s", "SMS_LATENCY_TARGET": "250ms", "SMS_MAX_IN_FLIGHT": "6",
		"SMS_MAX_TEXT_RUNES": "2048", "SMS_MAX_BODY_BYTES": "32768",
	} {
		t.Setenv(key, value)
	}
}

func TestLoadConfigEnforcesAPIV1Limits(t *testing.T) {
	setTestEnvironment(t)
	config, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if config.ReadTimeout != 2*time.Second || config.HTTP.LatencyTarget != 250*time.Millisecond || config.HTTP.MaxInFlight != 6 {
		t.Fatal("operational environment settings were ignored")
	}
	tests := []struct{ key, value string }{
		{"SMS_MAX_TEXT_RUNES", "2047"},
		{"SMS_MAX_TEXT_RUNES", "2049"},
		{"SMS_MAX_TEXT_RUNES", ""},
		{"SMS_MAX_BODY_BYTES", "32767"},
		{"SMS_MAX_BODY_BYTES", "32769"},
		{"SMS_MAX_BODY_BYTES", "invalid"},
	}
	for _, tc := range tests {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("got %v, want a configuration error for %s", err, tc.key)
			}
		})
	}
}

func TestLoadConfigRestrictsPlainHTTPToLoopback(t *testing.T) {
	setTestEnvironment(t)
	for _, tc := range []struct {
		address string
		tls     bool
		wantErr bool
	}{
		{address: "127.0.0.1:0"},
		{address: "[::1]:0"},
		{address: "0.0.0.0:0", wantErr: true},
		{address: "[::]:0", wantErr: true},
		{address: ":0", wantErr: true},
		{address: "localhost:0", wantErr: true},
		{address: "example.invalid:0", wantErr: true},
		{address: "test-address", wantErr: true},
		{address: "0.0.0.0:0", tls: true},
	} {
		t.Run(tc.address, func(t *testing.T) {
			t.Setenv("SMS_LISTEN_ADDR", tc.address)
			if tc.tls {
				t.Setenv("SMS_TLS_CERT", "cert.pem")
				t.Setenv("SMS_TLS_KEY", "key.pem")
			}
			_, err := LoadConfig()
			if (err != nil) != tc.wantErr || (err != nil && !strings.Contains(err.Error(), "SMS_LISTEN_ADDR")) {
				t.Fatal("unexpected listen address validation result")
			}
		})
	}
}
