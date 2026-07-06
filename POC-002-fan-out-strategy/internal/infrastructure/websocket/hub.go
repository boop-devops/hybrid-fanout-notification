package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/domain"
)

// Hub là WebSocket Manager: quản lý Active Connections, Connection Index
// và thực hiện giao message. Toàn bộ thay đổi state đi qua MỘT goroutine
// (Run) bằng channel — tránh data race không cần lock (kế thừa POC-001).
type Hub struct {
	// clients: tất cả Active Connections.
	clients map[*Client]struct{}
	// index: Connection Index — userId → tập connection của user đó
	// (multi-device). Chỉ được đọc/ghi trong goroutine Run.
	index map[string]map[*Client]struct{}

	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte
	deliver    chan domain.Notification

	clientCount atomic.Int64
	stats       *application.Stats
	logger      *slog.Logger
}

// NewHub khởi tạo Hub. Gọi go hub.Run(ctx) trước khi nhận connection.
func NewHub(stats *application.Stats, logger *slog.Logger) *Hub {
	return &Hub{
		clients:    make(map[*Client]struct{}),
		index:      make(map[string]map[*Client]struct{}),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte, 256),
		deliver:    make(chan domain.Notification, 1024),
		stats:      stats,
		logger:     logger,
	}
}

// Run là vòng lặp sự kiện của Hub — kết thúc khi ctx bị hủy.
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
			conns := h.index[c.userID]
			if conns == nil {
				conns = make(map[*Client]struct{})
				h.index[c.userID] = conns
			}
			conns[c] = struct{}{}
			h.clientCount.Store(int64(len(h.clients)))
			h.logger.Info("client connected",
				"userId", c.userID, "devices", len(conns), "active", len(h.clients))

		case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				h.drop(c)
				h.logger.Info("client disconnected",
					"userId", c.userID, "active", len(h.clients))
			}

		case msg := <-h.broadcast:
			// Baseline POC-001: gửi tới TẤT CẢ connection, bỏ qua index.
			for c := range h.clients {
				h.send(c, msg)
			}

		case n := <-h.deliver:
			// UC-004/005: selective — chỉ các connection của recipient.
			msg, err := json.Marshal(Envelope{Type: TypeNotification, Data: n})
			if err != nil {
				h.logger.Error("marshal envelope failed", "error", err)
				continue
			}
			conns := h.index[n.RecipientID]
			if len(conns) == 0 {
				// Recipient Offline → drop, đếm, không lỗi (Rule 3).
				h.stats.Dropped.Add(1)
				continue
			}
			for c := range conns {
				h.send(c, msg)
			}
		}
	}
}

// send enqueue message cho một client; buffer đầy (slow consumer) → drop
// connection — backpressure thật sự thuộc POC-006. Chỉ gọi từ Run.
func (h *Hub) send(c *Client, msg []byte) {
	select {
	case c.send <- msg:
		h.stats.Delivered.Add(1)
	default:
		h.drop(c)
		h.logger.Warn("client dropped: send buffer full", "userId", c.userID)
	}
}

// drop gỡ client khỏi clients + Connection Index. Chỉ gọi từ Run.
func (h *Hub) drop(c *Client) {
	delete(h.clients, c)
	if conns := h.index[c.userID]; conns != nil {
		delete(conns, c)
		if len(conns) == 0 {
			delete(h.index, c.userID)
		}
	}
	close(c.send)
	h.clientCount.Store(int64(len(h.clients)))
}

// Deliver hiện thực application.Deliverer — port một chiều, at-most-once.
// Enqueue vào event-loop; không chờ kết quả giao.
func (h *Hub) Deliver(n domain.Notification) {
	h.deliver <- n
}

// Broadcast gửi payload tới mọi connection (baseline POC-001 — FR-009).
func (h *Hub) Broadcast(data any) {
	msg, err := json.Marshal(Envelope{Type: TypeNotification, Data: data})
	if err != nil {
		h.logger.Error("marshal broadcast envelope failed", "error", err)
		return
	}
	h.broadcast <- msg
}

// ClientCount trả về số Active Connection hiện tại (an toàn concurrent).
func (h *Hub) ClientCount() int {
	return int(h.clientCount.Load())
}
