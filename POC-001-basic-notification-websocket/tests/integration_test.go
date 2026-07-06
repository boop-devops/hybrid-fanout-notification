package tests

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/infrastructure/httpapi"
	ws "github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/infrastructure/websocket"
)

// TestPushScenario_InProcess dựng toàn bộ stack trong tiến trình test
// (httptest) và chạy kịch bản TC-001 → TC-006.
func TestPushScenario_InProcess(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	hub := ws.NewHub(logger)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go hub.Run(ctx)

	svc := application.NewNotificationService(hub, logger)
	handler := httpapi.NewHandler(svc, ws.ServeWS(hub, logger), "../client", logger)

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	// In-process: chờ Hub đăng ký đủ n client (deterministic, không sleep mù).
	settle := func(n int) {
		waitFor(t, 2*time.Second, func() bool { return hub.ClientCount() == n })
	}

	RunPushScenario(t, srv.URL, settle)

	// TC-005 (phía server): scenario đóng conn1 chủ động và defer đóng conn2
	// khi return → Hub phải giải phóng TOÀN BỘ connection (count về 0).
	waitFor(t, 2*time.Second, func() bool { return hub.ClientCount() == 0 })
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("waitFor: điều kiện không đạt trong thời gian chờ")
}
