// Package config đọc cấu hình từ biến môi trường (externalized configuration).
// POC-002 bổ sung các biến điều khiển fan-out (06-architecture, mục 5).
package config

import (
	"os"
	"strconv"
)

// Config chứa toàn bộ cấu hình runtime của POC-002.
type Config struct {
	Port      string
	ClientDir string

	// FanoutStrategy: "direct" hoặc "queued" (Decision 9/10).
	FanoutStrategy string
	// WorkerCount: số worker của QueuedExecutor.
	WorkerCount int
	// QueueSize: sức chứa queue (số FanoutJob).
	QueueSize int
	// BatchSize: số follower mỗi batch (Decision 13).
	BatchSize int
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
