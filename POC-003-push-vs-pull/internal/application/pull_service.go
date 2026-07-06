package application

import (
	"fmt"
	"log/slog"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
)

// StoredPost là kiểu dữ liệu của port PostStore: post + sequence toàn cục
// gán khi lưu. KHÔNG phải domain entity — seq là chi tiết của việc
// lưu-và-đọc-lại-theo-thứ-tự (04-domain-model, mục 6.3); POC-005 mới nâng
// cấp thành Sequence ID per-recipient.
type StoredPost struct {
	Seq  int64
	Post domain.Post
}

// PostStore là port sang nơi lưu post route pull (hiện thực:
// infrastructure/poststore — per-author ring buffer, Decision 16).
// Đây là mầm Repository đầu tiên của series: lần đầu một domain object
// được lưu và truy vấn lại.
type PostStore interface {
	// Append gán sequence kế tiếp và lưu post (ring đầy → bỏ post cũ nhất
	// của author đó — retention, Rule 6).
	Append(p domain.Post) StoredPost
	// ListAfter trả các post của authorIDs có seq > afterSeq, sắp theo seq
	// tăng dần, tối đa limit phần tử; hasMore = còn dư sau khi cắt.
	ListAfter(authorIDs []string, afterSeq int64, limit int) (items []StoredPost, hasMore bool)
	// LatestSeq/Len phục vụ /stats (gauge).
	LatestSeq() int64
	Len() int
}

// FolloweeSource là biên giới với Social Graph Context cho ĐƯỜNG ĐỌC:
// "user đang follow ai?" (UC-006).
type FolloweeSource interface {
	Followees(userID string) []string
}

// PullItem là một phần tử kết quả pull: seq (nguyên liệu cursor) +
// notification materialize lúc đọc.
type PullItem struct {
	Seq          int64
	Notification domain.Notification
}

// PullResult là kết quả một lần pull (FR-006).
type PullResult struct {
	// Items sắp theo seq tăng dần (cũ → mới).
	Items []PullItem
	// NextCursor = seq của item cuối; items rỗng → giữ nguyên afterSeq.
	// Client giữ cursor — server stateless (Decision 17).
	NextCursor int64
	// HasMore: còn item sau trang này — client pull tiếp với NextCursor.
	HasMore bool
}

// PullService là Application Service điều phối UC-006 (Pull-on-Read):
// Followees → PostStore.ListAfter → materialize từng post bằng
// domain.BuildNotification — CÙNG quy tắc nghiệp vụ với đường push
// (04-domain-model, mục 5.2). Không side effect lên store.
type PullService struct {
	followees FolloweeSource
	store     PostStore
	stats     *Stats
	logger    *slog.Logger
}

func NewPullService(followees FolloweeSource, store PostStore, stats *Stats, logger *slog.Logger) *PullService {
	return &PullService{followees: followees, store: store, stats: stats, logger: logger}
}

// Pull trả về notification tính-lúc-đọc cho userID, sau cursor afterSeq,
// tối đa limit item. Tham số đã được API validate (userId không rỗng,
// afterSeq ≥ 0, limit ≥ 1 — 07-api-design, mục 2).
func (s *PullService) Pull(userID string, afterSeq int64, limit int) (PullResult, error) {
	s.stats.PullRequests.Add(1)

	// Biên giới context: chỉ hỏi "user follow ai" — không bao giờ đụng
	// tới follower list của bất kỳ author nào (Decision 15).
	authors := s.followees.Followees(userID)

	stored, hasMore := s.store.ListAfter(authors, afterSeq, limit)

	items := make([]PullItem, 0, len(stored))
	for _, sp := range stored {
		// Materialize-on-read: recipientId = user đang pull (Rule 2).
		n, err := domain.BuildNotification(sp.Post, userID)
		if err != nil {
			return PullResult{}, fmt.Errorf("materialize post %s for %q: %w", sp.Post.ID, userID, err)
		}
		items = append(items, PullItem{Seq: sp.Seq, Notification: n})
	}

	nextCursor := afterSeq
	if len(items) > 0 {
		nextCursor = items[len(items)-1].Seq
	}

	s.stats.PullDelivered.Add(int64(len(items)))
	s.logger.Info("pull served",
		"userId", userID, "afterSeq", afterSeq,
		"items", len(items), "nextCursor", nextCursor, "hasMore", hasMore)

	return PullResult{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}
