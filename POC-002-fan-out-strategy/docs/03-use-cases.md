# 03 - Use Cases

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

POC-002 chứng minh:

> Một sự kiện Post được fan-out thành Notification **cho đúng tập Follower đang Online**, theo chiến lược cấu hình được, và hệ thống ổn định khi số Follower lớn.

Ngoài phạm vi: mất kết nối/reconnect, replay, multi-server, backpressure policy (các POC sau).

---

# 2. Actors

## 2.1 Author

User đăng Post. Trong POC, hành động đăng được mô phỏng qua REST API (Author không cần Online).

## 2.2 Follower

User theo dõi Author. Nhận Notification khi Online.

## 2.3 Notification Producer

Hệ thống bên ngoài gọi REST (curl, demo form) — thay mặt Author gọi `POST /posts`, và thao tác seed.

## 2.4 Fanout Engine (thành phần hệ thống — không phải Actor)

Thành phần thực thi fan-out theo strategy. Liệt kê để mô tả luồng; theo chuẩn Use Case, Actor phải ngoài hệ thống.

---

# 3. Danh sách Use Cases

| ID | Use Case | Actor |
|----|----------|-------|
| UC-001 | Kết nối WebSocket kèm định danh | Follower |
| UC-002 | Seed Follow graph | Notification Producer |
| UC-003 | Đăng Post | Author (qua Producer) |
| UC-004 | Fan-out Notification | Hệ thống (tự động — trigger: PostPublished) |
| UC-005 | Nhận Notification | Follower |
| UC-006 | Xem Stats | Notification Producer |

---

# UC-001 - Kết nối WebSocket kèm định danh

## Primary Actor

Follower

## Preconditions

- Server đang chạy.

## Trigger

Follower mở ứng dụng.

## Main Flow

1. Client mở WebSocket tới `/ws?userId=<id>`.
2. Server chấp nhận kết nối, gắn connection vào user đó (Connection Index).
3. Từ lúc này user được coi là **Online**.

## Postconditions

- Notification có `recipientId = <id>` sẽ được giao vào **mọi** connection của user này (multi-device).

## Exception Flow

- Thiếu `userId` → từ chối upgrade (400). Các lỗi khác: ngoài phạm vi.

---

# UC-002 - Seed Follow graph

## Primary Actor

Notification Producer

## Trigger

```
POST /admin/seed
```

## Main Flow

1. Producer gửi `authorId` + số lượng follower N (+ tùy chọn danh sách userId cụ thể).
2. Server sinh quan hệ Follow: N follower → author.
3. Trả về số follower đã tạo.

## Postconditions

- Follow graph in-memory sẵn sàng cho fan-out.

## Ghi chú

Trong hệ thống thật, Follow graph thuộc Social Graph Context (hệ thống khác) — seed API chỉ là mô phỏng biên giới đó (xem 04-domain-model mục 2).

---

# UC-003 - Đăng Post

## Primary Actor

Author (qua Notification Producer)

## Preconditions

- Author đã có follower (UC-002) — nếu không, fan-out rỗng (hợp lệ).

## Trigger

```
POST /posts
```

## Main Flow

1. Producer gửi `authorId`, `content`.
2. Server tạo Post (invariant: content không rỗng, authorId không rỗng).
3. Sự kiện **PostPublished** kích hoạt UC-004.
4. Server trả **202 Accepted** kèm thông tin post + số follower sẽ fan-out.

## Postconditions

- Post tồn tại (in-memory); fan-out đã bắt đầu (direct: đã xong khi response với strategy direct; queued: đang chạy nền).

## Ghi chú semantics

**202 Accepted** = "đã nhận và bắt đầu fan-out", KHÔNG có nghĩa mọi follower đã nhận (at-most-once, không tracking per-recipient — POC-005).

---

# UC-004 - Fan-out Notification

## Primary Actor

Hệ thống (tự động — trigger: sự kiện `PostPublished`)

## Main Flow (strategy: direct)

1. Fanout Engine lấy danh sách Follower của author.
2. Với TỪNG follower: tạo Notification (`recipientId` = follower).
3. Giao ngay tới các connection của follower đó (nếu Online).
4. Toàn bộ diễn ra **trước khi** `POST /posts` trả response.

## Main Flow (strategy: queued)

1. Fanout Engine enqueue một **FanoutJob** (post + danh sách follower) vào queue bounded.
2. `POST /posts` trả response ngay.
3. Worker pool lấy job, chia follower thành **batch**.
4. Với từng follower trong batch: tạo Notification + giao nếu Online.
5. Cập nhật stats (delivered/dropped, job done).

## Exception Flow

- Queue đầy (queued): producer bị block chờ chỗ trống — hành vi được ghi nhận, chính sách xử lý đúng nghĩa thuộc POC-006.
- Follower Offline: bỏ qua + tăng `dropped` (không lỗi).

---

# UC-005 - Nhận Notification

## Primary Actor

Follower

## Preconditions

- Follower Online (UC-001) và có follow author.

## Main Flow

1. Client nhận Envelope `{type: "notification", data}` qua WebSocket.
2. `data.recipientId` = userId của chính client.
3. Client hiển thị.

## Postconditions

- Notification xuất hiện trên giao diện — user KHÔNG follow author sẽ không bao giờ nhận (FR-006).

---

# UC-006 - Xem Stats

## Primary Actor

Notification Producer

## Trigger

```
GET /stats
```

## Main Flow

1. Server trả JSON: active connections, delivered, dropped, queue depth, jobs done.
2. Dùng để quan sát fan-out và làm số liệu so sánh strategy trong 10-poc-validation.

---

# 4. Happy Path tổng hợp

```text
Follower B, C mở WS (?userId=B, ?userId=C)      [B, C follow A; D không follow]

↓

Producer: POST /admin/seed (A ← B, C)

↓

Producer: POST /posts {authorId: A, content: "..."}

↓

202 Accepted

↓

Fan-out (direct hoặc queued)

↓

B, C nhận notification (recipientId đúng của mình)

↓

D (online, không follow) KHÔNG nhận gì
```

---

# 5. Kết luận

6 Use Case của POC-002 xoay quanh một mục tiêu:

> **Từ "push được" (POC-001) sang "push đúng người, theo chiến lược chịu được tải" — có số đo chứng minh.**

Tài liệu tiếp theo: **04-domain-model.md**
