# 05 - Sequence Diagrams

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Thành phần tham gia

| Thành phần | Vai trò |
|------------|---------|
| Notification Producer | Actor bên ngoài: seed, đăng post |
| Client B / C / D | WebSocket client của user B, C (follow A) và D (không follow) |
| API | REST API |
| PostService | Application Service điều phối |
| SocialGraph | Social Graph Context (mô phỏng, upstream) |
| Policy | FanoutPolicy (Domain Service) |
| Executor | FanoutExecutor (direct hoặc queued) |
| Hub | WebSocket Manager + Connection Index |

---

# 2. Sequence 1 - Kết nối kèm định danh (UC-001)

```mermaid
sequenceDiagram

participant B as Client (userId=B)
participant WS as WebSocket Server
participant Hub

B->>WS: GET /ws?userId=B (Upgrade)
WS->>WS: Validate userId (rỗng → 400)
WS-->>B: 101 Switching Protocols
WS->>Hub: register(connection, userId=B)
Hub->>Hub: Connection Index[B] += connection
```

Từ đây user B là **Online**: mọi Notification có `recipientId=B` sẽ được giao vào tất cả connection trong `Connection Index[B]` (multi-device).

---

# 3. Sequence 2 - Fan-out DIRECT (UC-003 + UC-004)

```mermaid
sequenceDiagram

participant P as Producer
participant API
participant Svc as PostService
participant SG as SocialGraph
participant Pol as FanoutPolicy
participant Hub

P->>API: POST /posts {authorId: A, content}
API->>Svc: CreatePost(A, content)
Svc->>Svc: NewPost (invariant) → PostPublished
Svc->>SG: Followers(A)
SG-->>Svc: [B, C, ... N follower]
Svc->>Pol: Fanout(post, followers)
Pol-->>Svc: [N notifications (per recipient)]

loop TỪNG notification (đồng bộ, trong request)
    Svc->>Hub: Deliver(n)
    Hub->>Hub: Online? → ghi ra các connection / Offline? → dropped++
end

Svc-->>API: done (đã fan-out xong)
API-->>P: 202 Accepted {postId, followers: N}
```

**Đặc điểm:** response chỉ trả về SAU khi giao xong N notification → latency của `POST /posts` **tăng tuyến tính theo N**. Đây là điều TC-008 phải đo được.

---

# 4. Sequence 3 - Fan-out QUEUED (UC-003 + UC-004)

```mermaid
sequenceDiagram

participant P as Producer
participant API
participant Svc as PostService
participant SG as SocialGraph
participant Pol as FanoutPolicy
participant Q as Queue (bounded)
participant W as Worker pool
participant Hub

P->>API: POST /posts {authorId: A, content}
API->>Svc: CreatePost(A, content)
Svc->>SG: Followers(A)
SG-->>Svc: [N follower]
Svc->>Q: enqueue FanoutJob{post, followers}
API-->>P: 202 Accepted (NGAY — không chờ giao)

par Worker xử lý nền
    W->>Q: dequeue job
    W->>Pol: Fanout(post, batch follower)
    Pol-->>W: notifications
    loop từng notification trong batch
        W->>Hub: Deliver(n)
    end
    W->>W: stats: delivered/dropped, job done
end
```

**Đặc điểm:** response trả ngay (~hằng số). Tổng thời gian giao phụ thuộc `WORKER_COUNT` và kích thước batch. Queue đầy → enqueue bị block (ghi nhận; chính sách thật ở POC-006).

---

# 5. Sequence 4 - Selective Delivery (UC-005 + FR-006)

```mermaid
sequenceDiagram

participant P as Producer
participant Sys as Hệ thống (fan-out)
participant B as Client B (follow A)
participant C as Client C (follow A)
participant D as Client D (KHÔNG follow A)

P->>Sys: POST /posts {authorId: A}
Sys->>B: Envelope{notification, recipientId: B}
Sys->>C: Envelope{notification, recipientId: C}
Note over D: KHÔNG nhận gì — dù đang Online
```

Đây là khác biệt bản chất so với POC-001 (broadcast tới mọi connection).

---

# 6. Timeline so sánh (điều phải đo được)

```text
DIRECT  (N = 100.000):
Producer ──POST──────────────────────────────────────► 202
                 └── fan-out toàn bộ N ở đây ──┘
                 (API latency ~ N)

QUEUED  (N = 100.000):
Producer ──POST──► 202
                    └─ workers giao dần theo batch ─────────►
                    (API latency ~ hằng số; delivery kéo dài phía sau)
```

---

# 7. Điều chưa mô tả (POC sau)

- Follower offline quay lại lấy notification đã lỡ → POC-003 (pull) / POC-005 (replay).
- Nhiều WebSocket Server, routing theo Connection Registry → POC-004.
- Queue đầy: reject/shed/rate-limit → POC-006.

---

# 8. Kết luận

Bốn sequence của POC-002: identify connection, direct fan-out, queued fan-out, selective delivery. Hai sequence giữa là cùng một nghiệp vụ (FanoutPolicy không đổi) với hai cách thực thi — đúng như phân tách Policy/Executor trong 04-domain-model.

Tài liệu tiếp theo: **06-architecture.md**
