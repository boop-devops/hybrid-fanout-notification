package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Lỗi vi phạm invariant của Notification.
var (
	ErrEmptyRecipient = errors.New("notification recipient must not be empty")
	ErrEmptyMessage   = errors.New("notification message must not be empty")
)

// Notification là Entity trung tâm — cấu trúc kế thừa nguyên vẹn POC-002.
//
// POC-003 không đổi field, đổi THỜI ĐIỂM sinh ra (04-domain-model, mục 4.2):
//   - đường push: tạo lúc ghi (fan-out) — như POC-002;
//   - đường pull: tạo lúc đọc (materialize-on-read), không lưu — hai lần pull
//     cùng post cho hai id khác nhau; dedup (nếu cần) theo postId.
//
// Vẫn KHÔNG có field status — không theo dõi trạng thái giao hàng (POC-005).
type Notification struct {
	ID          string    `json:"id"`
	RecipientID string    `json:"recipientId"`
	PostID      string    `json:"postId"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"createdAt"`
}

// NewNotification là factory duy nhất tạo Notification, đảm bảo invariant:
//   - recipientId không rỗng
//   - message không rỗng (sau trim)
//
// postID cho phép rỗng về mặt kỹ thuật nhưng cả hai đường đều gán từ Post
// (qua BuildNotification).
func NewNotification(recipientID, postID, message string) (Notification, error) {
	if strings.TrimSpace(recipientID) == "" {
		return Notification{}, ErrEmptyRecipient
	}
	if strings.TrimSpace(message) == "" {
		return Notification{}, ErrEmptyMessage
	}

	id, err := NewID()
	if err != nil {
		return Notification{}, fmt.Errorf("generate notification id: %w", err)
	}

	return Notification{
		ID:          id,
		RecipientID: recipientID,
		PostID:      postID,
		Message:     message,
		CreatedAt:   time.Now().UTC(),
	}, nil
}
