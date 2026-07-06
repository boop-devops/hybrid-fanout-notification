// Package httpapi là tầng Infrastructure cho REST API (07-api-design).
// Nó chỉ dịch HTTP ↔ domain: validate hình thức request, gọi Application
// Service, và dịch domain error thành HTTP status.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc001/internal/domain"
)

type createNotificationRequest struct {
	Message string `json:"message"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// NewHandler lắp toàn bộ route của POC-001 (07-api-design, mục 3):
//
//	POST /notifications  — tạo Notification (UC-002)
//	GET  /health         — liveness check (Docker healthcheck)
//	GET  /ws             — WebSocket endpoint (UC-001)
//	GET  /               — client demo (static)
func NewHandler(svc *application.NotificationService, wsHandler http.Handler, clientDir string, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /notifications", createNotification(svc, logger))
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /ws", wsHandler)
	mux.Handle("GET /", http.FileServer(http.Dir(clientDir)))

	return mux
}

func createNotification(svc *application.NotificationService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createNotificationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "INVALID_BODY"}, logger)
			return
		}

		n, err := svc.CreateNotification(req.Message)
		switch {
		case errors.Is(err, domain.ErrEmptyMessage):
			// Domain invariant bị vi phạm → 400 (07-api-design, mục 5).
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "MESSAGE_REQUIRED"}, logger)
			return
		case err != nil:
			logger.Error("create notification failed", "error", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "INTERNAL_ERROR"}, logger)
			return
		}

		// 201 Created = ĐÃ TẠO, không đảm bảo đã giao (at-most-once).
		writeJSON(w, http.StatusCreated, n, logger)
	}
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func writeJSON(w http.ResponseWriter, status int, body any, logger *slog.Logger) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("write response failed", "error", err)
	}
}
