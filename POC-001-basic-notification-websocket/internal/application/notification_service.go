// Package application chứa tầng Application của Notification Context.
//
// NotificationService là Application Service (04-domain-model, mục 5):
// nó KHÔNG chứa business logic riêng, chỉ điều phối luồng
// "nhận yêu cầu → tạo Notification → chuyển cho Broadcaster".
package application

import (
	"log/slog"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/domain"
)

// Broadcaster là port MỘT CHIỀU (fire-and-forget) sang tầng Infrastructure
// — Decision 6 trong 06-architecture:
//   - Không trả về kết quả giao hàng → delivery semantics: at-most-once.
//   - Đây là seam sẽ được thay bằng Message Broker ở POC-007
//     mà không đổi thiết kế.
type Broadcaster interface {
	Broadcast(n domain.Notification)
}

// NotificationService điều phối use case UC-002 (Tạo Notification)
// và kích hoạt UC-003 (Push Notification).
type NotificationService struct {
	broadcaster Broadcaster
	logger      *slog.Logger
}

// NewNotificationService khởi tạo Application Service.
func NewNotificationService(b Broadcaster, logger *slog.Logger) *NotificationService {
	return &NotificationService{broadcaster: b, logger: logger}
}

// CreateNotification tạo Notification mới rồi phát sự kiện NotificationCreated.
//
// Hàm trả về ngay sau khi tạo — KHÔNG chờ kết quả giao hàng
// (201 Created ≠ Delivered, xem 07-api-design mục 4).
// Trong POC-001, "phát sự kiện" là lời gọi hàm trực tiếp tới Broadcaster;
// các POC sau sẽ chuyển thành Domain Event thật sự trên Message Broker.
func (s *NotificationService) CreateNotification(message string) (domain.Notification, error) {
	n, err := domain.NewNotification(message)
	if err != nil {
		return domain.Notification{}, err
	}

	// NotificationCreated → broadcast (one-way, at-most-once).
	s.broadcaster.Broadcast(n)

	s.logger.Info("notification created", "id", n.ID)
	return n, nil
}
