// Package httpapi là tầng Infrastructure cho REST API (07-api-design):
// dịch HTTP ↔ domain, không chứa nghiệp vụ.
//
// POC-003 thêm GET /notifications (pull-on-read) — cùng path với POST
// /notifications (baseline broadcast): hai thao tác khác nhau trên cùng
// resource, tách bằng method pattern của ServeMux.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/socialgraph"
)

// Broadcaster là phần Hub mà baseline POC-001 cần (kế thừa FR).
type Broadcaster interface {
	Broadcast(data any)
	ClientCount() int
}

// Deps gom dependency của handler — tránh danh sách tham số dài.
type Deps struct {
	Posts *application.PostService
	Pull  *application.PullService
	Graph *socialgraph.Store
	Stats *application.Stats
	Hub   Broadcaster

	// Gauge cho /stats (07-api-design, mục 6).
	QueueDepth  func() int
	StoredPosts func() int
	LatestSeq   func() int64

	Strategy  string
	Threshold int

	// Giới hạn đường pull (NFR-004).
	PullLimitDefault int
	PullLimitMax     int

	WS        http.Handler
	ClientDir string
	Logger    *slog.Logger
}

type errorResponse struct {
	Error string `json:"error"`
}

// NewHandler lắp toàn bộ route của POC-003 (07-api-design, mục 1).
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /posts", createPost(d))
	mux.HandleFunc("GET /notifications", pullNotifications(d))
	mux.HandleFunc("POST /admin/seed", seed(d))
	mux.HandleFunc("GET /stats", stats(d))
	mux.HandleFunc("POST /notifications", broadcastBaseline(d))
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /ws", d.WS)
	mux.Handle("GET /", http.FileServer(http.Dir(d.ClientDir)))

	return mux
}

// ---------------------------------------------------------------------------
// POST /posts — UC-003 (07-api-design, mục 3)
// ---------------------------------------------------------------------------

type createPostRequest struct {
	AuthorID string `json:"authorId"`
	Content  string `json:"content"`
}

type createPostResponse struct {
	Post      domain.Post `json:"post"`
	Followers int         `json:"followers"`
	Route     string      `json:"route"`
	Strategy  string      `json:"strategy"`
}

func createPost(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createPostRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "INVALID_BODY"}, d.Logger)
			return
		}

		post, followers, route, err := d.Posts.CreatePost(req.AuthorID, req.Content)
		switch {
		case errors.Is(err, domain.ErrEmptyAuthor):
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "AUTHOR_REQUIRED"}, d.Logger)
			return
		case errors.Is(err, domain.ErrEmptyContent):
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "CONTENT_REQUIRED"}, d.Logger)
			return
		case err != nil:
			d.Logger.Error("create post failed", "error", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "INTERNAL_ERROR"}, d.Logger)
			return
		}

		// 202 Accepted theo route (kế thừa Decision 12):
		// push — fan-out đã bắt đầu; pull — post đã nằm trong Post Store.
		writeJSON(w, http.StatusAccepted, createPostResponse{
			Post:      post,
			Followers: followers,
			Route:     string(route),
			Strategy:  d.Strategy,
		}, d.Logger)
	}
}

// ---------------------------------------------------------------------------
// GET /notifications — UC-006, Pull-on-Read (07-api-design, mục 2)
// ---------------------------------------------------------------------------

type pullItem struct {
	Seq          int64               `json:"seq"`
	Notification domain.Notification `json:"notification"`
}

type pullResponse struct {
	UserID     string     `json:"userId"`
	Items      []pullItem `json:"items"`
	NextCursor int64      `json:"nextCursor"`
	HasMore    bool       `json:"hasMore"`
}

func pullNotifications(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		userID := strings.TrimSpace(q.Get("userId"))
		if userID == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "USERID_REQUIRED"}, d.Logger)
			return
		}

		afterSeq := int64(0)
		if raw := q.Get("afterSeq"); raw != "" {
			v, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || v < 0 {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: "INVALID_AFTER_SEQ"}, d.Logger)
				return
			}
			afterSeq = v
		}

		limit := d.PullLimitDefault
		if raw := q.Get("limit"); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 1 {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: "INVALID_LIMIT"}, d.Logger)
				return
			}
			limit = v
		}
		// Vượt trần → cắt xuống max, không lỗi (07-api-design, mục 2).
		if limit > d.PullLimitMax {
			limit = d.PullLimitMax
		}

		result, err := d.Pull.Pull(userID, afterSeq, limit)
		if err != nil {
			d.Logger.Error("pull failed", "userId", userID, "error", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "INTERNAL_ERROR"}, d.Logger)
			return
		}

		// items luôn là mảng (kể cả rỗng — 200, không phải 404).
		items := make([]pullItem, 0, len(result.Items))
		for _, it := range result.Items {
			items = append(items, pullItem{Seq: it.Seq, Notification: it.Notification})
		}

		writeJSON(w, http.StatusOK, pullResponse{
			UserID:     userID,
			Items:      items,
			NextCursor: result.NextCursor,
			HasMore:    result.HasMore,
		}, d.Logger)
	}
}

// ---------------------------------------------------------------------------
// POST /admin/seed — UC-002 (kế thừa POC-002; server ghi cả hai chiều graph)
// ---------------------------------------------------------------------------

type seedRequest struct {
	AuthorID    string   `json:"authorId"`
	Followers   *int     `json:"followers,omitempty"`
	FollowerIDs []string `json:"followerIds,omitempty"`
}

type seedResponse struct {
	AuthorID       string `json:"authorId"`
	TotalFollowers int    `json:"totalFollowers"`
}

func seed(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req seedRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "INVALID_BODY"}, d.Logger)
			return
		}
		if strings.TrimSpace(req.AuthorID) == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "AUTHOR_REQUIRED"}, d.Logger)
			return
		}

		generated := 0
		if req.Followers != nil {
			if *req.Followers < 0 {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: "INVALID_FOLLOWERS"}, d.Logger)
				return
			}
			generated = *req.Followers
		}

		d.Graph.SeedGenerated(req.AuthorID, generated)
		d.Graph.Add(req.AuthorID, req.FollowerIDs...)

		writeJSON(w, http.StatusOK, seedResponse{
			AuthorID:       req.AuthorID,
			TotalFollowers: d.Graph.Total(req.AuthorID),
		}, d.Logger)
	}
}

// ---------------------------------------------------------------------------
// GET /stats — UC-008 (07-api-design, mục 6)
// ---------------------------------------------------------------------------

type statsResponse struct {
	ActiveConnections int    `json:"activeConnections"`
	Delivered         int64  `json:"delivered"`
	Dropped           int64  `json:"dropped"`
	QueueDepth        int    `json:"queueDepth"`
	JobsDone          int64  `json:"jobsDone"`
	PostsTotal        int64  `json:"postsTotal"`
	Strategy          string `json:"strategy"`

	PostsPush     int64 `json:"postsPush"`
	PostsPull     int64 `json:"postsPull"`
	PullRequests  int64 `json:"pullRequests"`
	PullDelivered int64 `json:"pullDelivered"`
	StoredPosts   int   `json:"storedPosts"`
	LatestSeq     int64 `json:"latestSeq"`
	Threshold     int   `json:"threshold"`
}

func stats(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, statsResponse{
			ActiveConnections: d.Hub.ClientCount(),
			Delivered:         d.Stats.Delivered.Load(),
			Dropped:           d.Stats.Dropped.Load(),
			QueueDepth:        d.QueueDepth(),
			JobsDone:          d.Stats.JobsDone.Load(),
			PostsTotal:        d.Stats.PostsTotal.Load(),
			Strategy:          d.Strategy,

			PostsPush:     d.Stats.PostsPush.Load(),
			PostsPull:     d.Stats.PostsPull.Load(),
			PullRequests:  d.Stats.PullRequests.Load(),
			PullDelivered: d.Stats.PullDelivered.Load(),
			StoredPosts:   d.StoredPosts(),
			LatestSeq:     d.LatestSeq(),
			Threshold:     d.Threshold,
		}, d.Logger)
	}
}

// ---------------------------------------------------------------------------
// POST /notifications — baseline broadcast POC-001 (kế thừa để so sánh)
// ---------------------------------------------------------------------------

type createNotificationRequest struct {
	Message string `json:"message"`
}

// legacyNotification giữ đúng schema POC-001 (không recipientId/postId).
type legacyNotification struct {
	ID        string    `json:"id"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

func broadcastBaseline(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createNotificationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "INVALID_BODY"}, d.Logger)
			return
		}
		if strings.TrimSpace(req.Message) == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "MESSAGE_REQUIRED"}, d.Logger)
			return
		}

		id, err := domain.NewID()
		if err != nil {
			d.Logger.Error("generate id failed", "error", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "INTERNAL_ERROR"}, d.Logger)
			return
		}

		n := legacyNotification{ID: id, Message: req.Message, CreatedAt: time.Now().UTC()}
		d.Hub.Broadcast(n)

		writeJSON(w, http.StatusCreated, n, d.Logger)
	}
}

// ---------------------------------------------------------------------------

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
