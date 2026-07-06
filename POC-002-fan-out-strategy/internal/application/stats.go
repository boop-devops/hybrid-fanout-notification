// Package application chứa tầng Application của Notification Context:
// PostService (điều phối), FanoutExecutor (cơ chế thực thi fan-out)
// và Stats (quan sát tối thiểu — chưa phải Monitoring, POC-007).
package application

import "sync/atomic"

// Stats là bộ đếm dùng chung, an toàn concurrent (08-data-model, mục 6).
//
// Ngữ nghĩa:
//   - Delivered: đếm theo LẦN ghi ra một connection (user 2 thiết bị = 2).
//   - Dropped:   đếm theo NOTIFICATION bị bỏ vì recipient Offline.
type Stats struct {
	Delivered  atomic.Int64
	Dropped    atomic.Int64
	JobsDone   atomic.Int64
	PostsTotal atomic.Int64
}
