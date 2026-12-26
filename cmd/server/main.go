// Command web starts the portfolio HTTP server.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/tobechi-dev/about_me.git/internal/config"
	"github.com/tobechi-dev/about_me.git/internal/server"
	"github.com/tobechi-dev/about_me.git/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application exited with error", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	logger := newLogger(cfg)

	assets, err := web.NewAssets()
	if err != nil {
		return fmt.Errorf("load static assets: %w", err)
	}

	ctx, stop := shutdownContext(context.Background(), logger)
	defer stop()

	if err := server.New(cfg, logger, assets).Run(ctx); err != nil {
		return err
	}
	return nil
}

// shutdownContext cancels the returned context on the first SIGINT or SIGTERM
// so the server can drain in-flight requests. A second signal during that
// grace period forces immediate termination.
func shutdownContext(parent context.Context, logger *slog.Logger) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)
	signals := make(chan os.Signal, 2)
	done := make(chan struct{})
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	go watchShutdownSignals(cancel, done, signals, func() {
		logger.Info("received second shutdown signal; exiting immediately")
		os.Exit(1)
	})

	var once sync.Once
	return ctx, func() {
		once.Do(func() {
			signal.Stop(signals)
			cancel()
			close(done)
		})
	}
}

func watchShutdownSignals(cancel context.CancelFunc, done <-chan struct{}, signals <-chan os.Signal, force func()) {
	select {
	case <-signals:
		cancel()
	case <-done:
		return
	}
	select {
	case <-signals:
		force()
	case <-done:
	}
}

func newLogger(cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	var handler slog.Handler
	if cfg.IsProduction() {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	return slog.New(handler).With(slog.String("service", "portfolio-web"))
}
