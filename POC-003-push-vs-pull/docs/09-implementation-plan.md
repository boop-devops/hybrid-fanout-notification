# 09 - Implementation Plan

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Tech stack:** kế thừa POC-002 (Go + net/http + gorilla/websocket vendored, Docker multi-stage, Compose). **Kiểm tra version stable mới nhất trước khi bắt đầu implement** (chính sách version — POC-001 Decision 7). POC-002 đã pin Go 1.26.4 / gorilla v1.5.3 / alpine 3.24.1 (stable tại 2026-07-06 — cùng ngày POC-003); giữ nguyên trừ khi có bản mới hơn tại thời điểm implement.

---

# 1. Chiến lược triển khai

POC-003 **copy POC-002 làm điểm xuất phát** (mỗi POC là một module độc lập, chạy được riêng — không share code giữa các POC). Đường push giữ nguyên; công việc mới tập trung vào: RoutePolicy, Post Store, PullService, pull API, hai chiều Social Graph. Sau mỗi phase hệ thống phải chạy được.

---

# 2. Cấu trúc thư mục

```text
POC-003-push-vs-pull/

├── docs/
│
├── cmd/
│   └── server/                    # main.go — wiring (+ threshold, post store, pull service)
│
├── internal/
│   ├── domain/                    # + RoutePolicy, BuildNotification (tách từ FanoutPolicy)
│   ├── application/               # + PullService, port PostStore, StoredPost; Stats mở rộng
│   ├── infrastructure/
│   │   ├── httpapi/               # + GET /notifications; /posts thêm route; /stats mở rộng
│   │   ├── websocket/             # kế thừa nguyên vẹn (đổi import path)
│   │   └── poststore/             # MỚI — ring buffer per author + sequence toàn cục
│   ├── socialgraph/               # + followees (chiều ngược), FollowerCount
│   └── config/                    # + FANOUT_THRESHOLD, POST_STORE_CAP, PULL_LIMIT_*
│
├── client/                        # demo: + khu pull (cursor, nút GET /notifications)
├── tests/                         # scenario hybrid + integration + e2e + benchmark push-vs-pull
├── scripts/                       # e2e.sh, benchmark.sh
├── go.mod / vendor/
├── Dockerfile / docker-compose.yml / .dockerignore
└── README.md
```

---

# 3. Work Breakdown

## Phase 1 - Khởi tạo từ POC-002

- Task 1.1: Copy skeleton POC-002 (đổi module path `poc003`), chạy lại test POC-002 → xanh.
- Task 1.2: Kiểm tra version mới nhất (Go, gorilla, alpine) — cập nhật nếu có.

## Phase 2 - Social Graph hai chiều

- Task 2.1: Thêm `followees` map; `Add`/`SeedGenerated` cập nhật hai chiều trong cùng lock.
- Task 2.2: `FollowerCount(author)` O(1); `Followees(user)` trả copy.

**Deliverable:** unit test: seed xong hai chiều khớp nhau; count đúng.

## Phase 3 - Domain: RoutePolicy + BuildNotification

- Task 3.1: `BuildNotification(post, recipient)` tách từ FanoutPolicy (message không đổi so với POC-002); FanoutPolicy.Fanout dùng lại nó.
- Task 3.2: `RoutePolicy{threshold}.Decide(count)` — thuần; test boundary: threshold−1 → push, threshold → pull.

## Phase 4 - Post Store

- Task 4.1: Port `application.PostStore` + kiểu `StoredPost{Seq, Post}`.
- Task 4.2: `poststore.Store`: Append (seq++, ring per author, evict cũ nhất), ListAfter (merge + sort + limit + hasMore), LatestSeq, Len. RWMutex.

**Deliverable:** unit test: seq tăng dần; eviction đúng; ListAfter đúng thứ tự/không trùng/hasMore.

## Phase 5 - Application: PostService (route) + PullService

- Task 5.1: PostService: FollowerCount → Decide → nhánh push (nguyên POC-002) / nhánh pull (Append); trả thêm route; stats postsPush/postsPull.
- Task 5.2: PullService: Followees → ListAfter → BuildNotification per item → PullResult{items, nextCursor, hasMore}; stats pullRequests/pullDelivered.

## Phase 6 - API + Stats + Client

- Task 6.1: `GET /notifications` (validate userId/afterSeq/limit; clamp limit max).
- Task 6.2: `POST /posts` response thêm `route`; `GET /stats` thêm nhóm pull + threshold.
- Task 6.3: Client demo: khu pull (nút pull, hiển thị cursor, item gắn tag pull/push); form seed thêm ô "số follower giả".

## Phase 7 - Kiểm thử

- Task 7.1: Unit: domain (RoutePolicy boundary, BuildNotification, kế thừa Post/Notification/Fanout), poststore.
- Task 7.2: Integration (in-process): kịch bản hybrid (scenario.go — xem 10-poc-validation TC-001→TC-016) chạy với CẢ HAI strategy push; test boundary threshold bằng stack threshold nhỏ.
- Task 7.3: Benchmark: cùng N (10/1k/100k), hai stack — threshold=∞ (ép push) vs threshold=1 (ép pull) — đo latency POST /posts, thời gian 20 client online "thấy" notification, delivered vs pullDelivered → điền 10-poc-validation mục 4.
- Task 7.4: E2E (build tag e2e) trên Docker — kế thừa cách làm.

## Phase 8 - Docker

- Task 8.1: Compose thêm env FANOUT_THRESHOLD / POST_STORE_CAP / PULL_LIMIT_*.
- Task 8.2: E2E + benchmark trên container (TC cuối).

---

# 4. Thứ tự triển khai

```text
Copy POC-002 → Social Graph 2 chiều → Domain (RoutePolicy/BuildNotification)
→ Post Store → PostService (route) → PullService → API + Stats → Client demo
→ Tests → Benchmark → Docker
```

---

# 5. Rủi ro

| Rủi ro | Ảnh hưởng | Xử lý |
|--------|-----------|-------|
| Quên cập nhật chiều ngược khi seed | Pull không thấy gì — bug khó lộ vì push vẫn chạy | Unit test hai chiều khớp; scenario có TC pull-thấy |
| Double-delivery (post pull lọt vào executor hoặc ngược lại) | Sai bản chất POC | TC-008: sau post pull, WS im lặng (kiểm bằng FIFO-trick với broadcast) |
| Sort/merge ListAfter sai thứ tự hoặc trùng khi nhiều author | Cursor hỏng | Unit test nhiều author xen kẽ seq; scenario pull lặp |
| Benchmark pull đo sai (đo polling interval thay vì GET latency) | Kết luận sai về pull | Đo GET latency + time-to-visible tách riêng; ghi rõ trong 10 |
| Threshold mặc định gây nhầm ("số chuẩn") | Hiểu sai cách chọn ngưỡng | Docs ghi rõ placeholder; TC boundary chứng minh cơ chế, không chứng minh con số |

---

# 6. Tiêu chí hoàn thành

- Toàn bộ FR-001 → FR-010 hoạt động; test Phase 7 xanh.
- Bảng benchmark push vs pull có số thật (điền vào 10-poc-validation).
- `docker compose up` + E2E pass.
- 11-retrospective điền sau khi nghiệm thu.
