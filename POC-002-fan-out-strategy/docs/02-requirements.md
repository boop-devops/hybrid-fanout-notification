# 02 - Requirements

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

POC-002 mở rộng POC-001 từ **broadcast** sang **selective fan-out**: một sự kiện nghiệp vụ (Post) sinh Notification cho **đúng tập Follower**, với hai chiến lược fan-out so sánh được bằng số đo.

Kế thừa toàn bộ nền POC-001: WebSocket + Envelope, REST, Docker Compose, at-most-once, single process.

---

# 2. Business Goal

Khi một User đăng bài, các Follower đang Online của người đó nhận Notification real-time — và hệ thống **vẫn ổn định dù người đăng có bao nhiêu Follower**.

---

# 3. Functional Requirements

## FR-001

Client kết nối WebSocket phải kèm định danh user:

```
GET /ws?userId=<id>
```

Một user có thể mở **nhiều** connection (multi-device) — tất cả đều nhận Notification của user đó.

---

## FR-002

Hệ thống phải cho phép seed Follow graph để mô phỏng:

```
POST /admin/seed
```

Tạo N follower cho một author (N cấu hình được trong request).

---

## FR-003

Hệ thống phải cho phép tạo Post:

```
POST /posts
```

Post gồm: `authorId`, `content`.

---

## FR-004

Khi Post được tạo, hệ thống phải fan-out: tạo Notification **cho từng Follower** của author.

Notification giờ có thêm `recipientId` (kế thừa quyết định từ POC-001/04-domain-model mục 4.1).

---

## FR-005

Notification chỉ được giao tới Follower **đang Online** (có ít nhất một Active Connection). Follower Offline: bỏ qua, có đếm (`dropped`).

---

## FR-006

**Selective delivery**: user KHÔNG follow author thì KHÔNG nhận Notification — kể cả đang Online. (Khác biệt cốt lõi so với broadcast POC-001.)

---

## FR-007

Hệ thống phải hỗ trợ **hai chiến lược fan-out**, chọn qua biến môi trường `FANOUT_STRATEGY`:

| Strategy | Mô tả |
|----------|-------|
| `direct` | Fan-out đồng bộ ngay trong request POST /posts |
| `queued` | Enqueue FanoutJob, worker pool xử lý bất đồng bộ theo batch |

---

## FR-008

Hệ thống phải expose số liệu quan sát tối thiểu:

```
GET /stats
```

Gồm: active connections, số notification đã giao (`delivered`), bị bỏ (`dropped` — offline), queue depth và tổng job đã xử lý (strategy `queued`).

---

## FR-009

Endpoint `POST /notifications` của POC-001 (broadcast) được **giữ nguyên** làm baseline so sánh.

---

# 4. Non-functional Requirements

## NFR-001

Vẫn một Server, một tiến trình (multi-server thuộc POC-004).

---

## NFR-002

Với strategy `queued`: latency của `POST /posts` phải **gần như không phụ thuộc** số Follower (mục tiêu: p95 < 50ms với 100.000 followers, đo local).

---

## NFR-003

Với strategy `direct`: chấp nhận latency tăng theo N — **chính là điều POC phải đo và chứng minh**.

---

## NFR-004

Số worker và kích thước queue cấu hình được: `WORKER_COUNT` (mặc định 4), `QUEUE_SIZE` (mặc định 1024).

---

## NFR-005

Quy mô kiểm chứng tối đa trên máy dev: 100.000 followers/author; ≤ 200 WebSocket connections thật đồng thời.

---

## NFR-006

Toàn bộ hệ thống khởi chạy bằng `docker compose up` (kế thừa Decision 8).

---

## NFR-007

Delivery semantics vẫn **at-most-once** (nâng cấp ở POC-005).

---

# 5. Out of Scope

- Pull-on-Read / hybrid strategy — POC-003.
- Connection Registry đa node, Presence chuẩn — POC-004 (POC-002 chỉ có map user→connections trong tiến trình).
- Persistence / Replay / Offline delivery — POC-005.
- Backpressure policy (rate limit, reject, degrade) — POC-006. Queue đầy trong POC-002: producer bị block, ghi nhận qua /stats.
- Authentication / Authorization: `userId` tự khai báo.
- Unfollow, phân trang follower, follow graph động (chỉ seed một lần).

---

# 6. Actors

| Actor | Mô tả |
|-------|-------|
| Author | User đăng Post (qua Producer mô phỏng) |
| Follower | User theo dõi Author, nhận Notification |
| Notification Producer | Hệ thống bên ngoài gọi REST API (curl/demo form) |
| Client Application | Web client kết nối WS kèm userId (secondary actor) |

> Notification Service, Fanout Engine, WebSocket Server là thành phần bên trong hệ thống — không phải Actor.

---

# 7. Use Cases

Danh sách chuẩn tại **03-use-cases.md**:

| ID | Use Case |
|----|----------|
| UC-001 | Kết nối WebSocket kèm định danh |
| UC-002 | Seed Follow graph |
| UC-003 | Đăng Post |
| UC-004 | Fan-out Notification (hệ thống, tự động) |
| UC-005 | Nhận Notification |
| UC-006 | Xem Stats |

---

# 8. Success Criteria

✅ Follower online nhận Notification của author mình follow — real-time.

✅ Người không follow không nhận gì (selective).

✅ User Offline không làm hỏng fan-out; `dropped` được đếm.

✅ Chuyển strategy qua env, không đổi code.

✅ Có bảng số đo direct vs queued ở 3 mức: 10 / 1.000 / 100.000 followers (kịch bản đo trong 10-poc-validation).

✅ `docker compose up` chạy toàn bộ.

---

# 9. Constraints

- Một tiến trình; follow graph + connections + queue đều in-memory.
- Không Database, không Broker (Kafka/Redis thuộc POC-007).
- Mất toàn bộ state khi restart — chấp nhận (POC-005 giải quyết).
