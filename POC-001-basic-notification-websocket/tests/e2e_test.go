//go:build e2e

package tests

import (
	"os"
	"testing"
	"time"
)

// TestPushScenario_E2E chạy kịch bản TC-001 → TC-006 trên một server thật
// (thường là container do docker compose khởi động — TC-007).
//
// Cách chạy (qua scripts/e2e.sh hoặc thủ công):
//
//	docker compose up -d --build
//	E2E_BASE_URL=http://localhost:8080 go test -tags e2e -count=1 ./tests/
func TestPushScenario_E2E(t *testing.T) {
	base := os.Getenv("E2E_BASE_URL")
	if base == "" {
		t.Skip("E2E_BASE_URL chưa được đặt — bỏ qua (chạy qua scripts/e2e.sh)")
	}

	// Server bên ngoài: không truy cập được Hub → chờ một khoảng ngắn
	// cho việc đăng ký connection hoàn tất (POC-001 at-most-once, không replay).
	settle := func(int) { time.Sleep(300 * time.Millisecond) }

	RunPushScenario(t, base, settle)
}
