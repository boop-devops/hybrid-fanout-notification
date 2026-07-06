//go:build e2e

package tests

import (
	"os"
	"testing"
	"time"
)

// TestFanoutScenario_E2E chạy kịch bản correctness trên server thật
// (container do docker compose khởi động — TC-011).
//
// Cách chạy:
//
//	docker compose up -d --build
//	./scripts/e2e.sh          (hoặc E2E_BASE_URL=http://localhost:8080
//	                           go test -tags e2e -count=1 ./tests/)
//
// Lưu ý: server compose mặc định FANOUT_STRATEGY=queued; chạy lại với
// FANOUT_STRATEGY=direct docker compose up để kiểm cả hai (TC yêu cầu
// pass với cả hai strategy).
func TestFanoutScenario_E2E(t *testing.T) {
	base := os.Getenv("E2E_BASE_URL")
	if base == "" {
		t.Skip("E2E_BASE_URL chưa được đặt — bỏ qua (chạy qua scripts/e2e.sh)")
	}

	// Server ngoài tiến trình: không truy cập được Hub → chờ ngắn cho
	// việc đăng ký connection hoàn tất (at-most-once, không replay).
	settle := func(int) { time.Sleep(300 * time.Millisecond) }

	RunFanoutScenario(t, base, settle)
}
