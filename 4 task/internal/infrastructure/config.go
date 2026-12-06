package infrastructure

import (
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"

	"sms-parser/internal/adapters/inbound/http"
)

type Config struct {
	Address, JournalPath, TLSCert, TLSKey                   string
	ReadTimeout, WriteTimeout, IdleTimeout, ShutdownTimeout time.Duration
	HTTP                                                    httpadapter.Config
}

func LoadConfig() (Config, error) {
	c := Config{
		Address: os.Getenv("SMS_LISTEN_ADDR"), JournalPath: os.Getenv("SMS_JOURNAL_PATH"),
		TLSCert: os.Getenv("SMS_TLS_CERT"), TLSKey: os.Getenv("SMS_TLS_KEY"),
		HTTP: httpadapter.Config{GatewayToken: os.Getenv("SMS_GATEWAY_TOKEN"), MonitoringToken: os.Getenv("SMS_MONITORING_TOKEN")},
	}
	if c.Address == "" || c.JournalPath == "" {
		return Config{}, fmt.Errorf("SMS_LISTEN_ADDR and SMS_JOURNAL_PATH are required")
	}
	if (c.TLSCert == "") != (c.TLSKey == "") {
		return Config{}, fmt.Errorf("SMS_TLS_CERT and SMS_TLS_KEY must be configured together")
	}
	host, _, err := net.SplitHostPort(c.Address)
	if err != nil {
		return Config{}, fmt.Errorf("SMS_LISTEN_ADDR must have host:port form")
	}
	if c.TLSCert == "" {
		address, err := netip.ParseAddr(host)
		if err != nil || !address.Unmap().IsLoopback() {
			return Config{}, fmt.Errorf("SMS_LISTEN_ADDR must use a loopback IP address when TLS is disabled")
		}
	}
	if !validToken(c.HTTP.GatewayToken) || !validToken(c.HTTP.MonitoringToken) || c.HTTP.GatewayToken == c.HTTP.MonitoringToken {
		return Config{}, fmt.Errorf("SMS_GATEWAY_TOKEN and SMS_MONITORING_TOKEN must be distinct and contain no whitespace")
	}
	for _, setting := range []struct {
		name  string
		value *time.Duration
	}{
		{"SMS_READ_TIMEOUT", &c.ReadTimeout}, {"SMS_LATENCY_TARGET", &c.HTTP.LatencyTarget}, {"SMS_WRITE_TIMEOUT", &c.WriteTimeout},
		{"SMS_IDLE_TIMEOUT", &c.IdleTimeout}, {"SMS_SHUTDOWN_TIMEOUT", &c.ShutdownTimeout},
	} {
		duration, err := time.ParseDuration(os.Getenv(setting.name))
		if err != nil || duration <= 0 {
			return Config{}, fmt.Errorf("%s must be a positive duration", setting.name)
		}
		*setting.value = duration
	}
	maxInFlight, err := strconv.Atoi(os.Getenv("SMS_MAX_IN_FLIGHT"))
	if err != nil || maxInFlight <= 0 {
		return Config{}, fmt.Errorf("SMS_MAX_IN_FLIGHT must be a positive integer")
	}
	c.HTTP.MaxInFlight = maxInFlight
	// Retain the existing environment keys as assertions of the API v1 limits.
	for _, limit := range []struct {
		name  string
		value int
	}{
		{"SMS_MAX_TEXT_RUNES", httpadapter.OpenAPIMaxTextRunes},
		{"SMS_MAX_BODY_BYTES", httpadapter.OpenAPIMaxBodyBytes},
	} {
		value, err := strconv.Atoi(os.Getenv(limit.name))
		if err != nil || value != limit.value {
			return Config{}, fmt.Errorf("%s must equal the API v1 limit of %d", limit.name, limit.value)
		}
	}
	return c, nil
}

func validToken(token string) bool {
	fields := strings.Fields(token)
	return len(fields) == 1 && fields[0] == token
}
