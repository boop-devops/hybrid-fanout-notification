package domain

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

var uuidV4Pattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// --- Post (kế thừa POC-002) ---

func TestNewPost_Invariants(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		authorID string
		content  string
		wantErr  error
	}{
		{"empty author", "", "hello", ErrEmptyAuthor},
		{"spaces author", "   ", "hello", ErrEmptyAuthor},
		{"empty content", "a", "", ErrEmptyContent},
		{"spaces content", "a", " \t ", ErrEmptyContent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewPost(tc.authorID, tc.content)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewPost(%q,%q): want %v, got %v", tc.authorID, tc.content, tc.wantErr, err)
			}
		})
	}
}

func TestNewPost_Valid(t *testing.T) {
	t.Parallel()

	p, err := NewPost("celeb-01", "Hôm nay trời đẹp")
	if err != nil {
		t.Fatalf("NewPost: %v", err)
	}
	if !uuidV4Pattern.MatchString(p.ID) {
		t.Errorf("ID = %q, want UUID v4", p.ID)
	}
	if p.AuthorID != "celeb-01" || p.Content != "Hôm nay trời đẹp" {
		t.Errorf("fields not preserved: %+v", p)
	}
}

// --- Notification (kế thừa POC-002) ---

func TestNewNotification_Invariants(t *testing.T) {
	t.Parallel()

	if _, err := NewNotification("", "post-1", "msg"); !errors.Is(err, ErrEmptyRecipient) {
		t.Fatalf("want ErrEmptyRecipient, got %v", err)
	}
	if _, err := NewNotification("b", "post-1", "  "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("want ErrEmptyMessage, got %v", err)
	}

	n, err := NewNotification("b", "post-1", "msg")
	if err != nil {
		t.Fatalf("NewNotification: %v", err)
	}
	if n.RecipientID != "b" || n.PostID != "post-1" {
		t.Errorf("fields not preserved: %+v", n)
	}
	if !uuidV4Pattern.MatchString(n.ID) {
		t.Errorf("ID = %q, want UUID v4", n.ID)
	}
}

// --- RoutePolicy (Domain Service mới — TC-015 mức unit) ---

func TestNewRoutePolicy_Invariant(t *testing.T) {
	t.Parallel()

	for _, bad := range []int{0, -1, -1000} {
		if _, err := NewRoutePolicy(bad); !errors.Is(err, ErrInvalidThreshold) {
			t.Fatalf("NewRoutePolicy(%d): want ErrInvalidThreshold, got %v", bad, err)
		}
	}
	if _, err := NewRoutePolicy(1); err != nil {
		t.Fatalf("NewRoutePolicy(1): %v", err)
	}
}

func TestRoutePolicy_DecideBoundary(t *testing.T) {
	t.Parallel()

	const threshold = 1000
	policy, err := NewRoutePolicy(threshold)
	if err != nil {
		t.Fatalf("NewRoutePolicy: %v", err)
	}
	if got := policy.Threshold(); got != threshold {
		t.Fatalf("Threshold() = %d, want %d", got, threshold)
	}

	// Rule 3: followerCount ≥ threshold → pull; ngược lại → push.
	cases := []struct {
		count int
		want  Route
	}{
		{0, RoutePush},
		{1, RoutePush},
		{threshold - 1, RoutePush}, // sát biên dưới
		{threshold, RoutePull},     // đúng biên
		{threshold + 1, RoutePull},
		{10_000_000, RoutePull},
	}
	for _, tc := range cases {
		if got := policy.Decide(tc.count); got != tc.want {
			t.Errorf("Decide(%d) = %q, want %q", tc.count, got, tc.want)
		}
	}
}

// --- BuildNotification (quy tắc chung hai đường — 04-domain-model mục 5.2) ---

func TestBuildNotification_SameRuleBothPaths(t *testing.T) {
	t.Parallel()

	post, _ := NewPost("celeb-01", "nội dung")

	// Đường pull: gọi thẳng BuildNotification.
	pulled, err := BuildNotification(post, "b")
	if err != nil {
		t.Fatalf("BuildNotification: %v", err)
	}

	// Đường push: FanoutPolicy dùng cùng hàm.
	var policy FanoutPolicy
	pushed, err := policy.Fanout(post, []string{"b"})
	if err != nil {
		t.Fatalf("Fanout: %v", err)
	}

	// Cùng nghiệp vụ: message giống hệt, postId giống, recipient giống.
	if pulled.Message != pushed[0].Message {
		t.Errorf("message pull %q ≠ message push %q", pulled.Message, pushed[0].Message)
	}
	if pulled.PostID != post.ID || pushed[0].PostID != post.ID {
		t.Errorf("postId không khớp: pull %q, push %q, want %q",
			pulled.PostID, pushed[0].PostID, post.ID)
	}
	if pulled.RecipientID != "b" {
		t.Errorf("recipientId = %q, want b", pulled.RecipientID)
	}

	if _, err := BuildNotification(post, ""); !errors.Is(err, ErrEmptyRecipient) {
		t.Fatalf("BuildNotification recipient rỗng: want ErrEmptyRecipient, got %v", err)
	}
}

// --- FanoutPolicy (kế thừa POC-002) ---

func TestFanoutPolicy_OnePerFollower(t *testing.T) {
	t.Parallel()

	post, _ := NewPost("celeb-01", "nội dung")
	followers := []string{"b", "c", "d"}

	var policy FanoutPolicy
	ns, err := policy.Fanout(post, followers)
	if err != nil {
		t.Fatalf("Fanout: %v", err)
	}
	if len(ns) != 3 {
		t.Fatalf("len = %d, want 3", len(ns))
	}

	ids := make(map[string]struct{})
	for i, n := range ns {
		if n.RecipientID != followers[i] {
			t.Errorf("recipient[%d] = %q, want %q", i, n.RecipientID, followers[i])
		}
		if n.PostID != post.ID {
			t.Errorf("postId[%d] = %q, want %q", i, n.PostID, post.ID)
		}
		if !strings.Contains(n.Message, "celeb-01") || !strings.Contains(n.Message, "nội dung") {
			t.Errorf("message[%d] = %q thiếu author/content", i, n.Message)
		}
		if _, dup := ids[n.ID]; dup {
			t.Errorf("duplicate notification id %q", n.ID)
		}
		ids[n.ID] = struct{}{}
	}
}

func TestFanoutPolicy_EmptyFollowers(t *testing.T) {
	t.Parallel()

	post, _ := NewPost("a", "x")
	var policy FanoutPolicy
	ns, err := policy.Fanout(post, nil)
	if err != nil {
		t.Fatalf("Fanout: %v", err)
	}
	if len(ns) != 0 {
		t.Fatalf("len = %d, want 0 (fan-out rỗng hợp lệ)", len(ns))
	}
}

func TestFanoutPolicy_TruncatesLongContent(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("ă", 150) // rune 2 bytes — kiểm tra cắt theo rune
	post, _ := NewPost("a", long)

	var policy FanoutPolicy
	ns, err := policy.Fanout(post, []string{"b"})
	if err != nil {
		t.Fatalf("Fanout: %v", err)
	}
	msg := ns[0].Message
	if !strings.HasSuffix(msg, "…") {
		t.Errorf("message không có dấu cắt: %q", msg)
	}
	if got := len([]rune(msg)); got > len([]rune("a vừa đăng: "))+101 {
		t.Errorf("message dài %d rune — chưa cắt ở 100", got)
	}
}
