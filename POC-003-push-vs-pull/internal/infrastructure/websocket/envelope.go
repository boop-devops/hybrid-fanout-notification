// Package websocket là tầng Infrastructure giao Notification qua WebSocket —
// kế thừa nguyên vẹn từ POC-002 (Connection Index, selective delivery).
// POC-003: WebSocket CHỈ mang notification route push (+ broadcast baseline);
// post route pull không bao giờ xuất hiện ở đây (Decision 18).
package websocket

// TypeNotification là event type duy nhất tới thời điểm này (07-api-design).
const TypeNotification = "notification"

// Envelope là contract của mọi message trên WebSocket (kế thừa POC-001).
// Data của notification per-recipient có recipientId/postId; baseline
// broadcast (POC-001) gửi data không có hai field đó.
type Envelope struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}
