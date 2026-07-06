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

// Notification là Entity trung tâm — POC-002 mở rộng với recipientId/postId
// (04-domain-model, mục 4.2): không còn notification vô chủ.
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
// postID cho phép rỗng về mặt kỹ thuật nhưng FanoutPolicy luôn gán từ Post.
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
