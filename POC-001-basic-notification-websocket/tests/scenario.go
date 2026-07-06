// Package tests chứa kịch bản kiểm chứng end-to-end của POC-001,
// bám sát các Test Case trong 10-poc-validation.
//
// Kịch bản được dùng ở hai chế độ:
//   - In-process (integration_test.go): server httptest, chạy trong go test.
//   - E2E thật (e2e_test.go, build tag e2e): server chạy trong Docker.
package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	gorilla "github.com/gorilla/websocket"
)

type notificationDTO struct {
	ID        string `json:"id"`
	Message   string `json:"message"`
	CreatedAt string `json:"createdAt"`
}

type envelopeDTO struct {
	Type string          `json:"type"`
	Data notificationDTO `json:"data"`
}

// RunPushScenario chạy toàn bộ kịch bản TC-001 → TC-006 trên server tại baseURL.
// settle(n) được gọi sau mỗi lần dial WebSocket, với n = tổng số client kỳ vọng
// đang kết nối — cho phép caller chờ Hub xử lý xong việc đăng ký
// (tránh race: broadcast trước khi register hoàn tất, vì POC-001 là
// at-most-once, không có replay).
func RunPushScenario(t *testing.T, baseURL string, settle func(n int)) {
	t.Helper()

	// ---- TC-006: GET /health → 200 ----
	res, err := http.Get(baseURL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), `"ok"`) {
		t.Fatalf("GET /health = %d %s, want 200 ok", res.StatusCode, body)
	}

	// ---- GET / → client demo được serve ----
	res, err = http.Get(baseURL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "WebSocket") {
		t.Fatalf("GET / = %d, want 200 với client demo", res.StatusCode)
	}

	// ---- TC-001: kết nối WebSocket ----
	wsURL := "ws" + strings.TrimPrefix(baseURL, "http") + "/ws"
	conn1, _, err := gorilla.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial websocket #1: %v", err)
	}
	defer conn1.Close()
	settle(1)

	// Client thứ hai — kiểm chứng broadcast tới TẤT CẢ Active Connections.
	conn2, _, err := gorilla.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial websocket #2: %v", err)
	}
	defer conn2.Close()
	settle(2)

	// ---- TC-002: POST /notifications → 201 ----
	created := postNotification(t, baseURL, "Hello WebSocket")
	if created.ID == "" {
		t.Fatal("POST /notifications: response thiếu id")
	}
	if created.Message != "Hello WebSocket" {
		t.Fatalf("message = %q, want %q", created.Message, "Hello WebSocket")
	}

	// ---- TC-003: cả hai client nhận đúng Envelope ----
	for i, conn := range []*gorilla.Conn{conn1, conn2} {
		env := readEnvelope(t, conn)
		if env.Type != "notification" {
			t.Fatalf("client %d: envelope.type = %q, want notification", i+1, env.Type)
		}
		if env.Data.ID != created.ID {
			t.Fatalf("client %d: nhận id %q, want %q", i+1, env.Data.ID, created.ID)
		}
	}

	// ---- TC-004: nhiều Notification liên tiếp trên cùng connection ----
	want := make([]string, 0, 3)
	for i := 1; i <= 3; i++ {
		n := postNotification(t, baseURL, fmt.Sprintf("Notification #%d", i))
		want = append(want, n.ID)
	}
	for i, id := range want {
		env := readEnvelope(t, conn1)
		if env.Data.ID != id {
			t.Fatalf("TC-004: message %d có id %q, want %q (sai thứ tự hoặc mất message)", i+1, env.Data.ID, id)
		}
	}

	// ---- Invariant qua API: message rỗng → 400 MESSAGE_REQUIRED ----
	assertBadRequest(t, baseURL, `{"message":"   "}`, "MESSAGE_REQUIRED")
	// Body không phải JSON → 400 INVALID_BODY.
	assertBadRequest(t, baseURL, `not-json`, "INVALID_BODY")

	// ---- TC-005: đóng kết nối chủ động (close frame) ----
	deadline := time.Now().Add(2 * time.Second)
	_ = conn1.WriteControl(gorilla.CloseMessage,
		gorilla.FormatCloseMessage(gorilla.CloseNormalClosure, "bye"), deadline)
	_ = conn1.Close()
}

func postNotification(t *testing.T, baseURL, message string) notificationDTO {
	t.Helper()

	payload, _ := json.Marshal(map[string]string{"message": message})
	res, err := http.Post(baseURL+"/notifications", "application/json", strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("POST /notifications: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("POST /notifications = %d %s, want 201", res.StatusCode, body)
	}

	var n notificationDTO
	if err := json.NewDecoder(res.Body).Decode(&n); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return n
}

func readEnvelope(t *testing.T, conn *gorilla.Conn) envelopeDTO {
	t.Helper()

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, raw, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read websocket message: %v", err)
	}

	var env envelopeDTO
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal envelope %s: %v", raw, err)
	}
	return env
}

func assertBadRequest(t *testing.T, baseURL, payload, wantError string) {
	t.Helper()

	res, err := http.Post(baseURL+"/notifications", "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("POST /notifications: %v", err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()

	if res.StatusCode != http.StatusBadRequest || !strings.Contains(string(body), wantError) {
		t.Fatalf("POST %s = %d %s, want 400 %s", payload, res.StatusCode, body, wantError)
	}
}
