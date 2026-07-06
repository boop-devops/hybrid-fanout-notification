# 07 - API Design

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Kế thừa:** Envelope, JSON-only, stateless HTTP / stateful WS, port qua env — như POC-001/docs/07-api-design.md.

---

# 1. Tổng quan endpoint

| Method | Endpoint | Mô tả | Nguồn |
|--------|----------|-------|-------|
| POST | /posts | Đăng Post → kích hoạt fan-out | **MỚI** |
| POST | /admin/seed | Seed Follow graph | **MỚI** |
| GET | /stats | Số liệu quan sát fan-out | **MỚI** |
| GET | /ws?userId= | WebSocket endpoint — giờ **bắt buộc** userId | thay đổi |
| POST | /notifications | Broadcast baseline (giữ nguyên POC-001) | kế thừa |
| GET | /health | Liveness + Docker healthcheck | kế thừa |
| GET | / | Client demo | kế thừa |

---

# 2. POST /posts

## Request

```http
POST /posts
Content-Type: application/json
```

```json
{
  "authorId": "celeb-01",
  "content": "Hôm nay trời đẹp"
}
```

## Validation

| Field | Rule | Lỗi |
|-------|------|-----|
| authorId | Không rỗng | `AUTHOR_REQUIRED` |
| content | Không rỗng (trim) | `CONTENT_REQUIRED` |

(Invariant thuộc domain — factory `NewPost`; API chỉ dịch lỗi. Body sai JSON → `INVALID_BODY`.)

## Response

```http
HTTP/1.1 202 Accepted
```

```json
{
  "post": {
    "id": "a1b2c3d4-...",
    "authorId": "celeb-01",
    "content": "Hôm nay trời đẹp",
    "createdAt": "2026-07-06T10:00:00Z"
  },
  "followers": 100000,
  "strategy": "queued"
}
```

**Semantics:** `202 Accepted` = post đã tạo, fan-out **đã bắt đầu**. Với `direct`: fan-out đã xong khi nhận response. Với `queued`: đang chạy nền. KHÔNG có cam kết per-recipient (at-most-once).

---

# 3. POST /admin/seed

## Request

```json
{
  "authorId": "celeb-01",
  "followers": 100000,
  "followerIds": ["b", "c"]
}
```

- `followers` (int ≥ 0): sinh follower giả `f-000001..f-N` follow author.
- `followerIds` (tùy chọn): thêm các userId cụ thể (để test client thật).
- Có thể dùng một trong hai hoặc cả hai. Gọi lại = cộng dồn (idempotency không đảm bảo — công cụ test, không phải API nghiệp vụ).

## Response

```http
HTTP/1.1 200 OK
```

```json
{ "authorId": "celeb-01", "totalFollowers": 100002 }
```

## Validation

| Field | Rule | Lỗi |
|-------|------|-----|
| authorId | Không rỗng | `AUTHOR_REQUIRED` |
| followers | ≥ 0 | `INVALID_FOLLOWERS` |

---

# 4. GET /stats

```http
HTTP/1.1 200 OK
```

```json
{
  "activeConnections": 3,
  "delivered": 199873,
  "dropped": 99127,
  "queueDepth": 2,
  "jobsDone": 41,
  "postsTotal": 43,
  "strategy": "queued"
}
```

| Field | Ý nghĩa |
|-------|---------|
| activeConnections | Số WebSocket connection đang mở |
| delivered | Notification đã ghi ra connection (không đồng nghĩa client đã đọc) |
| dropped | Notification bị bỏ vì recipient Offline |
| queueDepth | Số job đang chờ trong queue (0 với strategy direct) |
| jobsDone | Số FanoutJob đã xử lý xong |
| postsTotal | Tổng số post đã nhận |
| strategy | Strategy đang chạy |

---

# 5. WebSocket: GET /ws?userId=

- `userId` **bắt buộc**, không rỗng. Thiếu → từ chối upgrade `400` body `{"error":"USERID_REQUIRED"}`.
- Một user mở nhiều connection: hợp lệ (multi-device) — mọi connection đều nhận.
- Client vẫn không gửi message nghiệp vụ; one-way, at-most-once (kế thừa).

## Envelope (kế thừa) — data mở rộng

```json
{
  "type": "notification",
  "data": {
    "id": "n-uuid",
    "recipientId": "b",
    "postId": "a1b2c3d4-...",
    "message": "celeb-01 vừa đăng: Hôm nay trời đẹp",
    "createdAt": "2026-07-06T10:00:01Z"
  }
}
```

| Field | Type | Required | Ghi chú |
|-------|------|----------|---------|
| id | String (UUID) | Yes | |
| recipientId | String | Yes | **MỚI** — luôn là userId của chính connection nhận |
| postId | String (UUID) | Yes | **MỚI** — post nguồn (phục vụ POC-003/005) |
| message | String | Yes | `"<authorId> vừa đăng: <content>"` (cắt 100 ký tự) |
| createdAt | String ISO-8601 | Yes | |

Broadcast baseline (`POST /notifications`) gửi Envelope với data KHÔNG có `recipientId`/`postId` (đúng schema POC-001) — client demo phân biệt được hai loại.

---

# 6. TypeScript contracts

```typescript
interface CreatePostRequest {
    authorId: string;
    content: string;
}

interface CreatePostResponse {
    post: Post;
    followers: number;
    strategy: "direct" | "queued";
}

interface Post {
    id: string;
    authorId: string;
    content: string;
    createdAt: string;
}

interface NotificationData {
    id: string;
    recipientId: string;
    postId: string;
    message: string;
    createdAt: string;
}

interface WebSocketEnvelope {
    type: "notification";        // POC sau: "ack" | "presence" | ...
    data: NotificationData;
}

interface SeedRequest {
    authorId: string;
    followers?: number;
    followerIds?: string[];
}

interface Stats {
    activeConnections: number;
    delivered: number;
    dropped: number;
    queueDepth: number;
    jobsDone: number;
    postsTotal: number;
    strategy: string;
}
```

---

# 7. HTTP Status Codes

| Status | Dùng cho |
|--------|----------|
| 200 | /health, /stats, /admin/seed |
| 201 | /notifications (kế thừa POC-001) |
| 202 | /posts — nhận và bắt đầu fan-out |
| 400 | Vi phạm validation/invariant, thiếu userId khi upgrade |

---

# 8. Out of Scope

- Idempotency key cho /posts (POC-005 khi có persistence).
- Phân trang follower, unfollow API.
- Authentication cho /ws và /admin/* (Decision 11).
- Rate limit /posts (POC-006).
- Versioning API.

---

# 9. API Evolution

- **POC-003:** thêm `GET /feed?userId=` (pull-on-read); /posts thêm quyết định hybrid theo follower count.
- **POC-004:** presence API, connection metadata.
- **POC-005:** ACK message type, `GET /notifications?since=`, sequence ID trong Envelope.
