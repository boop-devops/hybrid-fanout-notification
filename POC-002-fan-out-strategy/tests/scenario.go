// Package tests chứa kịch bản kiểm chứng của POC-002 (10-poc-validation).
//
// RunFanoutScenario chỉ dùng PUBLIC API (REST + WebSocket + /stats) nên chạy
// được ở cả hai chế độ: in-process (integration) và server thật (e2e/Docker).
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	gorilla "github.com/gorilla/websocket"
)

type notificationData struct {
	ID          string `json:"id"`
	RecipientID string `json:"recipientId"`
	PostID      string `json:"postId"`
	Message     string `json:"message"`
	CreatedAt   string `json:"createdAt"`
}

type envelopeDTO struct {
	Type string           `json:"type"`
	Data notificationData `json:"data"`
}

type statsDTO struct {
	ActiveConnections int    `json:"activeConnections"`
	Delivered         int64  `json:"delivered"`
	Dropped           int64  `json:"dropped"`
	QueueDepth        int    `json:"queueDepth"`
	JobsDone          int64  `json:"jobsDone"`
	PostsTotal        int64  `json:"postsTotal"`
	Strategy          string `json:"strategy"`
}

type postDTO struct {
	Post struct {
		ID       string `json:"id"`
		AuthorID string `json:"authorId"`
	} `json:"post"`
	Followers int    `json:"followers"`
	Strategy  string `json:"strategy"`
}

// RunFanoutScenario chạy TC-001 → TC-010 + TC-012 (10-poc-validation).
// settle(n) được gọi sau mỗi đợt dial — chờ server đăng ký đủ n connection
// (at-most-once: broadcast/deliver trước khi register xong sẽ mất).
//
// Kịch bản dùng userId/authorId gắn suffix duy nhất theo lần chạy để có thể
// chạy lặp lại trên server sống lâu (e2e) mà số liệu vẫn kiểm chứng được.
func RunFanoutScenario(t *testing.T, baseURL string, settle func(n int)) {
	t.Helper()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	author := "author-" + suffix
	userB, userC, userD := "b-"+suffix, "c-"+suffix, "d-"+suffix
	offline := "offline-" + suffix

	// ---- TC: GET /health + client demo ----
	assertGET(t, baseURL+"/health", `"ok"`)
	assertGET(t, baseURL+"/", "Fan-out")

	// ---- TC-001: thiếu userId → 400 ----
	wsBase := "ws" + strings.TrimPrefix(baseURL, "http")
	_, resp, err := gorilla.DefaultDialer.Dial(wsBase+"/ws", nil)
	if err == nil {
		t.Fatal("dial không userId: muốn bị từ chối, lại thành công")
	}
	if resp == nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("dial không userId: muốn HTTP 400, got %v", resp)
	}

	// ---- TC-002 + TC-007: connect b (2 thiết bị), c, d ----
	dial := func(userID string) *gorilla.Conn {
		conn, _, err := gorilla.DefaultDialer.Dial(wsBase+"/ws?userId="+userID, nil)
		if err != nil {
			t.Fatalf("dial %s: %v", userID, err)
		}
		return conn
	}
	b1 := dial(userB)
	defer b1.Close()
	settle(1)
	b2 := dial(userB) // multi-device
	defer b2.Close()
	settle(2)
	c := dial(userC)
	defer c.Close()
	settle(3)
	d := dial(userD) // online nhưng KHÔNG follow
	defer d.Close()
	settle(4)

	// ---- TC-003: seed 3 follower (b, c, offline) ----
	var seedRes struct {
		TotalFollowers int `json:"totalFollowers"`
	}
	postJSON(t, baseURL+"/admin/seed", fmt.Sprintf(
		`{"authorId":%q,"followerIds":[%q,%q,%q]}`, author, userB, userC, offline),
		http.StatusOK, &seedRes)
	if seedRes.TotalFollowers != 3 {
		t.Fatalf("totalFollowers = %d, want 3", seedRes.TotalFollowers)
	}

	stats0 := getStats(t, baseURL)

	// ---- TC-004: đăng post → 202 ----
	var created postDTO
	postJSON(t, baseURL+"/posts", fmt.Sprintf(
		`{"authorId":%q,"content":"Bài viết đầu tiên"}`, author),
		http.StatusAccepted, &created)
	if created.Followers != 3 {
		t.Fatalf("followers = %d, want 3", created.Followers)
	}
	if created.Post.ID == "" || created.Strategy == "" {
		t.Fatalf("response thiếu post.id/strategy: %+v", created)
	}

	// ---- TC-005 + TC-007: b (cả 2 thiết bị) và c nhận đúng ----
	for name, conn := range map[string]*gorilla.Conn{
		userB + "#1": b1, userB + "#2": b2, userC: c,
	} {
		env := readEnvelope(t, conn, 5*time.Second)
		wantUser := strings.SplitN(name, "#", 2)[0]
		if env.Type != "notification" {
			t.Fatalf("%s: type = %q, want notification", name, env.Type)
		}
		if env.Data.RecipientID != wantUser {
			t.Fatalf("%s: recipientId = %q, want %q", name, env.Data.RecipientID, wantUser)
		}
		if env.Data.PostID != created.Post.ID {
			t.Fatalf("%s: postId = %q, want %q", name, env.Data.PostID, created.Post.ID)
		}
		if !strings.Contains(env.Data.Message, author) {
			t.Fatalf("%s: message %q thiếu author", name, env.Data.Message)
		}
	}

	// ---- TC-008: offline follower → dropped +1 (poll — queued giao nền) ----
	waitStats(t, baseURL, 5*time.Second, func(s statsDTO) bool {
		return s.Dropped >= stats0.Dropped+1
	}, "dropped chưa tăng (offline follower)")

	// ---- TC-009: vi phạm invariant → 400 ----
	assertBadRequest(t, baseURL+"/posts", fmt.Sprintf(`{"authorId":%q,"content":"  "}`, author), "CONTENT_REQUIRED")
	assertBadRequest(t, baseURL+"/posts", `{"authorId":"","content":"x"}`, "AUTHOR_REQUIRED")
	assertBadRequest(t, baseURL+"/admin/seed", `{"authorId":"a","followers":-1}`, "INVALID_FOLLOWERS")

	// ---- TC-006 + TC-010: broadcast baseline — TẤT CẢ nhận, kể cả d ----
	// d KHÔNG được nhận notification selective ở trên. FIFO per connection
	// đảm bảo: nếu d đã nhận nhầm, message đầu tiên của d sẽ không phải
	// broadcast này — assert dưới đây sẽ bắt được.
	postJSON(t, baseURL+"/notifications", `{"message":"hello all"}`, http.StatusCreated, nil)
	for name, conn := range map[string]*gorilla.Conn{
		userB + "#1": b1, userB + "#2": b2, userC: c, userD: d,
	} {
		env := readEnvelope(t, conn, 5*time.Second)
		if env.Data.Message != "hello all" {
			t.Fatalf("%s: message đầu tiên sau broadcast = %q, want %q (selective bị rò?)",
				name, env.Data.Message, "hello all")
		}
		if env.Data.RecipientID != "" {
			t.Fatalf("%s: broadcast phải theo schema POC-001 (không recipientId), got %q",
				name, env.Data.RecipientID)
		}
	}

	// ---- TC-012: stats khớp kỳ vọng ----
	waitStats(t, baseURL, 5*time.Second, func(s statsDTO) bool {
		// post: b×2 + c = 3; broadcast: 4 connection = 4 → ≥ +7
		return s.Delivered >= stats0.Delivered+7 && s.PostsTotal >= stats0.PostsTotal+1
	}, "delivered/postsTotal chưa khớp")

	// ---- TC-005 (đóng chủ động, kế thừa POC-001) ----
	deadline := time.Now().Add(2 * time.Second)
	_ = b1.WriteControl(gorilla.CloseMessage,
		gorilla.FormatCloseMessage(gorilla.CloseNormalClosure, "bye"), deadline)
}

// --- helpers (dùng chung cho integration/e2e/benchmark) ---

func postJSON(t *testing.T, url, payload string, wantStatus int, out any) {
	t.Helper()
	res, err := http.Post(url, "application/json", bytes.NewReader([]byte(payload)))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != wantStatus {
		t.Fatalf("POST %s = %d %s, want %d", url, res.StatusCode, body, wantStatus)
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			t.Fatalf("decode %s: %v (%s)", url, err, body)
		}
	}
}

func assertBadRequest(t *testing.T, url, payload, wantError string) {
	t.Helper()
	res, err := http.Post(url, "application/json", bytes.NewReader([]byte(payload)))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest || !strings.Contains(string(body), wantError) {
		t.Fatalf("POST %s %s = %d %s, want 400 %s", url, payload, res.StatusCode, body, wantError)
	}
}

func assertGET(t *testing.T, url, wantContain string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), wantContain) {
		t.Fatalf("GET %s = %d, muốn 200 chứa %q", url, res.StatusCode, wantContain)
	}
}

func readEnvelope(t *testing.T, conn *gorilla.Conn, timeout time.Duration) envelopeDTO {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	_, raw, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read websocket: %v", err)
	}
	var env envelopeDTO
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal envelope %s: %v", raw, err)
	}
	return env
}

func getStats(t *testing.T, baseURL string) statsDTO {
	t.Helper()
	res, err := http.Get(baseURL + "/stats")
	if err != nil {
		t.Fatalf("GET /stats: %v", err)
	}
	defer res.Body.Close()
	var s statsDTO
	if err := json.NewDecoder(res.Body).Decode(&s); err != nil {
		t.Fatalf("decode /stats: %v", err)
	}
	return s
}

func waitStats(t *testing.T, baseURL string, timeout time.Duration, cond func(statsDTO) bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last statsDTO
	for time.Now().Before(deadline) {
		last = getStats(t, baseURL)
		if cond(last) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("waitStats: %s (stats cuối: %+v)", msg, last)
}
