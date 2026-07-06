package domain

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

var uuidV4Pattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// --- Post ---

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

// --- Notification ---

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

// --- FanoutPolicy (Domain Service — thuần, không cần hạ tầng) ---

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
