package infrastructure

import (
	"context"
	"errors"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"

	"sms-parser/internal/adapters/inbound/http"
	"sms-parser/internal/adapters/outbound"
	"sms-parser/internal/application"
	"sms-parser/internal/domain"
)

func Run(ctx context.Context, cfg Config, logger *slog.Logger) (err error) {
	journal, err := outbound.OpenJournal(cfg.JournalPath)
	if errors.Is(err, outbound.ErrIncompleteLine) {
		return errors.New("journal_incomplete_line")
	}
	if err != nil {
		return errors.New("journal_open_failed")
	}
	defer func() {
		if closeErr := journal.Close(); closeErr != nil {
			err = errors.Join(err, errors.New("journal_close_failed"))
		}
	}()

	rules := domain.Rules{}
	if probe := rules.Extract("Разблокируйте карту 0007"); probe.Status != "parsed" || probe.Operation != "unblock" || probe.CardLast4 != "0007" {
		return errors.New("parser self-check failed")
	}
	useCase := application.Parse{Extractor: rules, Store: journal}
	handler := httpadapter.New(cfg.HTTP, useCase, journal.Ready, logger)
	server := &http.Server{
		Handler: handler.Routes(), ReadTimeout: cfg.ReadTimeout, ReadHeaderTimeout: cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout, IdleTimeout: cfg.IdleTimeout,
		ErrorLog: log.New(io.Discard, "", 0),
	}
	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return errors.New("listen_failed")
	}
	defer func() {
		if closeErr := listener.Close(); closeErr != nil && !errors.Is(closeErr, net.ErrClosed) {
			err = errors.Join(err, errors.New("listener_close_failed"))
		}
	}()
	handler.SetReady(true)
	done := make(chan error, 1)
	go func() {
		if cfg.TLSCert != "" {
			done <- server.ServeTLS(listener, cfg.TLSCert, cfg.TLSKey)
			return
		}
		done <- server.Serve(listener)
	}()
	logger.Info("server_started", "outcome", "server_started")

	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return errors.New("http_serve_failed")
	case <-ctx.Done():
		handler.SetReady(false)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			closeErr := server.Close()
			<-done
			if closeErr != nil {
				return errors.New("http_shutdown_and_close_failed")
			}
			return errors.New("http_shutdown_failed")
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return errors.New("http_serve_failed")
		}
		logger.Info("server_stopped", "outcome", "server_stopped")
		return nil
	}
}
