// Command server là composition root của POC-002: wiring config → hub →
// social graph → executor (theo FANOUT_STRATEGY) → post service → HTTP,
// kèm graceful shutdown (kế thừa POC-001).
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

	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/config"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/infrastructure/httpapi"
	ws "github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/infrastructure/websocket"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/socialgraph"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stats := &application.Stats{}

	hub := ws.NewHub(stats, logger)
	go hub.Run(ctx)

	graph := socialgraph.NewStore()

	// Decision 9/10: chọn executor theo cấu hình — nghiệp vụ không đổi.
	var executor application.FanoutExecutor
	switch cfg.FanoutStrategy {
	case "direct":
		executor = application.NewDirectExecutor(hub, logger)
	case "queued":
		queued := application.NewQueuedExecutor(
			hub, stats, cfg.WorkerCount, cfg.QueueSize, cfg.BatchSize, logger)
		queued.Start(ctx)
		executor = queued
	default:
		logger.Error("unknown FANOUT_STRATEGY", "value", cfg.FanoutStrategy)
		os.Exit(1)
	}

	postSvc := application.NewPostService(graph, executor, stats, logger)

	handler := httpapi.NewHandler(httpapi.Deps{
		Posts:      postSvc,
		Graph:      graph,
		Stats:      stats,
		Hub:        hub,
		QueueDepth: executor.QueueDepth,
		Strategy:   cfg.FanoutStrategy,
		WS:         ws.ServeWS(hub, logger),
		ClientDir:  cfg.ClientDir,
		Logger:     logger,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		logger.Info("shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown error", "error", err)
		}
	}()

	logger.Info("server starting",
		"port", cfg.Port,
		"strategy", cfg.FanoutStrategy,
		"workers", cfg.WorkerCount,
		"queueSize", cfg.QueueSize,
		"batchSize", cfg.BatchSize)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
