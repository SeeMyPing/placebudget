// Command placebudget runs the application in the role chosen by APP_ROLE.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SeeMyPing/placebudget/internal/platform/config"
	"github.com/SeeMyPing/placebudget/internal/platform/httpserver"
)

// shutdownGracePeriod stays below the 10 seconds Docker waits before killing a
// container, so that the process always ends by itself.
const shutdownGracePeriod = 8 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	// Once the shutdown has begun, a second signal kills the process at once.
	context.AfterFunc(ctx, stop)

	if err := run(ctx, os.Getenv, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "placebudget: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string, logs io.Writer) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(logs, nil))

	logger.Info("starting", "role", cfg.Role)
	if err := runRole(ctx, cfg, logger); err != nil {
		return fmt.Errorf("role %s: %w", cfg.Role, err)
	}
	logger.Info("stopped", "role", cfg.Role)
	return nil
}

func runRole(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	switch cfg.Role {
	case config.RoleAll, config.RoleWeb:
		return serveHTTP(ctx, cfg.HTTPAddr, logger)
	case config.RoleWorker:
		// There are no background jobs yet: the worker only waits to be stopped.
		<-ctx.Done()
		return nil
	case config.RoleMigrate:
		logger.Info("no migration to apply")
		return nil
	default:
		return fmt.Errorf("unsupported role %q", cfg.Role)
	}
}

func serveHTTP(ctx context.Context, addr string, logger *slog.Logger) error {
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("open HTTP_ADDR: %w", err)
	}
	logger.Info("listening", "addr", listener.Addr().String())
	return httpserver.Serve(ctx, listener, httpserver.NewHandler(), shutdownGracePeriod, logger)
}
