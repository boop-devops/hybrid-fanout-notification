# 05 - Sequence Diagrams

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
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
| Client B / C / D | Client của B, C (follow alice + celeb-01) và D (không follow ai) |
| API | REST API |
| PostService / PullService | Application Service đường ghi / đường đọc |
| SocialGraph | Social Graph Context (mô phỏng, upstream) |
| Route | RoutePolicy (Domain Service) |
| Policy | FanoutPolicy + BuildNotification (Domain) |
| Executor | FanoutExecutor (direct/queued — kế thừa POC-002) |
| Store | Post Store (per-author ring buffer + sequence) |
| Hub | WebSocket Manager + Connection Index |

Sequence kết nối WS (UC-001) giữ nguyên POC-002/05 Sequence 1 — không lặp lại.

---

# 2. Sequence 1 - Đăng post, route PUSH (UC-003 + UC-004)

Author `alice` có 2 follower (< threshold).

```mermaid
sequenceDiagram

participant P as Producer
participant API
participant Svc as PostService
participant SG as SocialGraph
participant R as RoutePolicy
participant Ex as Executor (queued)
participant Hub

P->>API: POST /posts {authorId: alice, content}
API->>Svc: CreatePost(alice, content)
Svc->>Svc: NewPost (invariant) → PostPublished
Svc->>SG: FollowerCount(alice)
SG-->>Svc: 2
Svc->>R: Decide(2)
R-->>Svc: push  (2 < threshold)
Svc->>SG: Followers(alice)
SG-->>Svc: [B, C]
Svc->>Ex: Execute(post, [B, C])
API-->>P: 202 {route: "push", followers: 2}

par Worker giao nền (như POC-002)
    Ex->>Hub: Deliver(n_B), Deliver(n_C)
    Hub-->>Hub: B, C online → ghi ra connection
end
```

Toàn bộ nhánh sau `Decide → push` là POC-002 nguyên vẹn (05/Seq 2–3).

---

# 3. Sequence 2 - Đăng post, route PULL (UC-003 + UC-005)

Author `celeb-01` có 100.002 follower (≥ threshold).

```mermaid
sequenceDiagram

participant P as Producer
participant API
participant Svc as PostService
participant SG as SocialGraph
participant R as RoutePolicy
participant St as Post Store

P->>API: POST /posts {authorId: celeb-01, content}
API->>Svc: CreatePost(celeb-01, content)
Svc->>Svc: NewPost → PostPublished
Svc->>SG: FollowerCount(celeb-01)
SG-->>Svc: 100002
Svc->>R: Decide(100002)
R-->>Svc: pull  (≥ threshold)
Svc->>St: Append(post)
St->>St: seq++ → StoredPost{seq: 7, post}
St-->>Svc: stored
API-->>P: 202 {route: "pull", followers: 100002}

Note over Svc,St: KHÔNG đọc danh sách follower.<br/>KHÔNG tạo notification nào.<br/>KHÔNG có gì đi qua WebSocket.
```

**Đặc điểm:** chi phí không phụ thuộc N — `POST /posts` với 100k follower nhanh như với 2 follower. Đây là điều benchmark 4.1 (10-poc-validation) phải đo được.

---

# 4. Sequence 3 - Pull-on-Read (UC-006)

Follower B mở app (hoặc bấm refresh), cursor hiện tại `afterSeq=3`.

```mermaid
sequenceDiagram

participant B as Client B
participant API
participant Svc as PullService
participant SG as SocialGraph
participant St as Post Store
participant Pol as BuildNotification

B->>API: GET /notifications?userId=B&afterSeq=3&limit=50
API->>Svc: Pull(B, 3, 50)
Svc->>SG: Followees(B)
SG-->>Svc: [alice, celeb-01]
Svc->>St: ListAfter([alice, celeb-01], afterSeq=3, limit=50)
St-->>Svc: [{seq:7, post celeb-01}] , hasMore=false

loop từng StoredPost (materialize-on-read)
    Svc->>Pol: BuildNotification(post, recipient=B)
    Pol-->>Svc: Notification{recipientId: B, postId, message}
end

Svc-->>API: items=[{seq:7, notification}], nextCursor=7, hasMore=false
API-->>B: 200 OK
B->>B: cursor := 7  (client giữ — server stateless)
```

Lưu ý: `alice` không có post nào trong Store (post của alice đi route push, không được lưu — Rule 4). Pull chỉ nhìn thấy thế giới pull.

---

# 5. Sequence 4 - Pull lặp & selective-on-read (FR-007/008)

```mermaid
sequenceDiagram

participant B as Client B (cursor=7)
participant D as Client D (không follow ai)
participant API

B->>API: GET /notifications?userId=B&afterSeq=7
API-->>B: 200 {items: [], nextCursor: 7, hasMore: false}
Note over B: Không trùng — post seq 7 không quay lại

D->>API: GET /notifications?userId=D&afterSeq=0
API-->>D: 200 {items: [], nextCursor: 0, hasMore: false}
Note over D: Selective-on-read — không followee, không thấy gì
```

---

# 6. Timeline so sánh (điều phải đo được)

```text
PUSH  (N = 100.000, queued):
Producer ──POST──► 202 (nhanh)
                    └─ workers tạo + giao 100.000 notification ────────►
                       (tổng công việc ~ N, bất kể bao nhiêu người đọc)
Follower online:  thấy sau ~ms      Follower offline: MẤT (dropped)

PULL  (N = 100.000):
Producer ──POST──► 202 (nhanh, O(1) — không đọc follower list)
                    └─ (không có gì chạy nền)
Follower mở app ──GET /notifications──► thấy post
                       (tổng công việc ~ SỐ LẦN ĐỌC THẬT — 20 reader = 20 lần tính)
Follower offline lúc đăng: vẫn thấy khi quay lại (trong retention)
```

Cùng một sự kiện: push trả chi phí theo **N follower**, pull trả theo **usage** — cốt lõi của PROBLEM.md Vấn đề 2.

---

# 7. Điều chưa mô tả (POC sau)

- Push "hint" để client biết lúc nào nên pull (thay vì polling) — Decision 18, POC-007 xem xét cùng Broker.
- Replay đường push cho follower offline → POC-005.
- Nhiều WebSocket Server, routing — POC-004.
- Post Store đầy/quá tải đường pull — POC-006 (backpressure cả đường đọc).

---

# 8. Kết luận

Bốn sequence của POC-003: route push (kế thừa), route pull (O(1) lúc ghi), pull-on-read (materialize lúc đọc), pull lặp/selective. Điểm chốt nằm ở chỗ **RoutePolicy rẽ nhánh TRƯỚC khi bất kỳ chi phí O(N) nào phát sinh** — kể cả việc đọc danh sách follower.

Tài liệu tiếp theo: **06-architecture.md**
