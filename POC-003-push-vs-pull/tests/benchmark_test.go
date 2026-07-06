//go:build bench

package tests

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	gorilla "github.com/gorilla/websocket"
)

// TestPushVsPullBenchmark đo số liệu cho bảng 4.1/4.2/4.3 của
// 10-poc-validation: cùng N follower, ép cả hai route bằng threshold —
//
//	push:  threshold = MaxInt (mọi post đi push, queued 4 worker) — POC-002
//	pull:  threshold = 1      (mọi post đi pull)
//
// và so: (a) latency POST /posts; (b) thời gian 20 client online "thấy"
// notification; (c) tổng công việc (delivered vs pullDelivered).
//
// Chạy: ./scripts/benchmark.sh
// (hoặc go test -tags bench -count=1 -v -run TestPushVsPullBenchmark ./tests/)
//
// Lưu ý: chạy in-process — số tuyệt đối phụ thuộc máy, chỉ so sánh TƯƠNG ĐỐI
// trong cùng lần chạy (10-poc-validation, mục 2).
func TestPushVsPullBenchmark(t *testing.T) {
	const onlineK = 20
	const postsPerRun = 10
	sizes := []int{10, 1_000, 100_000}

	fmt.Printf("\n=== POC-003 Benchmark — %d reader online, %d post/lần đo ===\n", onlineK, postsPerRun)
	fmt.Printf("%-6s %9s | %12s %12s | %16s | %s\n",
		"route", "N", "POST p50", "POST p95", "visible (20 rd)", "công việc server")

	for _, n := range sizes {
		runPushBench(t, n, onlineK, postsPerRun)
	}
	for _, n := range sizes {
		runPullBench(t, n, onlineK, postsPerRun)
	}
	fmt.Println()
}

// runPushBench — route push (threshold=∞): 20 client WS online nhận real-time.
// Tương đương benchmark POC-002 (queued 4 worker) — baseline so sánh.
func runPushBench(t *testing.T, n, onlineK, posts int) {
	t.Helper()

	stk := newStack(t, stackOpts{
		strategy: "queued", workers: 4, queueSize: 1024, batchSize: 500,
		threshold: math.MaxInt,
	})
	base := stk.srv.URL
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	author := "bench-push-" + suffix

	// 20 follower online (WebSocket thật) + N follower giả (offline).
	ids := make([]string, onlineK)
	conns := make([]*gorilla.Conn, onlineK)
	wsBase := "ws" + strings.TrimPrefix(base, "http")
	for i := range ids {
		ids[i] = fmt.Sprintf("bench-u%02d-%s", i, suffix)
		conn, _, err := gorilla.DefaultDialer.Dial(wsBase+"/ws?userId="+ids[i], nil)
		if err != nil {
			t.Fatalf("dial %s: %v", ids[i], err)
		}
		conns[i] = conn
	}
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()
	waitFor(t, 3*time.Second, func() bool { return stk.hub.ClientCount() == onlineK })

	idsJSON, _ := json.Marshal(ids)
	postJSON(t, base+"/admin/seed", fmt.Sprintf(
		`{"authorId":%q,"followers":%d,"followerIds":%s}`, author, n, idsJSON),
		http.StatusOK, nil)

	postLat := make([]time.Duration, 0, posts)
	var maxVisible time.Duration

	for p := 0; p < posts; p++ {
		t0 := time.Now()
		var res postDTO
		postJSON(t, base+"/posts", fmt.Sprintf(
			`{"authorId":%q,"content":"bench post %d"}`, author, p),
			http.StatusAccepted, &res)
		postLat = append(postLat, time.Since(t0))
		if res.Route != "push" {
			t.Fatalf("route = %q, want push (threshold=MaxInt)", res.Route)
		}

		// "Thấy" = CẢ 20 client online nhận notification của post này qua WS.
		for i, conn := range conns {
			env := readEnvelope(t, conn, 60*time.Second)
			if env.Data.RecipientID != ids[i] {
				t.Fatalf("client %d: recipientId = %q, want %q", i, env.Data.RecipientID, ids[i])
			}
		}
		if d := time.Since(t0); d > maxVisible {
			maxVisible = d
		}
	}

	p50, p95 := percentiles(postLat)
	// Công việc đường push sau `posts` post: (N + 20) notification/post.
	work := fmt.Sprintf("delivered=%d dropped=%d (≈(N+%d)×%d)",
		stk.stats.Delivered.Load(), stk.stats.Dropped.Load(), onlineK, posts)
	fmt.Printf("%-6s %9d | %12s %12s | %16s | %s\n",
		"push", n+onlineK, round(p50), round(p95), round(maxVisible), work)
}

// runPullBench — route pull (threshold=1): 20 reader pull qua HTTP sau mỗi
// post. "Thấy" = GET /notifications trả về post (đo latency GET — thời điểm
// client HỎI là quyết định của client, Decision 18).
func runPullBench(t *testing.T, n, onlineK, posts int) {
	t.Helper()

	stk := newStack(t, stackOpts{strategy: "queued", threshold: 1})
	base := stk.srv.URL
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	author := "bench-pull-" + suffix

	// 20 reader thật (không cần WebSocket — pull là HTTP) + N follower giả.
	ids := make([]string, onlineK)
	for i := range ids {
		ids[i] = fmt.Sprintf("bench-r%02d-%s", i, suffix)
	}
	idsJSON, _ := json.Marshal(ids)
	postJSON(t, base+"/admin/seed", fmt.Sprintf(
		`{"authorId":%q,"followers":%d,"followerIds":%s}`, author, n, idsJSON),
		http.StatusOK, nil)

	cursors := make([]int64, onlineK)
	postLat := make([]time.Duration, 0, posts)
	getLat := make([]time.Duration, 0, posts*onlineK)
	var maxVisible time.Duration

	for p := 0; p < posts; p++ {
		t0 := time.Now()
		var res postDTO
		postJSON(t, base+"/posts", fmt.Sprintf(
			`{"authorId":%q,"content":"bench post %d"}`, author, p),
			http.StatusAccepted, &res)
		postLat = append(postLat, time.Since(t0))
		if res.Route != "pull" {
			t.Fatalf("route = %q, want pull (threshold=1)", res.Route)
		}

		// "Thấy" = từng reader pull một lần và nhận đúng post mới.
		for i := range ids {
			g0 := time.Now()
			pr := pullGet(t, base, ids[i], cursors[i], 0)
			getLat = append(getLat, time.Since(g0))
			if len(pr.Items) != 1 {
				t.Fatalf("reader %d post %d: %d item, want 1", i, p, len(pr.Items))
			}
			if pr.Items[0].Notification.RecipientID != ids[i] {
				t.Fatalf("reader %d: recipientId = %q, want %q",
					i, pr.Items[0].Notification.RecipientID, ids[i])
			}
			cursors[i] = pr.NextCursor
		}
		if d := time.Since(t0); d > maxVisible {
			maxVisible = d
		}
	}

	p50, p95 := percentiles(postLat)
	g50, g95 := percentiles(getLat)
	work := fmt.Sprintf("pullDelivered=%d (≈%d reader×%d); GET p50=%s p95=%s",
		stk.stats.PullDelivered.Load(), onlineK, posts, round(g50), round(g95))
	fmt.Printf("%-6s %9d | %12s %12s | %16s | %s\n",
		"pull", n+onlineK, round(p50), round(p95), round(maxVisible), work)
}

func percentiles(ds []time.Duration) (p50, p95 time.Duration) {
	if len(ds) == 0 {
		return 0, 0
	}
	sorted := make([]time.Duration, len(ds))
	copy(sorted, ds)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	p50 = sorted[len(sorted)/2]
	p95 = sorted[min((len(sorted)*95)/100, len(sorted)-1)]
	return p50, p95
}

func round(d time.Duration) time.Duration {
	return d.Round(100 * time.Microsecond)
}
