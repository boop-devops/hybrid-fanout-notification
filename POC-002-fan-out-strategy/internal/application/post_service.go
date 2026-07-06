package application

import (
	"log/slog"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc002/internal/domain"
)

// FollowerSource là biên giới với Social Graph Context (upstream) —
// Notification Context chỉ phụ thuộc interface này (04-domain-model, mục 2).
type FollowerSource interface {
	Followers(authorID string) []string
}

// PostService là Application Service điều phối UC-003 (Đăng Post)
// và kích hoạt UC-004 (Fan-out) — không chứa business logic riêng.
type PostService struct {
	followers FollowerSource
	executor  FanoutExecutor
	stats     *Stats
	logger    *slog.Logger
}

func NewPostService(followers FollowerSource, executor FanoutExecutor, stats *Stats, logger *slog.Logger) *PostService {
	return &PostService{followers: followers, executor: executor, stats: stats, logger: logger}
}

// CreatePost tạo Post (invariant tại factory) rồi giao cho FanoutExecutor.
// Trả về Post + số follower sẽ fan-out.
//
// Semantics: hàm trả về khi fan-out ĐÃ BẮT ĐẦU (direct: đã xong;
// queued: đã enqueue) — API dịch thành 202 Accepted.
func (s *PostService) CreatePost(authorID, content string) (domain.Post, int, error) {
	post, err := domain.NewPost(authorID, content)
	if err != nil {
		return domain.Post{}, 0, err
	}

	// Snapshot follower tại thời điểm đăng (08-data-model, mục 2.3):
	// follow SAU thời điểm này không nhận notification của post này.
	followers := s.followers.Followers(post.AuthorID)

	s.stats.PostsTotal.Add(1)

	// Sự kiện PostPublished (UL) → executor thực thi fan-out.
	s.executor.Execute(post, followers)

	s.logger.Info("post published",
		"postId", post.ID, "authorId", post.AuthorID, "followers", len(followers))
	return post, len(followers), nil
}
