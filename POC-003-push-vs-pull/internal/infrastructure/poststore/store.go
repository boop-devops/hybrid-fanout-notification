// Package poststore là tầng Infrastructure lưu post route pull —
// hiện thực port application.PostStore (Decision 16, 08-data-model mục 3).
//
// Cấu trúc: per-author ring buffer (cap cấu hình POST_STORE_CAP) + sequence
// toàn cục tăng dần gán khi Append. In-memory — restart mất (POC-005 mới
// có persistence). CHỈ nhận post route pull (Rule 4) — không phải kho lưu
// mọi post.
package poststore

import (
	"sort"
	"sync"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/application"
	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
)

// Store là hiện thực in-memory của application.PostStore.
// RWMutex: ghi khi post route pull, đọc khi pull — đọc nhiều hơn ghi
// (cùng lý do với socialgraph).
type Store struct {
	mu sync.RWMutex
	// capacity: số post tối đa giữ lại PER AUTHOR (retention — Rule 6).
	capacity int
	// seq: sequence toàn cục, tăng dần, không tái sử dụng (Decision 16 —
	// một cursor duy nhất cho mọi followee).
	seq int64
	// byAuthor: ring buffer per author — phần tử sắp theo seq TĂNG DẦN
	// (bất biến nhờ append-only + evict từ đầu).
	byAuthor map[string][]application.StoredPost
	// total: tổng post đang giữ (gauge cho /stats, sau retention).
	total int
}

// New khởi tạo Post Store rỗng. capacityPerAuthor < 1 → dùng 1
// (fail-safe — config đã fallback trước đó).
func New(capacityPerAuthor int) *Store {
	if capacityPerAuthor < 1 {
		capacityPerAuthor = 1
	}
	return &Store{
		capacity: capacityPerAuthor,
		byAuthor: make(map[string][]application.StoredPost),
	}
}

// Append gán sequence kế tiếp và lưu post vào ring của author.
// Ring đầy → post CŨ NHẤT của author đó bị đẩy ra (mất khả năng pull —
// retention, Rule 6). O(capacity) khi evict — chấp nhận với cap nhỏ.
func (s *Store) Append(p domain.Post) application.StoredPost {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	stored := application.StoredPost{Seq: s.seq, Post: p}

	ring := s.byAuthor[p.AuthorID]
	if len(ring) >= s.capacity {
		n := copy(ring, ring[1:]) // dịch trái, bỏ phần tử cũ nhất
		ring = ring[:n]
		s.total--
	}
	s.byAuthor[p.AuthorID] = append(ring, stored)
	s.total++

	return stored
}

// ListAfter trả các post của authorIDs có seq > afterSeq, sắp theo seq tăng
// dần, tối đa limit phần tử; hasMore = còn dư sau khi cắt.
//
// limit < 1 → không cắt (defensive — API luôn truyền ≥ 1).
// Worst case O(F × C) trước khi cắt (F followee, C cap) — 08-data-model mục 3.
func (s *Store) ListAfter(authorIDs []string, afterSeq int64, limit int) ([]application.StoredPost, bool) {
	s.mu.RLock()
	collected := make([]application.StoredPost, 0, 16)
	for _, author := range authorIDs {
		ring := s.byAuthor[author]
		// Ring sắp theo seq tăng dần → binary search điểm bắt đầu.
		i := sort.Search(len(ring), func(k int) bool { return ring[k].Seq > afterSeq })
		collected = append(collected, ring[i:]...) // copy giá trị — an toàn sau RUnlock
	}
	s.mu.RUnlock()

	// Merge nhiều author: sort toàn cục theo seq tăng dần.
	sort.Slice(collected, func(i, j int) bool { return collected[i].Seq < collected[j].Seq })

	hasMore := false
	if limit >= 1 && len(collected) > limit {
		collected = collected[:limit]
		hasMore = true
	}
	return collected, hasMore
}

// LatestSeq trả về sequence mới nhất đã gán (gauge cho /stats).
func (s *Store) LatestSeq() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.seq
}

// Len trả về tổng số post đang giữ, sau retention (gauge cho /stats).
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.total
}
