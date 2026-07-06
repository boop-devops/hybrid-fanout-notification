// Package domain chứa tầng Domain của Notification Context (POC-002).
//
// Bổ sung so với POC-001: Post, Notification có recipientId/postId,
// và Domain Service đầu tiên — FanoutPolicy (04-domain-model).
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Lỗi vi phạm invariant của Post — API dịch thành 400 (07-api-design, mục 2).
var (
	ErrEmptyAuthor  = errors.New("post author must not be empty")
	ErrEmptyContent = errors.New("post content must not be empty")
)

// Post là Entity nguồn của sự kiện PostPublished.
// Post KHÔNG biết gì về follower hay notification (04-domain-model, mục 4.1).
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
