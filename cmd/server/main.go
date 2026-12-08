package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/biseraardiene/pba_stats/internal/game"
	"github.com/biseraardiene/pba_stats/internal/httpapi"
)

func main() {
	addr := os.Getenv("PBA_STATS_ADDR")
	if addr == "" {
		addr = "127.0.1.1:8088"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           httpapi.New(game.EmptyRepository{}),
		ReadHeaderTimeout: 500 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown failed", "error", err)
		}
	}()

	slog.Info("starting PBA stats server", "address", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
