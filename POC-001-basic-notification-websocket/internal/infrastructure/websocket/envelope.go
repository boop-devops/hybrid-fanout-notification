// Package websocket là tầng Infrastructure hiện thực việc giao Notification
// qua WebSocket (04-domain-model mục 9: WebSocket chỉ là kênh vận chuyển;
// domain không phụ thuộc package này — chiều phụ thuộc là
// websocket → application/domain).
package websocket

// TypeNotification là event type duy nhất của POC-001 (07-api-design, mục 7).
const TypeNotification = "notification"

// Envelope là contract của mọi message trên WebSocket (07-api-design, mục 8).
//
// Field Type là discriminator — POC-004/005 sẽ bổ sung các type mới
// (presence, ack, replay...) mà không gây breaking change cho client.
type Envelope struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}
