package tests

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/infrastructure/httpapi"
	ws "github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/infrastructure/websocket"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/socialgraph"
)

// TestFanoutScenario chạy toàn bộ kịch bản correctness với CẢ HAI strategy
// (10-poc-validation, mục 3: "cả bộ TC phải pass với cả direct và queued").
func TestFanoutScenario(t *testing.T) {
	for _, strategy := range []string{"direct", "queued"} {
		t.Run(strategy, func(t *testing.T) {
			stack := newStack(t, strategy)

			settle := func(n int) {
				waitFor(t, 2*time.Second, func() bool {
					return stack.hub.ClientCount() == n
				})
			}

			RunFanoutScenario(t, stack.srv.URL, settle)

			// Kiểm chứng riêng cho queued: worker thật sự đã xử lý job
			// và queue được tiêu thụ hết.
			if strategy == "queued" {
				waitFor(t, 3*time.Second, func() bool {
					return stack.stats.JobsDone.Load() >= 1 && stack.executor.QueueDepth() == 0
				})
			}
		})
	}
}

type stack struct {
	srv      *httptest.Server
	hub      *ws.Hub
	stats    *application.Stats
	executor application.FanoutExecutor
	graph    *socialgraph.Store
}

// newStack dựng toàn bộ hệ thống in-process (không network thật ngoài httptest).
func newStack(t *testing.T, strategy string) stack {
	return newStackOpts(t, strategy, 2, 16, 100)
}

// newStackOpts cho phép chỉnh worker/queue/batch — benchmark dùng để so sánh
// cấu hình (10-poc-validation, mục 4.2).
func newStackOpts(t *testing.T, strategy string, workers, queueSize, batchSize int) stack {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	stats := &application.Stats{}

	hub := ws.NewHub(stats, logger)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go hub.Run(ctx)

	graph := socialgraph.NewStore()

	var executor application.FanoutExecutor
	switch strategy {
	case "direct":
		executor = application.NewDirectExecutor(hub, logger)
	case "queued":
		q := application.NewQueuedExecutor(hub, stats, workers, queueSize, batchSize, logger)
		q.Start(ctx)
		executor = q
	default:
		t.Fatalf("unknown strategy %q", strategy)
	}

	postSvc := application.NewPostService(graph, executor, stats, logger)

	handler := httpapi.NewHandler(httpapi.Deps{
		Posts:      postSvc,
		Graph:      graph,
		Stats:      stats,
		Hub:        hub,
		QueueDepth: executor.QueueDepth,
		Strategy:   strategy,
		WS:         ws.ServeWS(hub, logger),
		ClientDir:  "../client",
		Logger:     logger,
	})

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return stack{srv: srv, hub: hub, stats: stats, executor: executor, graph: graph}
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
