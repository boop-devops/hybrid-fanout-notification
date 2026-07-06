# 07 - API Design

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Kế thừa:** Envelope, JSON-only, stateless HTTP / stateful WS, port qua env — như POC-001/002. Endpoint POC-002 (`/posts`, `/admin/seed`, `/stats`, `/ws`, `/notifications` POST, `/health`, `/`) giữ nguyên trừ các mở rộng ghi dưới đây.

---

# 1. Tổng quan endpoint

| Method | Endpoint | Mô tả | Nguồn |
|--------|----------|-------|-------|
| GET | /notifications?userId=&afterSeq=&limit= | **Pull-on-Read** — notification tính lúc đọc | **MỚI** |
| POST | /posts | Đăng Post → RoutePolicy quyết định push/pull | mở rộng (thêm `route`) |
| POST | /admin/seed | Seed Follow graph (giờ ghi cả hai chiều) | kế thừa |
| GET | /stats | Số liệu — thêm nhóm pull | mở rộng |
| GET | /ws?userId= | WebSocket — chỉ đường push | kế thừa |
| POST | /notifications | Broadcast baseline POC-001 | kế thừa |
| GET | /health | Liveness + Docker healthcheck | kế thừa |
| GET | / | Client demo | kế thừa |

`GET /notifications` và `POST /notifications` là hai thao tác khác nhau trên cùng resource — GET: đọc notification của mình (pull); POST: baseline broadcast (giữ để so sánh, kế thừa FR-009 POC-002).

---

# 2. GET /notifications — Pull-on-Read

## Request

```http
GET /notifications?userId=b&afterSeq=0&limit=50
```

| Param | Kiểu | Bắt buộc | Mặc định | Mô tả |
|-------|------|----------|----------|-------|
| userId | string | **Có** | — | User đang pull (recipient của notification trả về) |
| afterSeq | int ≥ 0 | Không | 0 | Cursor: chỉ trả post có seq **>** giá trị này |
| limit | int ≥ 1 | Không | `PULL_LIMIT_DEFAULT` (50) | Số item tối đa; vượt `PULL_LIMIT_MAX` (200) → cắt xuống 200 |

## Validation

| Param | Rule | Lỗi |
|-------|------|-----|
| userId | Không rỗng (sau trim) | `USERID_REQUIRED` |
| afterSeq | Số nguyên ≥ 0 (nếu có) | `INVALID_AFTER_SEQ` |
| limit | Số nguyên ≥ 1 (nếu có) | `INVALID_LIMIT` |

## Response

```http
HTTP/1.1 200 OK
```

```json
{
  "userId": "b",
  "items": [
    {
      "seq": 7,
      "notification": {
        "id": "n-uuid",
        "recipientId": "b",
        "postId": "a1b2c3d4-...",
        "message": "celeb-01 vừa đăng: Hôm nay trời đẹp",
        "createdAt": "2026-07-06T10:00:01Z"
      }
    }
  ],
  "nextCursor": 7,
  "hasMore": false
}
```

| Field | Ý nghĩa |
|-------|---------|
| items | Sắp theo `seq` **tăng dần** (cũ → mới) |
| items[].seq | Sequence của post nguồn — nguyên liệu cho cursor |
| items[].notification | **Cùng schema với Envelope.data đường push** (mục 5); `recipientId` luôn = `userId` đang pull; `createdAt` là thời điểm materialize (lúc đọc) |
| nextCursor | Seq của item cuối; items rỗng → bằng `afterSeq` gửi lên. Client dùng làm `afterSeq` lần sau |
| hasMore | Còn item sau trang này → client pull tiếp ngay với `nextCursor` |

## Semantics

- **Không trùng**: pull với `afterSeq = nextCursor` của lần trước không trả lại item cũ.
- **Selective-on-read**: chỉ post của followee xuất hiện. Không follow ai / không có gì mới → `items: []` (200, không phải 404).
- **Stateless**: server không nhớ cursor (Decision 17). Client mất cursor → pull lại từ 0, tự dedup bằng `postId` nếu cần.
- **Retention**: post đã bị đẩy khỏi ring buffer (Decision 16) không xuất hiện — không có báo lỗi "gap" (POC-005).

---

# 3. POST /posts — mở rộng response

Request, validation, status **giữ nguyên POC-002** (202; `AUTHOR_REQUIRED` / `CONTENT_REQUIRED` / `INVALID_BODY`).

## Response (thêm `route`)

```json
{
  "post": {
    "id": "a1b2c3d4-...",
    "authorId": "celeb-01",
    "content": "Hôm nay trời đẹp",
    "createdAt": "2026-07-06T10:00:00Z"
  },
  "followers": 100002,
  "route": "pull",
  "strategy": "queued"
}
```

| Field | Ý nghĩa |
|-------|---------|
| followers | Follower count tại thời điểm đăng (dùng để quyết định route) |
| route | **MỚI** — `push` \| `pull` (Decision 14) |
| strategy | Executor đường push đang cấu hình (`direct`/`queued`) — với route pull chỉ mang tính thông tin |

**Semantics 202 theo route:** `push` — fan-out đã bắt đầu (như POC-002); `pull` — post đã nằm trong Post Store, follower thấy khi pull.

---

# 4. POST /admin/seed — kế thừa

Request/response/validation giữ nguyên POC-002. Khác biệt ngầm phía server: seed giờ cập nhật **cả hai chiều** đồ thị (followers + followees) — bắt buộc để pull hoạt động (UC-002).

---

# 5. WebSocket & Envelope — kế thừa nguyên vẹn

`GET /ws?userId=` và Envelope `{type: "notification", data}` giữ nguyên POC-002/07 mục 5. WebSocket giờ **chỉ** nhận notification route push (+ broadcast baseline). Post route pull không bao giờ xuất hiện trên WS (Decision 18).

`data` của đường push và `items[].notification` của đường pull dùng **chung schema** `NotificationData` — client xử lý một kiểu duy nhất.

---

# 6. GET /stats — mở rộng

```json
{
  "activeConnections": 3,
  "delivered": 199873,
  "dropped": 99127,
  "queueDepth": 2,
  "jobsDone": 41,
  "postsTotal": 45,
  "strategy": "queued",
  "postsPush": 42,
  "postsPull": 3,
  "pullRequests": 18,
  "pullDelivered": 5,
  "storedPosts": 3,
  "latestSeq": 3,
  "threshold": 1000
}
```

| Field mới | Ý nghĩa |
|-----------|---------|
| postsPush / postsPull | Số post theo từng route (postsPush + postsPull = postsTotal) |
| pullRequests | Số lần GET /notifications hợp lệ |
| pullDelivered | Tổng notification đã trả qua pull (materialize lúc đọc) |
| storedPosts | Số post đang nằm trong Post Store (gauge, sau retention) |
| latestSeq | Sequence mới nhất đã gán |
| threshold | `FANOUT_THRESHOLD` đang chạy — để đọc stats hiểu được route |

So `delivered` (đường push) với `pullDelivered` (đường pull) = so **tổng công việc** hai mô hình — số liệu trung tâm của 10-poc-validation mục 4.3.

---

# 7. TypeScript contracts

```typescript
// ---- kế thừa POC-002 (không đổi) ----
interface Post { id: string; authorId: string; content: string; createdAt: string; }
interface NotificationData {
    id: string;
    recipientId: string;
    postId: string;
    message: string;
    createdAt: string;
}
interface WebSocketEnvelope { type: "notification"; data: NotificationData; }
interface SeedRequest { authorId: string; followers?: number; followerIds?: string[]; }

// ---- mở rộng POC-003 ----
interface CreatePostResponse {
    post: Post;
    followers: number;
    route: "push" | "pull";          // MỚI
    strategy: "direct" | "queued";
}

interface PullItem {
    seq: number;
    notification: NotificationData;  // cùng schema với push
}

interface PullResponse {
    userId: string;
    items: PullItem[];               // sắp theo seq tăng dần
    nextCursor: number;              // afterSeq cho lần pull sau
    hasMore: boolean;
}

interface Stats {
    activeConnections: number;
    delivered: number;
    dropped: number;
    queueDepth: number;
    jobsDone: number;
    postsTotal: number;
    strategy: string;
    postsPush: number;               // MỚI từ đây xuống
    postsPull: number;
    pullRequests: number;
    pullDelivered: number;
    storedPosts: number;
    latestSeq: number;
    threshold: number;
}
```

---

# 8. HTTP Status Codes

| Status | Dùng cho |
|--------|----------|
| 200 | /health, /stats, /admin/seed, **GET /notifications** (kể cả items rỗng) |
| 201 | POST /notifications (baseline, kế thừa) |
| 202 | POST /posts — nhận và xử lý theo route |
| 400 | Vi phạm validation/invariant; thiếu userId (WS upgrade lẫn pull); afterSeq/limit sai |

---

# 9. Out of Scope

- Long-polling / SSE cho pull (client tự polling nếu muốn) — hint/streaming: POC-007.
- ETag/If-None-Match cho pull — tối ưu băng thông, ngoài mục tiêu đo đạc.
- Idempotency key /posts, phân trang follower, auth, rate limit — kế thừa các POC trước/sau.
- Gap detection khi cursor rơi ra ngoài retention — POC-005 (replay + Sequence ID per-recipient).

---

# 10. API Evolution

- **POC-004:** presence API, connection metadata; /stats thêm per-node.
- **POC-005:** ACK message type trên WS; `GET /notifications` nhận thêm ngữ nghĩa replay (per-recipient, gap detection); sequence trong Envelope đường push.
- **POC-006:** 429 + Retry-After cho cả /posts lẫn GET /notifications (backpressure hai đường).
