package socialgraph

import (
	"sort"
	"testing"
)

// Phase 2 deliverable (09-implementation-plan): hai chiều đồ thị khớp nhau.
func TestStore_TwoDirectionsConsistent(t *testing.T) {
	t.Parallel()

	s := NewStore()
	s.Add("alice", "b", "c")
	s.Add("celeb-01", "b")
	s.Add("celeb-01", "b") // idempotent theo cặp

	if got := s.FollowerCount("alice"); got != 2 {
		t.Fatalf("FollowerCount(alice) = %d, want 2", got)
	}
	if got := s.FollowerCount("celeb-01"); got != 1 {
		t.Fatalf("FollowerCount(celeb-01) = %d, want 1", got)
	}

	got := s.Followees("b")
	sort.Strings(got)
	if len(got) != 2 || got[0] != "alice" || got[1] != "celeb-01" {
		t.Fatalf("Followees(b) = %v, want [alice celeb-01]", got)
	}
	if fs := s.Followees("c"); len(fs) != 1 || fs[0] != "alice" {
		t.Fatalf("Followees(c) = %v, want [alice]", fs)
	}
	if fs := s.Followees("ghost"); len(fs) != 0 {
		t.Fatalf("Followees(ghost) = %v, want rỗng", fs)
	}

	// Chiều xuôi vẫn đúng (kế thừa POC-002).
	followers := s.Followers("alice")
	sort.Strings(followers)
	if len(followers) != 2 || followers[0] != "b" || followers[1] != "c" {
		t.Fatalf("Followers(alice) = %v, want [b c]", followers)
	}
}

func TestStore_SeedGeneratedBothDirections(t *testing.T) {
	t.Parallel()

	s := NewStore()
	s.SeedGenerated("celeb-01", 3) // f-000001..f-000003
	s.SeedGenerated("celeb-01", 2) // tiếp nối: f-000004..f-000005

	if got := s.FollowerCount("celeb-01"); got != 5 {
		t.Fatalf("FollowerCount = %d, want 5 (seed cộng dồn, không trùng)", got)
	}
	// Follower giả cũng là user hợp lệ có chiều ngược — họ pull được.
	if fs := s.Followees("f-000001"); len(fs) != 1 || fs[0] != "celeb-01" {
		t.Fatalf("Followees(f-000001) = %v, want [celeb-01]", fs)
	}
	if s.Total("celeb-01") != 5 {
		t.Fatalf("Total = %d, want 5", s.Total("celeb-01"))
	}

	// Add rỗng bị bỏ qua.
	s.Add("celeb-01", "", "x")
	if got := s.FollowerCount("celeb-01"); got != 6 {
		t.Fatalf("FollowerCount sau Add(\"\", x) = %d, want 6", got)
	}
}
