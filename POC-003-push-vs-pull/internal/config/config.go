// Package config đọc cấu hình từ biến môi trường (externalized configuration).
// POC-003 bổ sung các biến điều khiển hybrid push/pull (06-architecture, mục 5).
package config

import (
	"os"
	"strconv"
)

// Config chứa toàn bộ cấu hình runtime của POC-003.
type Config struct {
	Port      string
	ClientDir string

	// FanoutStrategy: executor đường push — "direct" hoặc "queued"
	// (kế thừa Decision 9/10).
	FanoutStrategy string
	// WorkerCount: số worker của QueuedExecutor.
	WorkerCount int
	// QueueSize: sức chứa queue (số FanoutJob).
	QueueSize int
	// BatchSize: số follower mỗi batch (kế thừa Decision 13).
	BatchSize int

	// FanoutThreshold: follower count từ đây trở lên → route pull
	// (Decision 14). Mặc định 1000 — placeholder có căn cứ định tính,
	// giá trị thật rút từ benchmark (10-poc-validation, mục 5).
	FanoutThreshold int
	// PostStoreCap: số post giữ lại per author trong Post Store
	// (retention — Decision 16).
	PostStoreCap int
	// PullLimitDefault/PullLimitMax: giới hạn limit của GET /notifications.
	PullLimitDefault int
	PullLimitMax     int
}

// Load đọc config từ env, dùng default khi biến không được đặt/không hợp lệ.
func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		ClientDir:      getEnv("CLIENT_DIR", "client"),
		FanoutStrategy: getEnv("FANOUT_STRATEGY", "queued"),
		WorkerCount:    getEnvInt("WORKER_COUNT", 4),
		QueueSize:      getEnvInt("QUEUE_SIZE", 1024),
		BatchSize:      getEnvInt("BATCH_SIZE", 500),

		FanoutThreshold:  getEnvInt("FANOUT_THRESHOLD", 1000),
		PostStoreCap:     getEnvInt("POST_STORE_CAP", 100),
		PullLimitDefault: getEnvInt("PULL_LIMIT_DEFAULT", 50),
		PullLimitMax:     getEnvInt("PULL_LIMIT_MAX", 200),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getEnvInt: giá trị không phải số hoặc < 1 → dùng fallback (fail-safe cho POC).
func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}
