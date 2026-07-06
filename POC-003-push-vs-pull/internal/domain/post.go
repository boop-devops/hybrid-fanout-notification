// Package domain chứa tầng Domain của Notification Context (POC-003).
//
// Kế thừa POC-002: Post, Notification (recipientId/postId), FanoutPolicy.
// Bổ sung POC-003: RoutePolicy (push vs pull theo ngưỡng) và BuildNotification
// — quy tắc dựng notification tách chung cho cả hai đường (04-domain-model).
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Lỗi vi phạm invariant của Post — API dịch thành 400 (07-api-design, mục 3).
var (
	ErrEmptyAuthor  = errors.New("post author must not be empty")
	ErrEmptyContent = errors.New("post content must not be empty")
)

// Post là Entity nguồn của sự kiện PostPublished (kế thừa POC-002).
//
// POC-003 không đổi cấu trúc — thay đổi nằm ở VÒNG ĐỜI: post route pull
// được lưu vào Post Store và đọc lại nhiều lần (08-data-model, mục 2.1).
// Sequence KHÔNG phải field của Post: nó do Post Store gán khi lưu
// (04-domain-model, mục 4.1).
type Post struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"authorId"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// NewPost là factory duy nhất tạo Post, đảm bảo invariant:
//   - authorId không rỗng
//   - content không rỗng (sau trim)
func NewPost(authorID, content string) (Post, error) {
	if strings.TrimSpace(authorID) == "" {
		return Post{}, ErrEmptyAuthor
	}
	if strings.TrimSpace(content) == "" {
		return Post{}, ErrEmptyContent
	}

	id, err := NewID()
	if err != nil {
		return Post{}, fmt.Errorf("generate post id: %w", err)
	}

	return Post{
		ID:        id,
		AuthorID:  authorID,
		Content:   content,
		CreatedAt: time.Now().UTC(),
	}, nil
}
