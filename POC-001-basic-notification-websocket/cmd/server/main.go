// Command server là composition root của POC-001:
// wiring config → hub → application service → HTTP handler,
// kèm graceful shutdown theo SIGINT/SIGTERM.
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

	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/config"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/infrastructure/httpapi"
	ws "github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/infrastructure/websocket"
)

func main() {
	// Log ra stdout — Docker thu stdout/stderr (12-factor).
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg := config.Load()

	// ctx bị hủy khi nhận SIGINT/SIGTERM → graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// WebSocket Manager (Hub) — vòng lặp sự kiện chạy nền.
	hub := ws.NewHub(logger)
	go hub.Run(ctx)

	// Application Service — phụ thuộc vào port Broadcaster (Decision 6),
	// Hub là hiện thực Infrastructure của port đó.
	svc := application.NewNotificationService(hub, logger)

	handler := httpapi.NewHandler(svc, ws.ServeWS(hub, logger), cfg.ClientDir, logger)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
		// Chống slowloris cho phần REST; không ảnh hưởng WebSocket
		// (connection đã hijack sau khi upgrade).
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Shutdown khi nhận signal.
	go func() {
		<-ctx.Done()
		logger.Info("shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown error", "error", err)
		}
	}()

	logger.Info("server starting", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
