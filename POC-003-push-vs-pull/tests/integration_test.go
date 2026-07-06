package tests

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/infrastructure/httpapi"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/infrastructure/poststore"
	ws "github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/infrastructure/websocket"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/socialgraph"
)

// TestHybridScenario chạy toàn bộ kịch bản correctness với CẢ HAI strategy
// đường push (10-poc-validation, mục 3) — route pull không phụ thuộc
// strategy nhưng chạy cả bộ để chắc executor không ảnh hưởng nhánh pull.
func TestHybridScenario(t *testing.T) {
	for _, strategy := range []string{"direct", "queued"} {
		t.Run(strategy, func(t *testing.T) {
			stack := newStack(t, stackOpts{strategy: strategy})

			settle := func(n int) {
				waitFor(t, 2*time.Second, func() bool {
					return stack.hub.ClientCount() == n
				})
			}

			RunHybridScenario(t, stack.srv.URL, settle)

			// Kiểm chứng riêng cho queued: worker thật sự đã xử lý job
			// (post route push) và queue được tiêu thụ hết.
			if strategy == "queued" {
				waitFor(t, 3*time.Second, func() bool {
					return stack.stats.JobsDone.Load() >= 1 && stack.executor.QueueDepth() == 0
				})
			}
		})
	}
}

// TestThresholdBoundary — TC-015: route đổi đúng tại biên ngưỡng.
// Stack threshold=3: author 2 follower → push; author 3 follower → pull.
func TestThresholdBoundary(t *testing.T) {
	stack := newStack(t, stackOpts{strategy: "direct", threshold: 3})
	base := stack.srv.URL

	postJSON(t, base+"/admin/seed", `{"authorId":"small","followerIds":["u1","u2"]}`,
		http.StatusOK, nil)
	postJSON(t, base+"/admin/seed", `{"authorId":"big","followerIds":["u1","u2","u3"]}`,
		http.StatusOK, nil)

	var res postDTO
	postJSON(t, base+"/posts", `{"authorId":"small","content":"x"}`, http.StatusAccepted, &res)
	if res.Route != "push" || res.Followers != 2 {
		t.Fatalf("small (2 follower, threshold 3): route=%q followers=%d, want push/2", res.Route, res.Followers)
	}

	postJSON(t, base+"/posts", `{"authorId":"big","content":"y"}`, http.StatusAccepted, &res)
	if res.Route != "pull" || res.Followers != 3 {
		t.Fatalf("big (3 follower, threshold 3): route=%q followers=%d, want pull/3 (biên: count ≥ threshold)", res.Route, res.Followers)
	}

	if got := stack.stats.PostsPush.Load(); got != 1 {
		t.Fatalf("postsPush = %d, want 1", got)
	}
	if got := stack.stats.PostsPull.Load(); got != 1 {
		t.Fatalf("postsPull = %d, want 1", got)
	}
	if got := stack.store.Len(); got != 1 {
		t.Fatalf("storedPosts = %d, want 1 (chỉ post route pull được lưu — Rule 4)", got)
	}

	// u1 follow cả hai — pull chỉ thấy post của "big" (post push không lưu).
	pull := pullGet(t, base, "u1", 0, 0)
	if len(pull.Items) != 1 || pull.Items[0].Notification.Message == "" {
		t.Fatalf("pull u1: %+v, want đúng 1 item (post của big)", pull.Items)
	}
}

// TestRingRetention — TC-017: ring buffer giữ đúng CAP post mới nhất.
// Stack threshold=1 (mọi post đi pull), cap=2.
func TestRingRetention(t *testing.T) {
	stack := newStack(t, stackOpts{strategy: "direct", threshold: 1, storeCap: 2})
	base := stack.srv.URL

	postJSON(t, base+"/admin/seed", `{"authorId":"celeb","followerIds":["u1"]}`,
		http.StatusOK, nil)

	for i := 1; i <= 3; i++ {
		var res postDTO
		postJSON(t, base+"/posts",
			fmt.Sprintf(`{"authorId":"celeb","content":"post %d"}`, i),
			http.StatusAccepted, &res)
		if res.Route != "pull" {
			t.Fatalf("post %d: route=%q, want pull (threshold=1)", i, res.Route)
		}
	}

	if got := stack.store.Len(); got != 2 {
		t.Fatalf("storedPosts = %d, want 2 (cap=2, post 1 bị đẩy ra)", got)
	}
	if got := stack.store.LatestSeq(); got != 3 {
		t.Fatalf("latestSeq = %d, want 3 (seq không tái sử dụng)", got)
	}

	// Pull từ 0: chỉ thấy 2 post mới nhất (seq 2, 3) — retention âm thầm.
	pull := pullGet(t, base, "u1", 0, 0)
	if len(pull.Items) != 2 {
		t.Fatalf("pull sau retention: %d item, want 2", len(pull.Items))
	}
	if pull.Items[0].Seq != 2 || pull.Items[1].Seq != 3 {
		t.Fatalf("seq = [%d %d], want [2 3]", pull.Items[0].Seq, pull.Items[1].Seq)
	}
}

// TestPullLimitClamp — limit vượt trần bị cắt xuống PullLimitMax (không lỗi).
func TestPullLimitClamp(t *testing.T) {
	stack := newStack(t, stackOpts{strategy: "direct", threshold: 1, limitMax: 2})
	base := stack.srv.URL

	postJSON(t, base+"/admin/seed", `{"authorId":"celeb","followerIds":["u1"]}`,
		http.StatusOK, nil)
	for i := 1; i <= 3; i++ {
		postJSON(t, base+"/posts",
			fmt.Sprintf(`{"authorId":"celeb","content":"post %d"}`, i),
			http.StatusAccepted, nil)
	}

	// limit=100 > max=2 → server cắt xuống 2, trả hasMore.
	pull := pullGet(t, base, "u1", 0, 100)
	if len(pull.Items) != 2 || !pull.HasMore {
		t.Fatalf("limit clamp: items=%d hasMore=%v, want 2/true", len(pull.Items), pull.HasMore)
	}
}

// --- stack in-process ---

type stackOpts struct {
	strategy  string
	workers   int
	queueSize int
	batchSize int
	threshold int
	storeCap  int
	limitDef  int
	limitMax  int
}

func (o *stackOpts) defaults() {
	if o.strategy == "" {
		o.strategy = "queued"
	}
	if o.workers == 0 {
		o.workers = 2
	}
	if o.queueSize == 0 {
		o.queueSize = 16
	}
	if o.batchSize == 0 {
		o.batchSize = 100
	}
	if o.threshold == 0 {
		o.threshold = 1000 // trùng default config — scenario tự đọc từ /stats
	}
	if o.storeCap == 0 {
		o.storeCap = 100
	}
	if o.limitDef == 0 {
		o.limitDef = 50
	}
	if o.limitMax == 0 {
		o.limitMax = 200
	}
}

type stack struct {
	srv      *httptest.Server
	hub      *ws.Hub
	stats    *application.Stats
	executor application.FanoutExecutor
	store    *poststore.Store
	graph    *socialgraph.Store
}

// newStack dựng toàn bộ hệ thống in-process (không network thật ngoài httptest).
func newStack(t *testing.T, opts stackOpts) stack {
	t.Helper()
	opts.defaults()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	stats := &application.Stats{}

	hub := ws.NewHub(stats, logger)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go hub.Run(ctx)

	graph := socialgraph.NewStore()
	store := poststore.New(opts.storeCap)

	routePolicy, err := domain.NewRoutePolicy(opts.threshold)
	if err != nil {
		t.Fatalf("NewRoutePolicy(%d): %v", opts.threshold, err)
	}

	var executor application.FanoutExecutor
	switch opts.strategy {
	case "direct":
		executor = application.NewDirectExecutor(hub, logger)
	case "queued":
		q := application.NewQueuedExecutor(hub, stats, opts.workers, opts.queueSize, opts.batchSize, logger)
		q.Start(ctx)
		executor = q
	default:
		t.Fatalf("unknown strategy %q", opts.strategy)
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

		Strategy:  opts.strategy,
		Threshold: routePolicy.Threshold(),

		PullLimitDefault: opts.limitDef,
		PullLimitMax:     opts.limitMax,

		WS:        ws.ServeWS(hub, logger),
		ClientDir: "../client",
		Logger:    logger,
	})

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return stack{srv: srv, hub: hub, stats: stats, executor: executor, store: store, graph: graph}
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
