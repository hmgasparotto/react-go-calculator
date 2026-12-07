// Command calculator runs the calculator HTTP service.
//
// This file only wires dependencies together; it contains no logic.
// Run with -healthcheck to probe a running instance (used by container
// health checks, since the runtime image has no shell or curl).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/config"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/httpapi"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "probe /healthz on the local instance and exit")
	flag.Parse()

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid configuration:", err)
		os.Exit(2)
	}

	if *healthcheck {
		os.Exit(probe(cfg.Port))
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	if err := run(cfg, logger); err != nil {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	calc, err := calculator.New(calculator.Config{
		Precision: uint32(cfg.Precision),
		MaxLength: cfg.MaxExpressionLength,
		MaxDepth:  cfg.MaxNestingDepth,
	})
	if err != nil {
		return fmt.Errorf("creating calculator: %w", err)
	}

	handler := httpapi.NewHandler(httpapi.NewServer(calc), httpapi.Options{
		Logger:          logger,
		RequestTimeout:  cfg.RequestTimeout,
		MaxRequestBytes: cfg.MaxRequestBytes,
	})

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.RequestTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// probe returns 0 if the local instance answers /healthz with 200.
func probe(port int) int {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/healthz", port))
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
