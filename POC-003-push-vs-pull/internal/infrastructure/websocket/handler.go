package websocket

import (
	"log/slog"
	"net/http"
	"strings"

	gorilla "github.com/gorilla/websocket"
)

// ServeWS trả về handler cho GET /ws?userId= (07-api-design, mục 5):
// validate định danh → upgrade → đăng ký vào Hub (kèm userId cho
// Connection Index) → khởi động cặp goroutine đọc/ghi.
func ServeWS(hub *Hub, logger *slog.Logger) http.HandlerFunc {
	upgrader := gorilla.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		// Chưa có Authentication (Decision 11) → chấp nhận mọi Origin.
		CheckOrigin: func(*http.Request) bool { return true },
	}

	return func(w http.ResponseWriter, r *http.Request) {
		// FR-001: userId bắt buộc — validate TRƯỚC khi upgrade
		// (sau upgrade không trả HTTP status được nữa).
		userID := strings.TrimSpace(r.URL.Query().Get("userId"))
		if userID == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"USERID_REQUIRED"}`))
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			logger.Warn("websocket upgrade failed", "error", err)
			return
		}

		client := &Client{
			hub:    hub,
			conn:   conn,
			send:   make(chan []byte, sendBufferSize),
			userID: userID,
			logger: logger,
		}
		hub.register <- client

		go client.writePump()
		go client.readPump()
	}
}
