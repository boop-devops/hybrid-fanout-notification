package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/domain"
)

// Hub là "WebSocket Manager" trong 06-architecture (mục 7.3):
// quản lý Active Connections và broadcast Notification.
//
// Toàn bộ thay đổi state (register/unregister/broadcast) đi qua MỘT
// goroutine duy nhất (Run) bằng channel — tránh data race mà không cần lock.
type Hub struct {
	clients    map[*Client]struct{}
	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte

	// clientCount phục vụ test/quan sát mà không cần khóa map.
	clientCount atomic.Int64

	logger *slog.Logger
}

// NewHub khởi tạo Hub. Gọi go hub.Run(ctx) trước khi nhận connection.
func NewHub(logger *slog.Logger) *Hub {
	return &Hub{
		clients:    make(map[*Client]struct{}),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		// Buffer cho phép Broadcast trả về ngay trong điều kiện thường
		// (fire-and-forget). Đầy buffer = backpressure — xử lý ở POC-006.
		broadcast: make(chan []byte, 256),
		logger:    logger,
	}
}

// Run là vòng lặp sự kiện của Hub — chạy trong một goroutine riêng.
// Kết thúc khi ctx bị hủy (graceful shutdown).
func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			for c := range h.clients {
				h.drop(c)
			}
			return

		case c := <-h.register:
			h.clients[c] = struct{}{}
			h.clientCount.Store(int64(len(h.clients)))
			h.logger.Info("client connected", "active", len(h.clients))

		case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				h.drop(c)
				h.logger.Info("client disconnected", "active", len(h.clients))
			}

		case msg := <-h.broadcast:
			// UC-003: broadcast tới TẤT CẢ Active Connections
			// (POC-001 không có mapping User–Connection).
			for c := range h.clients {
				select {
				case c.send <- msg:
				default:
					// Client tiêu thụ quá chậm (send buffer đầy):
					// đóng connection — backpressure thật sự ở POC-006.
					h.drop(c)
					h.logger.Warn("client dropped: send buffer full")
				}
			}
		}
	}
}

// drop gỡ client khỏi danh sách và đóng kênh gửi của nó.
// Chỉ được gọi từ goroutine Run.
func (h *Hub) drop(c *Client) {
	delete(h.clients, c)
	close(c.send)
	h.clientCount.Store(int64(len(h.clients)))
}

// Broadcast hiện thực application.Broadcaster (port một chiều — Decision 6).
// Đóng gói Notification vào Envelope rồi enqueue; không chờ kết quả giao hàng.
func (h *Hub) Broadcast(n domain.Notification) {
	msg, err := json.Marshal(Envelope{Type: TypeNotification, Data: n})
	if err != nil {
		// Không thể xảy ra với Notification hợp lệ; log để quan sát.
		h.logger.Error("marshal envelope failed", "error", err)
		return
	}
	h.broadcast <- msg
}

// ClientCount trả về số Active Connection hiện tại (an toàn concurrent).
func (h *Hub) ClientCount() int {
	return int(h.clientCount.Load())
}
