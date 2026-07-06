# 09 - Implementation Plan

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Tech stack:** kế thừa POC-001 (Go + net/http + gorilla/websocket vendored, Docker multi-stage, Compose). **Kiểm tra version stable mới nhất trước khi bắt đầu implement** (chính sách version — POC-001 Decision 7); cập nhật go.mod/Dockerfile nếu có bản mới hơn Go 1.26.4 / gorilla v1.5.3 / alpine 3.24.1.

---

# 1. Chiến lược triển khai

POC-002 **copy POC-001 làm điểm xuất phát** (mỗi POC là một module độc lập, chạy được riêng — không share code giữa các POC để mỗi POC tự đọc hiểu được), rồi mở rộng theo các phase dưới đây. Sau mỗi phase hệ thống phải chạy được.

---

# 2. Cấu trúc thư mục

```text
POC-002-fan-out-strategy/

├── docs/
│
├── cmd/
│   └── server/                    # main.go — wiring (thêm strategy selection)
│
├── internal/
│   ├── domain/                    # Post, Notification(+recipientId), FanoutPolicy
│   ├── application/               # PostService, FanoutExecutor (direct/queued), Stats
│   ├── infrastructure/
│   │   ├── httpapi/               # + /posts /admin/seed /stats
│   │   └── websocket/             # Hub + Connection Index (userId)
│   ├── socialgraph/               # Social Graph Context (mô phỏng, upstream)
│   └── config/                    # + FANOUT_STRATEGY, WORKER_COUNT, QUEUE_SIZE, BATCH_SIZE
│
├── client/                        # demo: nhập userId, hiển thị recipientId
├── tests/                         # scenario + integration + e2e + benchmark
├── scripts/                       # e2e.sh, benchmark.sh
├── go.mod / vendor/
├── Dockerfile / docker-compose.yml / .dockerignore
└── README.md
```

---

# 3. Work Breakdown

## Phase 1 - Khởi tạo từ POC-001

- Task 1.1: Copy skeleton POC-001 (đổi module path `poc002`), chạy lại toàn bộ test POC-001 → xanh.
- Task 1.2: Kiểm tra + cập nhật version mới nhất (Go, gorilla, alpine, image tags).

## Phase 2 - Connection Index (WebSocket identity)

- Task 2.1: Upgrade yêu cầu `?userId=` (thiếu → 400 USERID_REQUIRED).
- Task 2.2: Hub giữ `map[userId]set[*Client]`; register/unregister cập nhật index; multi-device.
- Task 2.3: `Deliver(n)` theo recipientId; giữ `Broadcast` baseline.

**Deliverable:** integration test: 2 connection cùng user đều nhận; user khác không nhận khi Deliver.

## Phase 3 - Social Graph Store

- Task 3.1: Package `socialgraph`: `Followers(authorId)`, `Add(author, followers...)`, RWMutex.
- Task 3.2: API `POST /admin/seed` (sinh `f-000001..N` + followerIds tùy chọn).

**Deliverable:** seed 100k trong < 1s; /stats chưa cần.

## Phase 4 - Domain: Post + FanoutPolicy

- Task 4.1: `NewPost` (invariant authorId/content), `NewNotification` thêm recipientId/postId.
- Task 4.2: `FanoutPolicy.Fanout(post, followers) []Notification` — thuần, unit test không cần hạ tầng.

## Phase 5 - Executors

- Task 5.1: Interface `FanoutExecutor.Execute(post, followers)`.
- Task 5.2: `DirectExecutor` — tuần tự trong request.
- Task 5.3: `QueuedExecutor` — bounded chan + worker pool + batch; drain khi shutdown (context).
- Task 5.4: `PostService` wiring; chọn executor theo `FANOUT_STRATEGY`.

**Deliverable:** đổi env → đổi hành vi, không đổi code.

## Phase 6 - API + Stats

- Task 6.1: `POST /posts` (202, response gồm followers + strategy).
- Task 6.2: Stats counters + `GET /stats`.
- Task 6.3: Client demo: ô nhập userId trước khi connect; hiển thị notification kèm recipientId; giữ form broadcast baseline.

## Phase 7 - Kiểm thử

- Task 7.1: Unit: domain (Post, Notification, FanoutPolicy).
- Task 7.2: Integration (in-process): kịch bản selective (B, C nhận; D không), multi-device, offline dropped, cả HAI strategy (chạy scenario 2 lần với executor khác nhau).
- Task 7.3: Benchmark script: seed 10 / 1.000 / 100.000 → đo latency POST /posts và thời gian giao đủ cho k client online — xuất bảng cho 10-poc-validation.
- Task 7.4: E2E (build tag e2e) chạy trên Docker — kế thừa cách làm POC-001.

## Phase 8 - Docker

- Task 8.1: Compose thêm env FANOUT_STRATEGY/WORKER_COUNT/QUEUE_SIZE/BATCH_SIZE.
- Task 8.2: Chạy E2E + benchmark trên container (TC-011).

---

# 4. Thứ tự triển khai

```text
Copy POC-001 → Connection Index → Social Graph → Domain (Post/Policy)
→ Direct Executor → Queued Executor → API + Stats → Client demo
→ Tests → Benchmark → Docker
```

---

# 5. Rủi ro

| Rủi ro | Ảnh hưởng | Xử lý |
|--------|-----------|-------|
| 100k notification làm nghẽn event-loop Hub | Deliver chậm toàn hệ | Deliver qua index O(1) per recipient; đo sớm ở Phase 7 |
| Queue block làm treo POST /posts khi đầy | Test benchmark treo | Ghi nhận rõ hành vi; timeout ở phía test harness |
| Đo latency trên máy dev nhiễu | Số liệu khó so sánh | So sánh TƯƠNG ĐỐI direct vs queued cùng máy, cùng lần chạy |
| Copy POC-001 lệch (quên sửa module path) | Build fail | Task 1.1 chạy lại test ngay sau copy |

---

# 6. Tiêu chí hoàn thành

- Toàn bộ FR-001 → FR-009 hoạt động; test Phase 7 xanh.
- Bảng benchmark direct vs queued có số thật (điền vào 10-poc-validation).
- `docker compose up` + E2E pass (TC-011).
- 11-retrospective điền sau khi nghiệm thu.
