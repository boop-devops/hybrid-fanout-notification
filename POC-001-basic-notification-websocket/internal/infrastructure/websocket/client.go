package websocket

import (
	"log/slog"
	"time"

	gorilla "github.com/gorilla/websocket"
)

const (
	// writeWait: thời gian tối đa cho một lần ghi xuống connection.
	writeWait = 10 * time.Second

	// pongWait: không nhận được pong trong khoảng này → coi như chết.
	pongWait = 60 * time.Second

	// pingPeriod: chu kỳ gửi ping (phải < pongWait).
	pingPeriod = (pongWait * 9) / 10

	// maxMessageSize: client không gửi message nghiệp vụ (07-api-design mục 6),
	// giới hạn nhỏ để phòng lạm dụng.
	maxMessageSize = 512

	// sendBufferSize: số message chờ gửi tối đa cho một client.
	sendBufferSize = 256
)

// Client đại diện cho một Active Connection (Infrastructure object —
// 04-domain-model mục 4.3). Mỗi Client có đúng một goroutine đọc (readPump)
// và một goroutine ghi (writePump) — gorilla/websocket không cho phép
// nhiều goroutine cùng ghi trên một connection.
type Client struct {
	hub    *Hub
	conn   *gorilla.Conn
	send   chan []byte
	logger *slog.Logger
}

// readPump đọc từ connection cho tới khi lỗi/đóng.
// POC-001: client KHÔNG gửi message nghiệp vụ — đọc chỉ để:
//  1. phát hiện connection đóng,
//  2. xử lý pong (keep-alive).
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			if gorilla.IsUnexpectedCloseError(err, gorilla.CloseGoingAway, gorilla.CloseNormalClosure) {
				c.logger.Warn("connection closed unexpectedly", "error", err)
			}
			return
		}
		// Message từ client bị bỏ qua trong POC-001.
	}
}

// writePump chuyển message từ kênh send xuống connection,
// kèm ping định kỳ để giữ kết nối (NFR-003: kết nối liên tục).
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub đã drop client này (UC-005 hoặc slow consumer).
				_ = c.conn.WriteMessage(gorilla.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(gorilla.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(gorilla.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
