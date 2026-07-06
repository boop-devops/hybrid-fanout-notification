// Package config đọc cấu hình từ biến môi trường —
// externalized configuration tối thiểu (07-api-design mục 6, Decision 8).
package config

import "os"

// Config chứa toàn bộ cấu hình runtime của POC-001.
type Config struct {
	// Port cho cả REST API và WebSocket (một tiến trình duy nhất).
	Port string
	// ClientDir là thư mục chứa client demo được serve tĩnh tại GET /.
	ClientDir string
}

// Load đọc config từ env, dùng default khi biến không được đặt.
func Load() Config {
	return Config{
		Port:      getEnv("PORT", "8080"),
		ClientDir: getEnv("CLIENT_DIR", "client"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
