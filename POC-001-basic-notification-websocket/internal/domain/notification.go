// Package domain chứa tầng Domain của Notification Context (POC-001).
//
// Theo 04-domain-model: Notification là Entity trung tâm, được phân biệt
// bằng identity (ID). Invariant được đảm bảo ngay tại factory — không thể
// tồn tại một Notification không hợp lệ trong hệ thống.
package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrEmptyMessage báo hiệu vi phạm invariant "message không được rỗng"
// (04-domain-model, mục 4.2). Tầng API dịch lỗi này thành 400 MESSAGE_REQUIRED.
var ErrEmptyMessage = errors.New("notification message must not be empty")

// Notification là Entity trung tâm của Notification Context.
//
// POC-001 chưa có recipientId (broadcast tới mọi Active Connection);
// recipientId sẽ được bổ sung ở POC-002 (Fan-out).
// Không có field status — POC-001 không theo dõi trạng thái giao hàng
// (Delivery Status thuộc POC-005).
type Notification struct {
	ID        string    `json:"id"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

// NewNotification là factory duy nhất để tạo Notification.
//
// Đảm bảo invariant khi tạo:
//   - message không được rỗng (sau khi trim khoảng trắng).
//
// Việc tạo thành công tương ứng với sự kiện NotificationCreated
// trong Ubiquitous Language (04-domain-model, mục 8 Rule 1).
func NewNotification(message string) (Notification, error) {
	if strings.TrimSpace(message) == "" {
		return Notification{}, ErrEmptyMessage
	}

	id, err := newUUIDv4()
	if err != nil {
		return Notification{}, fmt.Errorf("generate notification id: %w", err)
	}

	return Notification{
		ID:        id,
		Message:   message,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// newUUIDv4 sinh UUID version 4 (RFC 4122) bằng crypto/rand.
// Tự viết ~15 dòng để giữ dependency tối thiểu (Decision 7).
func newUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122

	var dst [32]byte
	hex.Encode(dst[:], b[:])

	return fmt.Sprintf("%s-%s-%s-%s-%s",
		dst[0:8], dst[8:12], dst[12:16], dst[16:20], dst[20:32]), nil
}
