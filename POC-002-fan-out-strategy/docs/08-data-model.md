# 08 - Data Model

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Tổng quan

Toàn bộ dữ liệu vẫn **in-memory** (không DB, không broker — kế thừa). Cái mới: dữ liệu có **chủ sở hữu rõ ràng theo thành phần**, chuẩn bị tư duy database-per-service.

| Data | Chủ sở hữu | Cấu trúc |
|------|-----------|----------|
| Follow graph | Social Graph Store | `map[authorId][]followerId` |
| Connection Index | WebSocket Manager (Hub) | `map[userId]set[*Client]` |
| Post | PostService | tạo rồi thả (không lưu danh sách) |
| Notification | FanoutPolicy tạo | sống trong pipeline giao, rồi hủy |
| FanoutJob + Queue | QueuedExecutor | `chan FanoutJob` (bounded) |
| Stats | Stats collector | atomic counters |

Không thành phần nào đọc trực tiếp dữ liệu của thành phần khác — chỉ qua interface.

---

# 2. Runtime Data Objects

## 2.1 Post (Domain)

| Field | Type | Required |
|-------|------|----------|
| id | String (UUID) | Yes |
| authorId | String | Yes |
| content | String | Yes |
| createdAt | Timestamp UTC | Yes |

Lifecycle: `Created → (PostPublished → fan-out) → Destroyed`. POC-002 **không lưu** Post sau khi fan-out — POC-003 sẽ phải lưu (pull-on-read đọc lại post), đây là thay đổi lớn kế tiếp.

## 2.2 Notification (Domain — mở rộng)

| Field | Type | Required | Mới |
|-------|------|----------|-----|
| id | String (UUID) | Yes | |
| recipientId | String | Yes | ✦ |
| postId | String (UUID) | Yes | ✦ |
| message | String | Yes | |
| createdAt | Timestamp UTC | Yes | |

Không có `status` (kế thừa — POC-005). Lifecycle: `Created → Pushed | Dropped → Destroyed`.

## 2.3 FanoutJob (Application — runtime object, KHÔNG phải domain entity)

| Field | Type | Mô tả |
|-------|------|-------|
| post | Post | Post nguồn |
| followers | []String | Danh sách người nhận đã chốt tại thời điểm đăng |

Lifecycle: `Queued → Running (theo batch) → Done`. Mất khi restart (chấp nhận).

> Snapshot follower tại thời điểm enqueue: user follow SAU khi post đã đăng sẽ không nhận notification của post đó — quyết định nghiệp vụ hợp lý và đơn giản.

## 2.4 Follow (Social Graph Context)

Quan hệ thuần: `(authorId, followerId)`. Không entity, không thuộc tính thêm. Seed một chiều — không unfollow trong POC.

---

# 3. Connection Index

```text
Connection Index (trong Hub, cùng event-loop goroutine)

userId "b"  → { conn#12, conn#31 }     ← multi-device
userId "c"  → { conn#07 }
```

- Cập nhật: register (thêm), unregister (xóa; set rỗng → xóa key).
- `Deliver(n)`: tra `n.recipientId` → ghi Envelope vào từng connection của user. Không có key → `dropped++`.
- `Broadcast` (baseline POC-001): ghi vào **mọi** connection, bỏ qua index.

---

# 4. Queue (strategy: queued)

```text
chan FanoutJob, capacity = QUEUE_SIZE (mặc định 1024)

enqueue: PostService (block nếu đầy — ghi nhận, POC-006 xử lý)
dequeue: WORKER_COUNT worker (mặc định 4)
xử lý:   chia followers thành batch BATCH_SIZE (mặc định 500)
```

`queueDepth` = `len(chan)` — expose qua /stats.

---

# 5. Ước lượng bộ nhớ (quy mô NFR-005: 100.000 followers)

| Dữ liệu | Ước lượng |
|---------|-----------|
| Follow graph 100k follower × ~24 bytes (string id ngắn + slice overhead) | ~2.4 MB |
| FanoutJob giữ slice 100k id (tham chiếu chung, không copy) | ~0.8 MB/job |
| Envelope JSON một notification | ~250 bytes |
| 200 connection × send buffer 256 msg × 250 B (worst case đầy buffer) | ~12.8 MB |

Kết luận: hoàn toàn trong tầm máy dev. 10 triệu follower sẽ đẩy follow graph lên ~240 MB và job ~80 MB — **vẫn giữ được trong RAM nhưng đã thấy giới hạn**; đây là dữ kiện cho POC-003/007.

---

# 6. Stats counters

Tất cả là atomic (không lock):

| Counter | Tăng khi |
|---------|----------|
| activeConnections | register / unregister (gauge) |
| delivered | ghi Envelope ra một connection thành công |
| dropped | recipient không có connection nào |
| queueDepth | gauge = len(queue) |
| jobsDone | worker hoàn tất một job |
| postsTotal | POST /posts hợp lệ |

Lưu ý ngữ nghĩa: `delivered` đếm theo **lần ghi ra connection** (user 2 thiết bị = 2 delivered), `dropped` đếm theo **notification** (user offline = 1 dropped). Đủ cho so sánh chiến lược; chuẩn hóa lại khi có Delivery Status (POC-005).

---

# 7. Data Validation (domain invariant — kế thừa cách đặt)

| Object | Rule |
|--------|------|
| Post | authorId, content không rỗng |
| Notification | recipientId, message không rỗng |
| Seed | followers ≥ 0 |

---

# 8. Data Limitations

- Restart mất tất cả (graph, queue, stats).
- Post không truy vấn lại được (chưa lưu) → không thể pull — chính là gap POC-003 lấp.
- Không dedup: đăng 2 post = 2 notification riêng (đúng nghiệp vụ).
- Follow graph không phân trang — chấp nhận tới 100k; ghi nhận cho quy mô thật.

---

# 9. Data Evolution (POC-003 preview)

- Post store (lưu post theo author) — bắt buộc cho pull.
- Feed per-user hoặc tính-khi-đọc.
- Ngưỡng follower count trong cấu hình hybrid.
