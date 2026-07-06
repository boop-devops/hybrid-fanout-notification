# 02 - Requirements

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

POC-003 mở rộng POC-002 từ **push thuần** sang **hybrid push/pull**: hệ thống tự quyết định — theo ngưỡng follower count — post nào fan-out ngay lúc ghi (push-on-write), post nào chỉ lưu lại chờ follower tự hỏi (pull-on-read).

Kế thừa toàn bộ nền POC-002: WebSocket + Connection Index, selective fan-out, executor direct/queued, Social Graph mô phỏng, Docker Compose, at-most-once, single process.

---

# 2. Business Goal

Follower của người dùng thông thường vẫn nhận notification **real-time**; post của celebrity **không được phép** tạo ra cơn bão fan-out — follower của họ nhận notification khi mở app (pull) — và hệ thống trả chi phí theo **hành vi đọc thật**, không theo con số follower.

---

# 3. Functional Requirements

## FR-001

Kế thừa POC-002: WebSocket `GET /ws?userId=` (bắt buộc userId, multi-device), seed Follow graph, `POST /posts`, selective delivery, `POST /notifications` baseline, `/stats`, `/health`.

---

## FR-002

Khi Post được tạo, hệ thống phải **quyết định route** dựa trên follower count của author so với ngưỡng cấu hình (`FANOUT_THRESHOLD`):

| Điều kiện | Route |
|-----------|-------|
| followerCount < threshold | `push` — fan-out-on-write như POC-002 |
| followerCount ≥ threshold | `pull` — chỉ lưu Post, KHÔNG fan-out |

Response của `POST /posts` phải cho biết route đã chọn.

---

## FR-003

Route `push`: hành vi giữ nguyên POC-002 (FanoutPolicy → executor direct/queued → giao cho follower online).

---

## FR-004

Route `pull`: Post được ghi vào **Post Store** kèm **sequence toàn cục tăng dần**. KHÔNG notification nào được tạo, KHÔNG follower list nào được đọc tại thời điểm ghi.

---

## FR-005

Client phải pull được notification qua REST:

```
GET /notifications?userId=<id>&afterSeq=<n>&limit=<k>
```

Server tính notification **tại thời điểm đọc**: từ post (trong Post Store) của các author mà user đang follow, có sequence > `afterSeq`, sắp theo sequence tăng dần, tối đa `limit` item.

---

## FR-006

Mỗi item pull trả về gồm `seq` + notification **cùng schema với push** (`id`, `recipientId` = user đang pull, `postId`, `message`, `createdAt`). Response kèm `nextCursor` (sequence cuối trả về) và `hasMore`.

---

## FR-007

**Selective-on-read**: user KHÔNG follow author thì pull KHÔNG thấy post của author đó — tương đương FR-006 của POC-002 nhưng ở đường đọc.

---

## FR-008

Pull lặp với cursor đã nhận (`afterSeq = nextCursor`) không trả lại item cũ (không trùng). Cursor do **client giữ** — server không lưu trạng thái đọc per-user (stateless, POC-005 mới theo dõi per-recipient).

---

## FR-009

`GET /stats` mở rộng: thêm `postsPush`, `postsPull`, `pullRequests`, `pullDelivered`, `storedPosts`, `latestSeq`, `threshold` (giữ nguyên các counter POC-002).

---

## FR-010

Post Store giới hạn số post giữ lại **per author** (`POST_STORE_CAP`, ring buffer — post cũ nhất bị đẩy ra). Pull với cursor quá cũ chỉ thấy những post còn trong buffer — giới hạn retention được chấp nhận và ghi nhận (replay đầy đủ: POC-005).

---

# 4. Non-functional Requirements

## NFR-001

Vẫn một Server, một tiến trình (multi-server thuộc POC-004).

---

## NFR-002

Route `pull`: latency của `POST /posts` phải **không phụ thuộc follower count** (mục tiêu: p95 < 10ms ở 100.000 follower, đo local) — vì không đọc follower list, không tạo notification.

---

## NFR-003

Latency của `GET /notifications` phụ thuộc số followee và số post mới — KHÔNG phụ thuộc follower count của author (mục tiêu: p95 < 50ms với ≤ 20 followee, đo local).

---

## NFR-004

Ngưỡng và giới hạn cấu hình được qua env: `FANOUT_THRESHOLD` (mặc định 1000), `POST_STORE_CAP` (mặc định 100), `PULL_LIMIT_DEFAULT` (50), `PULL_LIMIT_MAX` (200).

---

## NFR-005

Quy mô kiểm chứng tối đa trên máy dev: 100.000 follower/author; ≤ 200 WebSocket connection thật (kế thừa POC-002).

---

## NFR-006

Toàn bộ hệ thống khởi chạy bằng `docker compose up` (kế thừa Decision 8).

---

## NFR-007

Delivery semantics: đường push vẫn **at-most-once**; đường pull là **read-your-pull** — client nhận chính xác những gì còn trong Post Store sau cursor (trong giới hạn retention FR-010).

---

# 5. Out of Scope

- Persistence bền vững, replay per-recipient, ACK — POC-005 (Post Store là in-memory, restart mất).
- Push "hint" (báo client có dữ liệu mới để trigger pull) — ghi nhận là alternative, xem 06-architecture Decision 18.
- Connection Registry đa node — POC-004.
- Backpressure policy — POC-006.
- Feed ranking, merge nhiều loại event, unfollow, follow graph động.
- Authentication / Authorization (kế thừa Decision 11).
- Ngưỡng động theo tải hoặc theo user (adaptive threshold) — POC-007.

---

# 6. Actors

| Actor | Mô tả |
|-------|-------|
| Author | User đăng Post (qua Producer mô phỏng) — giờ có hai "hạng": thường (push) và celebrity (pull) |
| Follower | User theo dõi Author; nhận notification qua push (real-time) hoặc pull (khi hỏi) |
| Notification Producer | Hệ thống bên ngoài gọi REST API (curl/demo form) |
| Client Application | Web client: WebSocket + gọi pull API (secondary actor) |

---

# 7. Use Cases

Danh sách chuẩn tại **03-use-cases.md**:

| ID | Use Case |
|----|----------|
| UC-001 | Kết nối WebSocket kèm định danh (kế thừa POC-002) |
| UC-002 | Seed Follow graph (kế thừa, thêm chiều followee) |
| UC-003 | Đăng Post — hệ thống quyết định route |
| UC-004 | Fan-out Push-on-Write (route push — kế thừa POC-002) |
| UC-005 | Lưu Post cho Pull-on-Read (route pull) |
| UC-006 | Pull Notification (client hỏi) |
| UC-007 | Nhận Notification (push real-time — kế thừa) |
| UC-008 | Xem Stats |

---

# 8. Success Criteria

✅ Author dưới ngưỡng: follower online nhận real-time qua WS (đúng như POC-002).

✅ Author từ ngưỡng trở lên: KHÔNG notification nào đi qua WS; post nằm trong Post Store.

✅ Follower pull thấy đúng post của followee, sau cursor, không trùng khi pull lặp; non-follower không thấy gì.

✅ Notification pull cùng schema/message với notification push (cùng nghiệp vụ, hai thời điểm thực thi).

✅ Đổi ngưỡng qua env làm đổi route — không đổi code.

✅ Bảng số đo push vs pull ở 10 / 1.000 / 100.000 follower: latency đăng, thời gian follower thấy, tổng công việc (10-poc-validation).

✅ `docker compose up` chạy toàn bộ.

---

# 9. Constraints

- Một tiến trình; follow graph + connections + queue + **Post Store** đều in-memory.
- Không Database, không Broker (POC-007).
- Mất toàn bộ state khi restart — chấp nhận (POC-005 giải quyết).
- Post route push không lưu — offline vẫn mất (như POC-002); chỉ post route pull đọc lại được.
