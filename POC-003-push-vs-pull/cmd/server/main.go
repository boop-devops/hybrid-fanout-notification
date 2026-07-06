// Command server là composition root của POC-003: wiring config → hub →
// social graph (2 chiều) → route policy → post store → executor →
// post service + pull service → HTTP, kèm graceful shutdown (kế thừa).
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

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/config"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/infrastructure/httpapi"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/infrastructure/poststore"
	ws "github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/infrastructure/websocket"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/socialgraph"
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

	// Decision 16: Post Store — nơi post route pull chờ được đọc.
	store := poststore.New(cfg.PostStoreCap)

	// Decision 14: RoutePolicy — ngưỡng là tham số nghiệp vụ từ config.
	routePolicy, err := domain.NewRoutePolicy(cfg.FanoutThreshold)
	if err != nil {
		logger.Error("invalid FANOUT_THRESHOLD", "error", err)
		os.Exit(1)
	}

	// Kế thừa Decision 9/10: executor đường push theo cấu hình.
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

	postSvc := application.NewPostService(graph, routePolicy, executor, store, stats, logger)
	pullSvc := application.NewPullService(graph, store, stats, logger)

	handler := httpapi.NewHandler(httpapi.Deps{
		Posts: postSvc,
		Pull:  pullSvc,
		Graph: graph,
		Stats: stats,
		Hub:   hub,

		QueueDepth:  executor.QueueDepth,
		StoredPosts: store.Len,
		LatestSeq:   store.LatestSeq,

		Strategy:  cfg.FanoutStrategy,
		Threshold: routePolicy.Threshold(),

		PullLimitDefault: cfg.PullLimitDefault,
		PullLimitMax:     cfg.PullLimitMax,

		WS:        ws.ServeWS(hub, logger),
		ClientDir: cfg.ClientDir,
		Logger:    logger,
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
		"batchSize", cfg.BatchSize,
		"threshold", cfg.FanoutThreshold,
		"postStoreCap", cfg.PostStoreCap)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
