// Package tests chứa kịch bản kiểm chứng của POC-003 (10-poc-validation).
//
// RunHybridScenario chỉ dùng PUBLIC API (REST + WebSocket + /stats) nên chạy
// được ở cả hai chế độ: in-process (integration) và server thật (e2e/Docker).
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

	PostsPush     int64 `json:"postsPush"`
	PostsPull     int64 `json:"postsPull"`
	PullRequests  int64 `json:"pullRequests"`
	PullDelivered int64 `json:"pullDelivered"`
	StoredPosts   int   `json:"storedPosts"`
	LatestSeq     int64 `json:"latestSeq"`
	Threshold     int   `json:"threshold"`
}

type postDTO struct {
	Post struct {
		ID       string `json:"id"`
		AuthorID string `json:"authorId"`
	} `json:"post"`
	Followers int    `json:"followers"`
	Route     string `json:"route"`
	Strategy  string `json:"strategy"`
}

type pullItemDTO struct {
	Seq          int64            `json:"seq"`
	Notification notificationData `json:"notification"`
}

type pullDTO struct {
	UserID     string        `json:"userId"`
	Items      []pullItemDTO `json:"items"`
	NextCursor int64         `json:"nextCursor"`
	HasMore    bool          `json:"hasMore"`
}

// RunHybridScenario chạy TC-001 → TC-014 + TC-016 (10-poc-validation; TC-015
// boundary và TC-017 retention cần stack cấu hình riêng — integration_test).
//
// settle(n) được gọi sau mỗi đợt dial — chờ server đăng ký đủ n connection.
// Kịch bản dùng userId/authorId gắn suffix duy nhất theo lần chạy để chạy
// lặp lại được trên server sống lâu (e2e); số liệu /stats kiểm theo DELTA.
//
// Kịch bản tự đọc threshold từ /stats để seed celebrity vượt ngưỡng —
// chạy đúng với mọi FANOUT_THRESHOLD server đang cấu hình.
func RunHybridScenario(t *testing.T, baseURL string, settle func(n int)) {
	t.Helper()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	alice := "alice-" + suffix // author thường → push
	celeb := "celeb-" + suffix // celebrity → pull
	userB, userC, userD := "b-"+suffix, "c-"+suffix, "d-"+suffix
	offline := "offline-" + suffix

	// ---- health + client demo ----
	assertGET(t, baseURL+"/health", `"ok"`)
	assertGET(t, baseURL+"/", "Pull")

	// ---- TC-001: thiếu userId → 400 (kế thừa) ----
	wsBase := "ws" + strings.TrimPrefix(baseURL, "http")
	_, resp, err := gorilla.DefaultDialer.Dial(wsBase+"/ws", nil)
	if err == nil {
		t.Fatal("dial không userId: muốn bị từ chối, lại thành công")
	}
	if resp == nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("dial không userId: muốn HTTP 400, got %v", resp)
	}

	// ---- Connect: b (2 thiết bị — multi-device), c, d (không follow ai) ----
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
	b2 := dial(userB)
	defer b2.Close()
	settle(2)
	c := dial(userC)
	defer c.Close()
	settle(3)
	d := dial(userD)
	defer d.Close()
	settle(4)

	// ---- TC-002: seed author thường (3 follower thật, dưới ngưỡng) ----
	var seedRes struct {
		TotalFollowers int `json:"totalFollowers"`
	}
	postJSON(t, baseURL+"/admin/seed", fmt.Sprintf(
		`{"authorId":%q,"followerIds":[%q,%q,%q]}`, alice, userB, userC, offline),
		http.StatusOK, &seedRes)
	if seedRes.TotalFollowers != 3 {
		t.Fatalf("totalFollowers = %d, want 3", seedRes.TotalFollowers)
	}

	// ---- TC-003: seed celebrity — vượt ngưỡng server đang chạy ----
	stats0 := getStats(t, baseURL)
	if stats0.Threshold < 1 {
		t.Fatalf("/stats threshold = %d — server chưa expose ngưỡng?", stats0.Threshold)
	}
	fake := stats0.Threshold + 100 // chắc chắn ≥ threshold sau khi cộng b, c
	postJSON(t, baseURL+"/admin/seed", fmt.Sprintf(
		`{"authorId":%q,"followers":%d,"followerIds":[%q,%q]}`, celeb, fake, userB, userC),
		http.StatusOK, &seedRes)
	if seedRes.TotalFollowers != fake+2 {
		t.Fatalf("totalFollowers = %d, want %d", seedRes.TotalFollowers, fake+2)
	}

	// ---- TC-004: post author thường → route push ----
	var alicePost postDTO
	postJSON(t, baseURL+"/posts", fmt.Sprintf(
		`{"authorId":%q,"content":"Bài của người thường"}`, alice),
		http.StatusAccepted, &alicePost)
	if alicePost.Route != "push" {
		t.Fatalf("route = %q, want push (3 follower < threshold %d)", alicePost.Route, stats0.Threshold)
	}
	if alicePost.Followers != 3 || alicePost.Post.ID == "" || alicePost.Strategy == "" {
		t.Fatalf("response thiếu dữ liệu: %+v", alicePost)
	}

	// ---- TC-005: b (cả 2 thiết bị) và c nhận real-time, đúng người ----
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
		if env.Data.PostID != alicePost.Post.ID {
			t.Fatalf("%s: postId = %q, want %q", name, env.Data.PostID, alicePost.Post.ID)
		}
		if !strings.Contains(env.Data.Message, alice) {
			t.Fatalf("%s: message %q thiếu author", name, env.Data.Message)
		}
	}

	// offline follower của alice → dropped +1 (poll — queued giao nền).
	waitStats(t, baseURL, 5*time.Second, func(s statsDTO) bool {
		return s.Dropped >= stats0.Dropped+1
	}, "dropped chưa tăng (offline follower, route push)")

	// ---- TC-006: post celebrity → route pull ----
	var celebPost1 postDTO
	postJSON(t, baseURL+"/posts", fmt.Sprintf(
		`{"authorId":%q,"content":"Bài của celebrity"}`, celeb),
		http.StatusAccepted, &celebPost1)
	if celebPost1.Route != "pull" {
		t.Fatalf("route = %q, want pull (%d follower ≥ threshold %d)",
			celebPost1.Route, celebPost1.Followers, stats0.Threshold)
	}
	if celebPost1.Followers != fake+2 {
		t.Fatalf("followers = %d, want %d", celebPost1.Followers, fake+2)
	}

	// ---- TC-007: Post Store nhận post ----
	waitStats(t, baseURL, 3*time.Second, func(s statsDTO) bool {
		return s.PostsPull >= stats0.PostsPull+1 &&
			s.StoredPosts >= 1 &&
			s.LatestSeq >= stats0.LatestSeq+1
	}, "postsPull/storedPosts/latestSeq chưa phản ánh post route pull")

	// ---- TC-009: pull từ 0 — thấy ĐÚNG post celebrity (post alice không lưu) ----
	pull1 := pullGet(t, baseURL, userB, 0, 0)
	if len(pull1.Items) != 1 {
		t.Fatalf("pull b: %d item, want 1 (chỉ post celebrity — post push không vào store)", len(pull1.Items))
	}
	item := pull1.Items[0]
	if item.Notification.RecipientID != userB {
		t.Fatalf("pull b: recipientId = %q, want %q (materialize-on-read)", item.Notification.RecipientID, userB)
	}
	if item.Notification.PostID != celebPost1.Post.ID {
		t.Fatalf("pull b: postId = %q, want %q", item.Notification.PostID, celebPost1.Post.ID)
	}
	if !strings.Contains(item.Notification.Message, celeb) {
		t.Fatalf("pull b: message %q thiếu author (phải cùng quy tắc với push)", item.Notification.Message)
	}
	if item.Seq < 1 || pull1.NextCursor != item.Seq || pull1.HasMore {
		t.Fatalf("pull b: seq=%d nextCursor=%d hasMore=%v — cursor sai", item.Seq, pull1.NextCursor, pull1.HasMore)
	}

	// ---- TC-010: pull lặp với cursor → không trùng ----
	pull2 := pullGet(t, baseURL, userB, pull1.NextCursor, 0)
	if len(pull2.Items) != 0 || pull2.NextCursor != pull1.NextCursor || pull2.HasMore {
		t.Fatalf("pull lặp: items=%d nextCursor=%d hasMore=%v — muốn rỗng/cursor giữ nguyên/false",
			len(pull2.Items), pull2.NextCursor, pull2.HasMore)
	}

	// ---- TC-011: selective-on-read — d không follow ai ----
	pullD := pullGet(t, baseURL, userD, 0, 0)
	if len(pullD.Items) != 0 || pullD.NextCursor != 0 {
		t.Fatalf("pull d: items=%d nextCursor=%d — muốn rỗng (không follow ai)",
			len(pullD.Items), pullD.NextCursor)
	}

	// ---- TC-012: celebrity đăng tiếp → pull với cursor cũ chỉ thấy bài mới ----
	var celebPost2 postDTO
	postJSON(t, baseURL+"/posts", fmt.Sprintf(
		`{"authorId":%q,"content":"Bài thứ hai của celebrity"}`, celeb),
		http.StatusAccepted, &celebPost2)
	if celebPost2.Route != "pull" {
		t.Fatalf("route post 2 = %q, want pull", celebPost2.Route)
	}
	pull3 := pullGet(t, baseURL, userB, pull1.NextCursor, 0)
	if len(pull3.Items) != 1 || pull3.Items[0].Notification.PostID != celebPost2.Post.ID {
		t.Fatalf("pull sau post 2: got %+v, want đúng 1 item của post 2", pull3.Items)
	}
	if pull3.Items[0].Seq <= pull1.NextCursor {
		t.Fatalf("seq post 2 = %d, phải > cursor cũ %d (tăng dần)", pull3.Items[0].Seq, pull1.NextCursor)
	}

	// ---- TC-013: limit + hasMore (đang có 2 post trong store của celeb) ----
	page1 := pullGet(t, baseURL, userB, 0, 1)
	if len(page1.Items) != 1 || !page1.HasMore {
		t.Fatalf("limit=1 trang 1: items=%d hasMore=%v, want 1/true", len(page1.Items), page1.HasMore)
	}
	if page1.Items[0].Notification.PostID != celebPost1.Post.ID {
		t.Fatalf("trang 1 phải là post CŨ trước (seq tăng dần), got postId %q", page1.Items[0].Notification.PostID)
	}
	page2 := pullGet(t, baseURL, userB, page1.NextCursor, 1)
	if len(page2.Items) != 1 || page2.HasMore || page2.Items[0].Notification.PostID != celebPost2.Post.ID {
		t.Fatalf("limit=1 trang 2: %+v hasMore=%v, want post 2/false", page2.Items, page2.HasMore)
	}

	// ---- TC-008: WebSocket im lặng với post route pull ----
	// FIFO-trick (kế thừa POC-002): broadcast baseline — message KẾ TIẾP của
	// mọi connection phải là broadcast này. Nếu post celebrity đã lọt qua
	// đường push (bug double-delivery), nó sẽ đứng trước broadcast trong
	// FIFO của connection và assert dưới đây bắt được. Các round-trip pull
	// ở trên đã cho đường push (nếu có bug) thừa thời gian để giao.
	postJSON(t, baseURL+"/notifications", `{"message":"hello all"}`, http.StatusCreated, nil)
	for name, conn := range map[string]*gorilla.Conn{
		userB + "#1": b1, userB + "#2": b2, userC: c, userD: d,
	} {
		env := readEnvelope(t, conn, 5*time.Second)
		if env.Data.Message != "hello all" {
			t.Fatalf("%s: message đầu tiên sau broadcast = %q, want %q (post pull rò qua WS?)",
				name, env.Data.Message, "hello all")
		}
		if env.Data.RecipientID != "" {
			t.Fatalf("%s: broadcast phải theo schema POC-001 (không recipientId), got %q",
				name, env.Data.RecipientID)
		}
	}

	// ---- TC-014: validation pull + kế thừa POST /posts, seed ----
	assertBadRequestGET(t, baseURL+"/notifications", "USERID_REQUIRED")
	assertBadRequestGET(t, baseURL+"/notifications?userId="+userB+"&afterSeq=abc", "INVALID_AFTER_SEQ")
	assertBadRequestGET(t, baseURL+"/notifications?userId="+userB+"&afterSeq=-1", "INVALID_AFTER_SEQ")
	assertBadRequestGET(t, baseURL+"/notifications?userId="+userB+"&limit=0", "INVALID_LIMIT")
	assertBadRequestGET(t, baseURL+"/notifications?userId="+userB+"&limit=xyz", "INVALID_LIMIT")
	assertBadRequest(t, baseURL+"/posts", fmt.Sprintf(`{"authorId":%q,"content":"  "}`, alice), "CONTENT_REQUIRED")
	assertBadRequest(t, baseURL+"/posts", `{"authorId":"","content":"x"}`, "AUTHOR_REQUIRED")
	assertBadRequest(t, baseURL+"/admin/seed", `{"authorId":"a","followers":-1}`, "INVALID_FOLLOWERS")

	// ---- TC-016: stats khớp kỳ vọng (delta so với stats0) ----
	waitStats(t, baseURL, 5*time.Second, func(s statsDTO) bool {
		return s.Delivered >= stats0.Delivered+7 && // alice: b×2+c = 3; broadcast: 4
			s.Dropped >= stats0.Dropped+1 && // offline follower của alice
			s.PostsTotal >= stats0.PostsTotal+3 &&
			s.PostsPush >= stats0.PostsPush+1 &&
			s.PostsPull >= stats0.PostsPull+2 &&
			s.PullRequests >= stats0.PullRequests+6 && // 6 pull hợp lệ ở trên
			s.PullDelivered >= stats0.PullDelivered+4 // TC-009:1 + TC-012:1 + TC-013:2
	}, "stats chưa khớp kỳ vọng hybrid")

	// Đóng chủ động một connection (kế thừa POC-001/002).
	deadline := time.Now().Add(2 * time.Second)
	_ = b1.WriteControl(gorilla.CloseMessage,
		gorilla.FormatCloseMessage(gorilla.CloseNormalClosure, "bye"), deadline)
}

// --- helpers (dùng chung cho integration/e2e/benchmark) ---

// pullGet gọi GET /notifications; limit ≤ 0 → không gửi param limit.
func pullGet(t *testing.T, baseURL, userID string, afterSeq int64, limit int) pullDTO {
	t.Helper()

	u := fmt.Sprintf("%s/notifications?userId=%s&afterSeq=%d",
		baseURL, url.QueryEscape(userID), afterSeq)
	if limit > 0 {
		u += fmt.Sprintf("&limit=%d", limit)
	}

	res, err := http.Get(u)
	if err != nil {
		t.Fatalf("GET %s: %v", u, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d %s, want 200", u, res.StatusCode, body)
	}
	var out pullDTO
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("decode pull %s: %v (%s)", u, err, body)
	}
	return out
}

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

func assertBadRequestGET(t *testing.T, url, wantError string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest || !strings.Contains(string(body), wantError) {
		t.Fatalf("GET %s = %d %s, want 400 %s", url, res.StatusCode, body, wantError)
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
