# 01. Discovery

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Kế thừa:** Discovery cấp dự án nằm ở POC-001/docs/01-discovery.md. Tài liệu này chỉ phân tích riêng bài toán Fan-out.

---

# 1. Bối cảnh sau POC-001

POC-001 đã chứng minh: Server có thể chủ động Push Notification tới Client qua WebSocket.

Nhưng POC-001 có một giới hạn cố ý: **broadcast** — mọi Notification được gửi tới **tất cả** Active Connections. Không có khái niệm "gửi đúng người".

Hệ thống thật không hoạt động như vậy:

```
User A đăng bài

↓

CHỈ những Follower của A nhận Notification
```

---

# 2. Problem Statement

Khi một sự kiện (Post) xảy ra, hệ thống phải:

1. Xác định **đúng tập người nhận** (Followers của Author) — selective, không broadcast.
2. Tạo Notification **cho từng người nhận** (Notification giờ có `recipientId`).
3. Giao tới những người nhận **đang Online** mà **không làm sụp hệ thống** khi số Follower lớn.

Đây là bài toán **Fan-out**: 1 event → N notifications.

---

# 3. Vì sao Fan-out khó?

## 3.1 Chi phí tỉ lệ theo N

| Followers | Số Notification phải tạo + giao |
|-----------|--------------------------------|
| 10 | 10 |
| 1.000 | 1.000 |
| 100.000 | 100.000 |
| 10.000.000 | 10.000.000 |

Một request `POST /posts` duy nhất có thể sinh ra khối lượng công việc gấp hàng triệu lần chính nó.

## 3.2 Fan-out ngay trong request (naive)

```
POST /posts
  → loop 100.000 followers
  → tạo + giao 100.000 notifications
  → mới trả response
```

Hậu quả:

- API latency tỉ lệ tuyến tính theo N — người đăng bài phải chờ.
- CPU/memory spike ngay trên request path.
- Một celebrity đăng bài làm nghẽn toàn bộ API cho mọi người khác.

## 3.3 Online << Followers

Thực tế chỉ một phần nhỏ Follower đang Online. Fan-out tới người Offline trong POC này là **lãng phí thuần túy** (chưa có persistence — POC-005 mới lưu). Hệ thống nên tốn chi phí theo **số người thực sự nhận được**, không theo tổng số Follower.

> Đây là mầm của nguyên tắc trong PROBLEM.md: *scale theo Usage Pattern, không scale theo số Follower* — sẽ phát triển đầy đủ ở POC-003 (Push vs Pull).

---

# 4. Câu hỏi POC-002 phải trả lời

- Làm sao gửi **đúng Follower**, không gửi người ngoài? (selective delivery)
- Notification per-recipient khác gì Notification broadcast? (domain model)
- Fan-out **ngay trong request** (direct) và fan-out **qua queue + worker** (queued) khác nhau thế nào về:
  - API latency (người đăng bài cảm nhận)?
  - Thời gian giao toàn bộ (follower cảm nhận)?
  - Độ ổn định khi N tăng?
- Điều gì xảy ra khi queue đầy? (chỉ quan sát — xử lý đúng nghĩa ở POC-006)
- Server làm sao biết connection nào thuộc user nào? (mức tối thiểu — Connection Registry đầy đủ ở POC-004)

---

# 5. Phạm vi

## Bao gồm

- Follow graph (in-memory, seed được).
- Client kết nối WebSocket **kèm định danh** (`userId`).
- `POST /posts` → fan-out Notification (có `recipientId`) tới Followers đang Online.
- Hai chiến lược fan-out chuyển đổi qua cấu hình: **direct** và **queued**.
- Đo lường để so sánh chiến lược (latency, thời gian giao, queue depth).

## Không bao gồm (thuộc POC sau)

- Pull-on-Read, hybrid theo follower count — POC-003.
- Connection Registry đa node, Presence, Routing — POC-004.
- Persistence, Replay, Retry, giao cho user Offline — POC-005.
- Backpressure policy đúng nghĩa (rate limit, shedding) — POC-006.
- Authentication (userId tự khai báo, không xác thực).

---

# 6. Giả định

- Một tiến trình, một WebSocket Server (như POC-001).
- Follow graph là dữ liệu mô phỏng, seed qua API — trong hệ thống thật nó thuộc một context khác (Social Graph), xem 04-domain-model.
- Follower Offline: notification bị bỏ qua (at-most-once, không lưu) — chấp nhận, có đo đếm (dropped count).
- Quy mô mô phỏng tối đa trên máy dev: 100.000 followers/author, ≤ 200 WebSocket connections thật.

---

# 7. Kết quả mong đợi của Discovery

Sau POC-002, chúng ta phải **chỉ ra được bằng số đo** (không phải cảm tính):

1. Direct fan-out: API latency tăng theo N → không chấp nhận được với N lớn.
2. Queued fan-out: API latency phẳng (~hằng số), tổng thời gian giao kiểm soát được bằng số worker.
3. Selective delivery đúng: người không follow **không** nhận notification.

Ba kết quả này là tiền đề trực tiếp cho POC-003 (khi nào push, khi nào pull).
