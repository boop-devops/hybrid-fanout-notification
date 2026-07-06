package application

import (
	"log/slog"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
)

// FollowerSource là biên giới với Social Graph Context (upstream) cho ĐƯỜNG
// GHI. POC-003 tách hai câu hỏi với chi phí khác nhau (Decision 15):
//   - FollowerCount: O(1) — quyết định route, hỏi cho MỌI post;
//   - Followers: O(N) — CHỈ hỏi khi route = push.
type FollowerSource interface {
	Followers(authorID string) []string
	FollowerCount(authorID string) int
}

// PostService là Application Service điều phối UC-003 (Đăng Post): tạo Post,
// hỏi follower count, để RoutePolicy quyết định, rồi rẽ nhánh:
//   - push → FanoutExecutor (nguyên POC-002, UC-004);
//   - pull → PostStore.Append (UC-005) — KHÔNG đọc follower list,
//     KHÔNG tạo notification.
//
// Không chứa business logic riêng — quyết định nằm ở domain (RoutePolicy).
type PostService struct {
	followers FollowerSource
	route     domain.RoutePolicy
	executor  FanoutExecutor
	store     PostStore
	stats     *Stats
	logger    *slog.Logger
}

func NewPostService(
	followers FollowerSource,
	route domain.RoutePolicy,
	executor FanoutExecutor,
	store PostStore,
	stats *Stats,
	logger *slog.Logger,
) *PostService {
	return &PostService{
		followers: followers,
		route:     route,
		executor:  executor,
		store:     store,
		stats:     stats,
		logger:    logger,
	}
}

// CreatePost tạo Post (invariant tại factory), quyết định route và thực thi.
// Trả về Post + follower count tại thời điểm đăng + route đã chọn.
//
// Semantics 202 theo route (07-api-design, mục 3):
//   - push: fan-out ĐÃ BẮT ĐẦU (direct: đã xong; queued: đã enqueue);
//   - pull: post ĐÃ nằm trong Post Store — follower thấy khi pull.
func (s *PostService) CreatePost(authorID, content string) (domain.Post, int, domain.Route, error) {
	post, err := domain.NewPost(authorID, content)
	if err != nil {
		return domain.Post{}, 0, "", err
	}

	// Decision 15: chỉ đếm — chưa đọc danh sách. Với author 10M follower,
	// bulk-read danh sách đã là chi phí phải tránh trên route pull.
	count := s.followers.FollowerCount(post.AuthorID)

	// Sự kiện PostPublished (UL) → RoutePolicy quyết định (Rule 3).
	route := s.route.Decide(count)

	s.stats.PostsTotal.Add(1)

	switch route {
	case domain.RoutePull:
		// UC-005: chỉ lưu — O(1), không notification, không follower list.
		stored := s.store.Append(post)
		s.stats.PostsPull.Add(1)
		s.logger.Info("post stored for pull",
			"postId", post.ID, "authorId", post.AuthorID,
			"followers", count, "seq", stored.Seq)

	default: // domain.RoutePush
		// UC-004: snapshot follower tại thời điểm đăng (kế thừa POC-002) —
		// follow SAU thời điểm này không nhận notification của post này.
		followers := s.followers.Followers(post.AuthorID)
		s.executor.Execute(post, followers)
		s.stats.PostsPush.Add(1)
		s.logger.Info("post published",
			"postId", post.ID, "authorId", post.AuthorID,
			"followers", len(followers), "route", string(route))
	}

	return post, count, route, nil
}
