package domain

import "fmt"

// maxContentPreview: content dài hơn sẽ bị cắt trong message hiển thị
// (07-api-design, mục 5).
const maxContentPreview = 100

// FanoutPolicy là Domain Service đầu tiên của series (04-domain-model, mục 5).
//
// Nó trả lời câu hỏi nghiệp vụ: "từ một Post, AI nhận Notification NÀO?"
// — quy tắc không thuộc về Post (Post không biết follower) và không thuộc về
// Notification (notification là kết quả).
//
// Policy là Side-Effect-Free Function: không giao, không đếm, không biết
// Online/Offline. Cách THỰC THI (direct/queued) thuộc FanoutExecutor
// ở tầng Application — xem Decision 9.
type FanoutPolicy struct{}

// Fanout tạo một Notification per follower từ một Post.
//
// Rule 1 (04-domain-model, mục 8): chỉ follower trong danh sách nhận.
// Rule 2: mỗi follower một Notification riêng với recipientId của chính mình.
func (FanoutPolicy) Fanout(p Post, followers []string) ([]Notification, error) {
	message := buildMessage(p)

	notifications := make([]Notification, 0, len(followers))
	for _, followerID := range followers {
		n, err := NewNotification(followerID, p.ID, message)
		if err != nil {
			return nil, fmt.Errorf("fanout post %s to %q: %w", p.ID, followerID, err)
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

// buildMessage dựng nội dung hiển thị: "<authorId> vừa đăng: <content>"
// với content cắt tối đa maxContentPreview ký tự (theo rune, an toàn Unicode).
func buildMessage(p Post) string {
	content := p.Content
	if runes := []rune(content); len(runes) > maxContentPreview {
		content = string(runes[:maxContentPreview]) + "…"
	}
	return p.AuthorID + " vừa đăng: " + content
}
