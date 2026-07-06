package domain

import (
	"errors"
	"fmt"
)

// Route là kết quả quyết định của RoutePolicy cho MỘT post (Ubiquitous
// Language — 04-domain-model, mục 3). Giá trị đi thẳng ra API response
// (07-api-design, mục 3).
type Route string

const (
	// RoutePush — fan-out-on-write: trả chi phí lúc ghi, follower online
	// nhận real-time (đường POC-002).
	RoutePush Route = "push"
	// RoutePull — pull-on-read: chỉ lưu post, follower nhận khi hỏi.
	RoutePull Route = "pull"
)

// ErrInvalidThreshold: ngưỡng là tham số nghiệp vụ, phải ≥ 1
// (08-data-model, mục 7).
var ErrInvalidThreshold = errors.New("route threshold must be >= 1")

// RoutePolicy là Domain Service thứ hai của series (04-domain-model, mục 5.1):
// quyết định một Post đi đường push hay pull, dựa trên follower count so với
// ngưỡng.
//
// Vì sao là Domain Service? "Author lớn thì không fan-out ngay" là quyết định
// nghiệp vụ về chi phí và trải nghiệm — không thuộc Post (post không biết
// follower count), không thuộc Notification. Nó đứng TRƯỚC FanoutPolicy:
//
//	RoutePolicy  → post này đi đường NÀO?      (mọi post)
//	FanoutPolicy → AI nhận notification NÀO?   (chỉ route push)
//
// Thuần túy, không side effect — threshold inject từ cấu hình (Decision 14).
type RoutePolicy struct {
	threshold int
}

// NewRoutePolicy tạo policy với ngưỡng nghiệp vụ, đảm bảo invariant
// threshold ≥ 1.
func NewRoutePolicy(threshold int) (RoutePolicy, error) {
	if threshold < 1 {
		return RoutePolicy{}, fmt.Errorf("%w: got %d", ErrInvalidThreshold, threshold)
	}
	return RoutePolicy{threshold: threshold}, nil
}

// Decide áp Rule 3 (04-domain-model, mục 8):
// followerCount ≥ threshold → pull; ngược lại → push.
//
// Quyết định theo TỪNG post tại thời điểm đăng — author có thể đổi route
// giữa hai post nếu follower count thay đổi.
func (p RoutePolicy) Decide(followerCount int) Route {
	if followerCount >= p.threshold {
		return RoutePull
	}
	return RoutePush
}

// Threshold trả về ngưỡng đang áp dụng (expose qua /stats để người đọc
// stats hiểu được route — FR-009).
func (p RoutePolicy) Threshold() int {
	return p.threshold
}
