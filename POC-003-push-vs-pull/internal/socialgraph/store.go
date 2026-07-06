// Package socialgraph mô phỏng Social Graph Context — một bounded context
// UPSTREAM tách biệt (kế thừa POC-002/04-domain-model, mục 2).
//
// POC-003 mở rộng interface mà Notification Context nhìn thấy thành BA câu
// trả lời với chi phí khác nhau (04-domain-model, mục 2.2):
//
//	FollowerCount(author) — O(1), quyết định route (KHÔNG đọc danh sách)
//	Followers(author)     — O(N), CHỈ đường push dùng
//	Followees(user)       — đường pull dùng ("user follow ai?")
//
// Đồ thị giờ được giữ HAI CHIỀU — cập nhật trong cùng lock để không lệch nhau
// (08-data-model, mục 4).
package socialgraph

import (
	"fmt"
	"sync"
)

// Store là hiện thực in-memory của Social Graph (đọc nhiều, ghi ít khi seed).
type Store struct {
	mu sync.RWMutex
	// followers[authorID] = tập followerID (chiều xuôi — đường push, count).
	followers map[string]map[string]struct{}
	// followees[userID] = tập authorID user đó follow (chiều ngược — đường pull).
	followees map[string]map[string]struct{}
}

// NewStore khởi tạo Social Graph rỗng.
func NewStore() *Store {
	return &Store{
		followers: make(map[string]map[string]struct{}),
		followees: make(map[string]map[string]struct{}),
	}
}

// Add thêm các follower cụ thể cho author (idempotent theo từng cặp).
// Cập nhật CẢ HAI chiều trong cùng lock.
func (s *Store) Add(authorID string, followerIDs ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, id := range followerIDs {
		if id != "" {
			s.link(authorID, id)
		}
	}
}

// SeedGenerated sinh n follower giả dạng f-000001.. cho author, tiếp nối
// từ tổng hiện tại để không trùng khi seed nhiều lần (kế thừa POC-002).
// Follower giả cũng có entry chiều ngược — họ là user "hợp lệ" có thể pull.
func (s *Store) SeedGenerated(authorID string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	start := len(s.followers[authorID]) + 1
	for i := 0; i < n; i++ {
		s.link(authorID, fmt.Sprintf("f-%06d", start+i))
	}
}

// link ghi một cạnh follow ở cả hai chiều. Chỉ gọi khi ĐÃ giữ write lock.
func (s *Store) link(authorID, followerID string) {
	fset := s.followers[authorID]
	if fset == nil {
		fset = make(map[string]struct{})
		s.followers[authorID] = fset
	}
	fset[followerID] = struct{}{}

	eset := s.followees[followerID]
	if eset == nil {
		eset = make(map[string]struct{})
		s.followees[followerID] = eset
	}
	eset[authorID] = struct{}{}
}

// Followers trả về danh sách follower của author (copy — an toàn cho caller).
// CHỈ đường push dùng — đắt theo N (Decision 15).
func (s *Store) Followers(authorID string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	set := s.followers[authorID]
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	return out
}

// FollowerCount trả về số follower của author — O(1), không copy danh sách.
// RoutePolicy quyết định route chỉ cần con số này (Decision 15).
func (s *Store) FollowerCount(authorID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.followers[authorID])
}

// Followees trả về danh sách author mà user đang follow (copy — an toàn).
// Đường pull dùng để biết phải đọc post của ai (UC-006).
func (s *Store) Followees(userID string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	set := s.followees[userID]
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	return out
}

// Total trả về số follower hiện tại của author (kế thừa — /admin/seed dùng).
func (s *Store) Total(authorID string) int {
	return s.FollowerCount(authorID)
}
