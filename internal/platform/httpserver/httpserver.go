// Package httpserver runs the HTTP server shared by the roles that serve pages.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const (
	// Uploads can be slow on a phone, so only the headers have a deadline.
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 2 * time.Minute
)

// NewHandler returns the application routes.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	return mux
}

// healthz only tells that the process serves requests: a failing dependency
// must not make an orchestrator restart a healthy process in a loop.
func healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// Serve answers requests on listener until ctx is cancelled, then lets the
// requests in progress finish for at most gracePeriod. It closes listener.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler, gracePeriod time.Duration, logger *slog.Logger) error {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
	}

	// ctx is already cancelled: the grace period needs a context of its own.
	graceCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), gracePeriod)
	defer cancel()
	if err := server.Shutdown(graceCtx); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", errors.Join(err, server.Close()))
	}
	return nil
}
