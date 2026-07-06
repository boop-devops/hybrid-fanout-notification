# 06 - Architecture

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Kế thừa:** Decision 1–8 của POC-001/docs/06-architecture.md vẫn hiệu lực (Monolith, WebSocket, không DB, không Broker, không Queue*, fire-and-forget, Go + gorilla, Docker Compose). *Decision 5 (không Queue) được **nới** trong POC này — xem Decision 10.

---

# 1. Mục tiêu kiến trúc

- Thêm fan-out selective mà **không phá** cấu trúc POC-001: các tầng domain/application/infrastructure giữ nguyên vai trò.
- "Direct vs Queued" phải là **một điểm cấu hình**, không phải hai nhánh code chằng chịt.
- Đo được: mọi con số so sánh lấy từ `/stats` + đo phía client test.

---

# 2. Kiến trúc tổng thể

```text
                        HTTP                              WebSocket (?userId=)
                         │                                        │
                         ▼                                        ▼
              +---------------------+                 +------------------------+
              |  REST API           |                 |  WebSocket Server      |
              |  /posts /admin/seed |                 |  + Connection Index    |
              |  /stats /health     |                 |  (userId → conns)      |
              +----------+----------+                 +-----------▲------------+
                         │                                        │ Deliver(n)
                         ▼                                        │
              +---------------------+     Followers()   +---------+----------+
              |  PostService        | ────────────────► |  Social Graph      |
              |  (Application)      | ◄──────────────── |  Store (in-memory) |
              +----------+----------+                   +--------------------+
                         │ FanoutPolicy.Fanout(post, followers)
                         ▼
              +---------------------+
              |  FanoutExecutor     |––– direct: giao ngay trong request
              |  (direct | queued)  |––– queued: bounded queue + worker pool
              +---------------------+
```

Vẫn **một tiến trình**, một container.

---

# 3. Thành phần mới / thay đổi

## 3.1 WebSocket Server + Connection Index

- Kế thừa Hub POC-001, thêm: mỗi connection gắn một `userId` (từ query param khi upgrade).
- **Connection Index**: `map[userId] → set[connection]` — cập nhật khi register/unregister, cùng goroutine event-loop của Hub (không lock).
- API nội bộ mới: `Deliver(n Notification)` — tra index theo `n.recipientId`, ghi vào mọi connection của user; không có → `dropped++`.
- `Broadcast` (POC-001) giữ nguyên cho baseline.

> Connection Index ≠ Connection Registry (POC-004): index chỉ sống trong MỘT tiến trình, không chia sẻ, không failover, không presence TTL.

## 3.2 Social Graph Store

- Package riêng `socialgraph` — mô phỏng **context ngoài** (04-domain-model mục 2).
- Interface Notification Context nhìn thấy: `Followers(authorId) []string`.
- Hiện thực: map in-memory + seed API. RWMutex (đọc nhiều, ghi ít khi seed).

## 3.3 FanoutPolicy (Domain) & FanoutExecutor (Application)

- Policy: hàm thuần `Fanout(post, followers) []Notification`.
- Executor interface: `Execute(post, followers)`; hai hiện thực:
  - **DirectExecutor**: gọi Policy rồi Deliver từng cái, đồng bộ.
  - **QueuedExecutor**: đẩy `FanoutJob` vào channel bounded (`QUEUE_SIZE`); `WORKER_COUNT` worker dequeue, chia batch (`BATCH_SIZE`, mặc định 500), gọi Policy theo batch rồi Deliver.

## 3.4 Stats

- Bộ đếm atomic: `activeConnections`, `delivered`, `dropped`, `queueDepth`, `jobsDone`, `postsTotal`.
- Expose qua `GET /stats`. Không phải Monitoring/Prometheus (POC-007) — chỉ đủ để so sánh chiến lược.

---

# 4. Quyết định kiến trúc (tiếp nối Decision 1–8)

## Decision 9

### Tách FanoutPolicy (Domain) khỏi FanoutExecutor (Application)

Nghiệp vụ "ai nhận gì" không đổi giữa hai chiến lược; chỉ cách thực thi đổi. Policy thuần → test không cần hạ tầng; Executor là điểm thay thế (POC-007 sẽ thay QueuedExecutor bằng Message Broker thật).

---

## Decision 10

### Nới Decision 5: Queue in-process cho strategy `queued`

POC-001 cấm queue để giữ tối thiểu. POC-002 đưa vào **bounded channel + worker pool** — vẫn in-process, chưa phải Message Broker (Kafka/Redis vẫn thuộc POC-007).

Queue đầy → enqueue block producer. Đây là hành vi được **ghi nhận có chủ đích** (quan sát qua /stats) và là bài toán mở cho POC-006.

---

## Decision 11

### Định danh qua `?userId=`, chưa xác thực

Auth vẫn out of scope (kế thừa 02-requirements POC-001). `userId` tự khai báo đủ cho mục tiêu học fan-out. Khi có Auth (POC sau), điểm thay đổi duy nhất là bước upgrade WebSocket.

---

## Decision 12

### `POST /posts` (202) thay vì mở rộng `POST /notifications`

Notification giờ là **hệ quả của sự kiện nghiệp vụ** (PostPublished), không phải thứ Producer tạo trực tiếp. API phản ánh đúng domain. `POST /notifications` giữ nguyên làm baseline broadcast để so sánh và không phá POC-001.

**202 Accepted** (không phải 201): fan-out có thể chưa hoàn tất khi response trả về (strategy queued) — "đã nhận, đang xử lý".

---

## Decision 13

### Batch trong QueuedExecutor

Worker xử lý theo batch (mặc định 500 follower/lượt) thay vì từng người một — giảm overhead scheduling; và thay vì cả job một lượt — giữ job lớn không chiếm worker quá lâu (fairness giữa các post).

---

# 5. Cấu hình (env — kế thừa externalized configuration)

| Biến | Mặc định | Ý nghĩa |
|------|----------|---------|
| PORT | 8080 | REST + WebSocket |
| FANOUT_STRATEGY | queued | `direct` hoặc `queued` |
| WORKER_COUNT | 4 | Số worker (strategy queued) |
| QUEUE_SIZE | 1024 | Sức chứa queue (số job) |
| BATCH_SIZE | 500 | Follower mỗi batch |
| CLIENT_DIR | client | Thư mục client demo |

docker-compose.yml expose các biến này để đổi strategy không cần rebuild.

---

# 6. Luồng xử lý chính

```text
POST /posts
   ↓
PostService: NewPost → PostPublished
   ↓
SocialGraph.Followers(author)         ← biên giới context
   ↓
FanoutExecutor.Execute(post, followers)
   ├─ direct:  Policy → Deliver × N   (trong request)
   └─ queued:  Job → Queue → Workers → Policy → Deliver × N   (nền)
   ↓
Connection Index → WebSocket → Client (chỉ follower Online)
```

---

# 7. Giới hạn kiến trúc (chấp nhận có chủ đích)

- Restart mất follow graph, queue, stats (không persistence — POC-005).
- Offline follower mất notification (at-most-once).
- Queue đầy block producer (POC-006).
- Một node duy nhất (POC-004 mở rộng).
- Social Graph là mô phỏng — không có phân trang follower; 10 triệu follower thật sẽ cần streaming/pagination tại biên context này (ghi nhận cho POC-007).

---

# 8. Kiến trúc sẽ thay đổi thế nào ở POC-003

Executor `queued` + số đo của POC này là input trực tiếp: POC-003 thêm **ngưỡng follower count** — vượt ngưỡng thì KHÔNG fan-out-on-write nữa mà chuyển sang pull-on-read (feed). FanoutPolicy sẽ nhận thêm quyết định hybrid.
