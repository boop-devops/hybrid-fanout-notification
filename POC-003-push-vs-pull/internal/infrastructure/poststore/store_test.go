package poststore

import (
	"fmt"
	"testing"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
)

func mustPost(t *testing.T, author, content string) domain.Post {
	t.Helper()
	p, err := domain.NewPost(author, content)
	if err != nil {
		t.Fatalf("NewPost: %v", err)
	}
	return p
}

func TestAppend_SequenceMonotonic(t *testing.T) {
	t.Parallel()

	s := New(10)
	var last int64
	for i := 0; i < 5; i++ {
		sp := s.Append(mustPost(t, "a", fmt.Sprintf("post %d", i)))
		if sp.Seq != last+1 {
			t.Fatalf("seq = %d, want %d (tăng dần, không nhảy)", sp.Seq, last+1)
		}
		last = sp.Seq
	}
	if s.LatestSeq() != 5 || s.Len() != 5 {
		t.Fatalf("LatestSeq=%d Len=%d, want 5/5", s.LatestSeq(), s.Len())
	}
}

func TestAppend_RingEviction(t *testing.T) {
	t.Parallel()

	const capacity = 3
	s := New(capacity)
	for i := 1; i <= 5; i++ { // 5 post, cap 3 → giữ seq 3,4,5
		s.Append(mustPost(t, "celeb", fmt.Sprintf("post %d", i)))
	}

	if s.Len() != capacity {
		t.Fatalf("Len = %d, want %d (retention — TC-017)", s.Len(), capacity)
	}
	if s.LatestSeq() != 5 {
		t.Fatalf("LatestSeq = %d, want 5 (seq không tái sử dụng)", s.LatestSeq())
	}

	items, hasMore := s.ListAfter([]string{"celeb"}, 0, 100)
	if hasMore {
		t.Fatal("hasMore = true, want false")
	}
	if len(items) != capacity {
		t.Fatalf("len(items) = %d, want %d", len(items), capacity)
	}
	for i, want := range []int64{3, 4, 5} {
		if items[i].Seq != want {
			t.Errorf("items[%d].Seq = %d, want %d (chỉ còn post mới nhất)", i, items[i].Seq, want)
		}
	}
}

func TestListAfter_MergeSortAcrossAuthors(t *testing.T) {
	t.Parallel()

	s := New(10)
	// Xen kẽ hai author: seq 1(a), 2(b), 3(a), 4(b).
	s.Append(mustPost(t, "a", "a1"))
	s.Append(mustPost(t, "b", "b1"))
	s.Append(mustPost(t, "a", "a2"))
	s.Append(mustPost(t, "b", "b2"))

	items, hasMore := s.ListAfter([]string{"b", "a"}, 0, 100) // thứ tự author đảo — kết quả vẫn theo seq
	if hasMore {
		t.Fatal("hasMore = true, want false")
	}
	if len(items) != 4 {
		t.Fatalf("len = %d, want 4", len(items))
	}
	for i, it := range items {
		if it.Seq != int64(i+1) {
			t.Fatalf("items[%d].Seq = %d, want %d (merge phải theo seq tăng dần)", i, it.Seq, i+1)
		}
	}

	// Author không tồn tại + author thật: không lỗi, không lẫn.
	items, _ = s.ListAfter([]string{"ghost", "a"}, 0, 100)
	if len(items) != 2 {
		t.Fatalf("len = %d, want 2 (chỉ post của a)", len(items))
	}
}

func TestListAfter_CursorAndLimit(t *testing.T) {
	t.Parallel()

	s := New(10)
	for i := 1; i <= 4; i++ {
		s.Append(mustPost(t, "a", fmt.Sprintf("p%d", i)))
	}

	// Cursor: afterSeq=2 → chỉ 3,4 (KHÔNG bao gồm 2 — strict greater).
	items, hasMore := s.ListAfter([]string{"a"}, 2, 100)
	if len(items) != 2 || items[0].Seq != 3 || items[1].Seq != 4 {
		t.Fatalf("afterSeq=2: got %+v, want seq [3 4]", items)
	}
	if hasMore {
		t.Fatal("hasMore = true, want false")
	}

	// Limit: 4 item, limit 3 → 3 item + hasMore (TC-013 mức unit).
	items, hasMore = s.ListAfter([]string{"a"}, 0, 3)
	if len(items) != 3 || !hasMore {
		t.Fatalf("limit=3: len=%d hasMore=%v, want 3/true", len(items), hasMore)
	}
	if items[2].Seq != 3 {
		t.Fatalf("trang đầu kết thúc ở seq %d, want 3", items[2].Seq)
	}

	// Trang kế từ nextCursor: lấy nốt seq 4, không trùng (FR-008).
	items, hasMore = s.ListAfter([]string{"a"}, 3, 3)
	if len(items) != 1 || items[0].Seq != 4 || hasMore {
		t.Fatalf("trang 2: got %+v hasMore=%v, want [seq 4]/false", items, hasMore)
	}

	// Cursor mới nhất → rỗng.
	items, hasMore = s.ListAfter([]string{"a"}, 4, 3)
	if len(items) != 0 || hasMore {
		t.Fatalf("cursor mới nhất: len=%d hasMore=%v, want 0/false", len(items), hasMore)
	}
}

func TestListAfter_EmptyCases(t *testing.T) {
	t.Parallel()

	s := New(5)
	// Store rỗng / không followee.
	if items, hasMore := s.ListAfter(nil, 0, 10); len(items) != 0 || hasMore {
		t.Fatalf("store rỗng: got %d items, hasMore=%v", len(items), hasMore)
	}
	if s.LatestSeq() != 0 || s.Len() != 0 {
		t.Fatalf("store rỗng: LatestSeq=%d Len=%d, want 0/0", s.LatestSeq(), s.Len())
	}
}
