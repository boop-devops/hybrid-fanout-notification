package domain

import "fmt"

// maxContentPreview: content dài hơn sẽ bị cắt trong message hiển thị
// (kế thừa POC-002).
const maxContentPreview = 100

// BuildNotification dựng MỘT Notification từ (post, recipient) — quy tắc
// nghiệp vụ chung cho CẢ HAI đường (04-domain-model, mục 5.2):
//   - đường push: FanoutPolicy.Fanout gọi cho từng follower lúc ghi;
//   - đường pull: PullService gọi cho user đang pull lúc đọc
//     (materialize-on-read).
//
// Nhờ dùng chung, notification hai đường giống hệt nhau về message/schema —
// push/pull là quyết định hạ tầng, trong suốt với người nhận.
func BuildNotification(p Post, recipientID string) (Notification, error) {
	return NewNotification(recipientID, p.ID, buildMessage(p))
}

// FanoutPolicy là Domain Service kế thừa POC-002: từ một Post, AI nhận
// Notification NÀO — một notification per follower, thuần túy, không side
// effect. Cách THỰC THI (direct/queued) thuộc FanoutExecutor (Decision 9).
//
// POC-003: FanoutPolicy chỉ chạy trên route push (RoutePolicy quyết định
// trước đó — xem route_policy.go).
type FanoutPolicy struct{}

// Fanout tạo một Notification per follower từ một Post.
//
// Rule 1–2 (04-domain-model, mục 8): chỉ follower trong danh sách nhận,
// mỗi người một Notification riêng với recipientId của chính mình.
func (FanoutPolicy) Fanout(p Post, followers []string) ([]Notification, error) {
	notifications := make([]Notification, 0, len(followers))
	for _, followerID := range followers {
		n, err := BuildNotification(p, followerID)
		if err != nil {
			return nil, fmt.Errorf("fanout post %s to %q: %w", p.ID, followerID, err)
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

// buildMessage dựng nội dung hiển thị: "<authorId> vừa đăng: <content>"
// với content cắt tối đa maxContentPreview ký tự (theo rune, an toàn Unicode).
// Không đổi so với POC-002 — bảo đảm message pull ≡ message push.
func buildMessage(p Post) string {
	content := p.Content
	if runes := []rune(content); len(runes) > maxContentPreview {
		content = string(runes[:maxContentPreview]) + "…"
	}
	return p.AuthorID + " vừa đăng: " + content
}
