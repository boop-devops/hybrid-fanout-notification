//go:build bench

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	gorilla "github.com/gorilla/websocket"
)

// TestFanoutBenchmark đo số liệu cho bảng 4.1/4.2 của 10-poc-validation:
// API latency của POST /posts và thời gian giao đủ cho 20 client online,
// theo N follower và strategy/số worker.
//
// Chạy: ./scripts/benchmark.sh   (hoặc go test -tags bench -count=1 -v -run TestFanoutBenchmark ./tests/)
//
// Lưu ý: chạy in-process — số tuyệt đối phụ thuộc máy, chỉ so sánh TƯƠNG ĐỐI
// trong cùng lần chạy (10-poc-validation, mục 2).
func TestFanoutBenchmark(t *testing.T) {
	const onlineK = 20
	const postsPerRun = 10
	sizes := []int{10, 1_000, 100_000}

	type variant struct {
		label    string
		strategy string
		workers  int
	}
	variants := []variant{
		{"direct", "direct", 0},
		{"queued-4w", "queued", 4},
		{"queued-8w", "queued", 8},
	}

	fmt.Printf("\n=== POC-002 Benchmark — %d client online, %d post/lần đo ===\n", onlineK, postsPerRun)
	fmt.Printf("%-10s %9s | %12s %12s | %14s | %s\n",
		"variant", "N", "API p50", "API p95", "deliver max", "ghi chú")

	for _, v := range variants {
		for _, n := range sizes {
			runBench(t, v.label, v.strategy, v.workers, n, onlineK, postsPerRun)
		}
	}
	fmt.Println()
}

func runBench(t *testing.T, label, strategy string, workers, n, onlineK, posts int) {
	t.Helper()

	var stk stack
	if strategy == "direct" {
		stk = newStackOpts(t, "direct", 0, 0, 0)
	} else {
		stk = newStackOpts(t, "queued", workers, 1024, 500)
	}
	base := stk.srv.URL
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	author := "bench-author-" + suffix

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

	latencies := make([]time.Duration, 0, posts)
	var maxDeliver time.Duration

	for p := 0; p < posts; p++ {
		t0 := time.Now()
		postJSON(t, base+"/posts", fmt.Sprintf(
			`{"authorId":%q,"content":"bench post %d"}`, author, p),
			http.StatusAccepted, nil)
		latencies = append(latencies, time.Since(t0))

		// Chờ CẢ 20 client online nhận notification của post này.
		for i, conn := range conns {
			env := readEnvelope(t, conn, 60*time.Second)
			if env.Data.RecipientID != ids[i] {
				t.Fatalf("client %d: recipientId = %q, want %q", i, env.Data.RecipientID, ids[i])
			}
		}
		if d := time.Since(t0); d > maxDeliver {
			maxDeliver = d
		}
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p50 := latencies[len(latencies)/2]
	p95 := latencies[min((len(latencies)*95)/100, len(latencies)-1)]

	note := ""
	if strategy == "queued" {
		note = fmt.Sprintf("jobsDone=%d", stk.stats.JobsDone.Load())
	}
	fmt.Printf("%-10s %9d | %12s %12s | %14s | %s\n",
		label, n+onlineK, round(p50), round(p95), round(maxDeliver), note)
}

func round(d time.Duration) time.Duration {
	return d.Round(100 * time.Microsecond)
}
