package domain

import (
	"errors"
	"regexp"
	"testing"
	"time"
)

var uuidV4Pattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// Invariant: message không được rỗng (04-domain-model, mục 4.2).
func TestNewNotification_EmptyMessage(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		message string
	}{
		{"empty", ""},
		{"spaces", "   "},
		{"tabs and newlines", " \t\n "},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewNotification(tc.message)
			if !errors.Is(err, ErrEmptyMessage) {
				t.Fatalf("NewNotification(%q): want ErrEmptyMessage, got %v", tc.message, err)
			}
		})
	}
}

func TestNewNotification_Valid(t *testing.T) {
	t.Parallel()

	before := time.Now().UTC()
	n, err := NewNotification("Có bài viết mới")
	after := time.Now().UTC()

	if err != nil {
		t.Fatalf("NewNotification: unexpected error: %v", err)
	}
	if n.Message != "Có bài viết mới" {
		t.Errorf("Message = %q, want %q", n.Message, "Có bài viết mới")
	}
	// FR-007: id là UUID string.
	if !uuidV4Pattern.MatchString(n.ID) {
		t.Errorf("ID = %q, want UUID v4", n.ID)
	}
	if n.CreatedAt.Before(before) || n.CreatedAt.After(after) {
		t.Errorf("CreatedAt = %v, want in [%v, %v]", n.CreatedAt, before, after)
	}
	if n.CreatedAt.Location() != time.UTC {
		t.Errorf("CreatedAt location = %v, want UTC", n.CreatedAt.Location())
	}
}

// Entity: identity phải là duy nhất.
func TestNewNotification_UniqueIDs(t *testing.T) {
	t.Parallel()

	seen := make(map[string]struct{}, 100)
	for range 100 {
		n, err := NewNotification("x")
		if err != nil {
			t.Fatalf("NewNotification: %v", err)
		}
		if _, dup := seen[n.ID]; dup {
			t.Fatalf("duplicate ID: %s", n.ID)
		}
		seen[n.ID] = struct{}{}
	}
}
