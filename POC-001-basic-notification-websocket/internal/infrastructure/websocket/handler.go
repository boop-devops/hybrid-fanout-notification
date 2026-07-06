package websocket

import (
	"log/slog"
	"net/http"

	gorilla "github.com/gorilla/websocket"
)

// ServeWS trả về HTTP handler cho endpoint GET /ws (07-api-design, mục 6):
// nâng cấp HTTP → WebSocket (UC-001), đăng ký connection vào Hub,
// và khởi động cặp goroutine đọc/ghi cho client.
func ServeWS(hub *Hub, logger *slog.Logger) http.HandlerFunc {
	upgrader := gorilla.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		// POC-001 không có Authentication (02-requirements, mục 6)
		// → chấp nhận mọi Origin. Sẽ siết khi có Auth ở các POC sau.
		CheckOrigin: func(*http.Request) bool { return true },
	}

	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			// Upgrade đã tự trả HTTP error cho client.
			logger.Warn("websocket upgrade failed", "error", err)
			return
		}

		client := &Client{
			hub:    hub,
			conn:   conn,
			send:   make(chan []byte, sendBufferSize),
			logger: logger,
		}
		hub.register <- client

		go client.writePump()
		go client.readPump()
	}
}
