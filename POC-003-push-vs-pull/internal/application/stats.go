// Package application chứa tầng Application của Notification Context:
// PostService (đường ghi — route push/pull), PullService (đường đọc),
// FanoutExecutor (cơ chế thực thi fan-out — kế thừa POC-002)
// và Stats (quan sát tối thiểu — chưa phải Monitoring, POC-007).
package application

import "sync/atomic"

// Stats là bộ đếm dùng chung, an toàn concurrent (08-data-model, mục 6).
//
// Ngữ nghĩa (kế thừa POC-002 + nhóm mới của POC-003):
//   - Delivered:     đếm theo LẦN ghi ra một connection (đường push).
//   - Dropped:       đếm theo NOTIFICATION bị bỏ vì recipient Offline (push).
//   - PostsPush/PostsPull: số post theo route (cộng lại = PostsTotal).
//   - PullRequests:  số lần GET /notifications hợp lệ (kể cả kết quả rỗng).
//   - PullDelivered: tổng notification đã materialize và trả qua pull.
//
// So Delivered (công việc đường push) với PullDelivered (công việc đường
// pull) là số liệu trung tâm của 10-poc-validation, mục 4.3.
type Stats struct {
	Delivered  atomic.Int64
	Dropped    atomic.Int64
	JobsDone   atomic.Int64
	PostsTotal atomic.Int64

	PostsPush     atomic.Int64
	PostsPull     atomic.Int64
	PullRequests  atomic.Int64
	PullDelivered atomic.Int64
}
