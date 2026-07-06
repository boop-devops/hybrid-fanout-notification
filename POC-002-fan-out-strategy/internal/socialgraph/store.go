// Package socialgraph mô phỏng Social Graph Context — một bounded context
// UPSTREAM tách biệt (04-domain-model, mục 2).
//
// Notification Context chỉ nhìn thấy interface Followers(authorID).
// Trong hệ thống thật đây là service của đội khác; nếu model hai bên
// khác biệt, Anticorruption Layer sẽ đặt tại biên này.
package socialgraph

import (
	"fmt"
	"sync"
)

// Store là hiện thực in-memory của Social Graph (đọc nhiều, ghi ít khi seed).
type Store struct {
	mu sync.RWMutex
	// followers[authorID] = tập followerID (set để chống trùng khi seed lại).
	followers map[string]map[string]struct{}
}

// NewStore khởi tạo Social Graph rỗng.
func NewStore() *Store {
	return &Store{followers: make(map[string]map[string]struct{})}
}

// Add thêm các follower cụ thể cho author (idempotent theo từng cặp).
func (s *Store) Add(authorID string, followerIDs ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	set := s.followers[authorID]
	if set == nil {
		set = make(map[string]struct{})
		s.followers[authorID] = set
	}
	for _, id := range followerIDs {
		if id != "" {
			set[id] = struct{}{}
		}
	}
}

// SeedGenerated sinh n follower giả dạng f-000001.. cho author, tiếp nối
// từ tổng hiện tại để không trùng khi seed nhiều lần (07-api-design, mục 3).
func (s *Store) SeedGenerated(authorID string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	set := s.followers[authorID]
	if set == nil {
		set = make(map[string]struct{})
		s.followers[authorID] = set
	}
	start := len(set) + 1
	for i := 0; i < n; i++ {
		set[fmt.Sprintf("f-%06d", start+i)] = struct{}{}
	}
}

// Followers trả về danh sách follower của author (copy — an toàn cho caller).
// Đây là interface duy nhất Notification Context sử dụng.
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

// Total trả về số follower hiện tại của author.
func (s *Store) Total(authorID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.followers[authorID])
}
