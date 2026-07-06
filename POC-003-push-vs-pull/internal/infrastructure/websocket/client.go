package websocket

import (
	"log/slog"
	"time"

	gorilla "github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
	sendBufferSize = 256
)

// Client đại diện cho một Active Connection, giờ GẮN VỚI một userId
// (Connection Index — 06-architecture, mục 3.1). Mỗi Client có đúng một
// goroutine đọc và một goroutine ghi (gorilla không cho phép concurrent write).
type Client struct {
	hub    *Hub
	conn   *gorilla.Conn
	send   chan []byte
	userID string
	logger *slog.Logger
}

// readPump: client không gửi message nghiệp vụ — đọc để phát hiện đóng
// kết nối và xử lý pong (kế thừa POC-001).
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
				c.logger.Warn("connection closed unexpectedly", "userId", c.userID, "error", err)
			}
			return
		}
	}
}

// writePump: chuyển message từ kênh send xuống connection + ping định kỳ.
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
