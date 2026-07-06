# 04 - Domain Model

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

POC-002 mở rộng domain model của POC-001 theo đúng những gì đã được đánh dấu "thuộc POC-002": Notification có `recipientId`, xuất hiện Post/Follower, và Domain Service đầu tiên.

Nguyên tắc giữ nguyên: domain không phụ thuộc infrastructure; WebSocket vẫn chỉ là kênh vận chuyển.

---

# 2. Bounded Context

POC-002 có **hai** context:

## 2.1 Notification Context (core — của chúng ta)

Toàn bộ nghiệp vụ tạo và giao Notification.

## 2.2 Social Graph Context (upstream — mô phỏng)

Quan hệ Follow giữa các User. Trong hệ thống thật, đây là **hệ thống khác** (đội khác, service khác). POC mô phỏng nó bằng một package in-memory riêng biệt (`socialgraph`) với interface rõ ràng.

Quan hệ context (Context Map):

```text
+----------------------+        truy vấn Followers        +----------------------+
| Social Graph Context |  ◄──────────────────────────────  | Notification Context |
| (upstream, mô phỏng) |                                    | (downstream, core)   |
+----------------------+                                    +----------------------+
```

- Kiểu quan hệ: **Customer/Supplier** (POC: ta kiểm soát cả hai nên chưa cần Anticorruption Layer; nếu sau này tích hợp Social Graph thật có model khác biệt, ACL sẽ đặt tại biên này).
- Notification Context chỉ phụ thuộc một interface: *"cho tôi danh sách follower của author X"*.

---

# 3. Ubiquitous Language (bổ sung so với POC-001)

| Thuật ngữ | Định nghĩa |
|-----------|-----------|
| Post | Bài đăng của một User. Entity, có `id` (UUID) |
| Author | User đăng Post (vai trò, không phải entity riêng) |
| Follower | User theo dõi một Author (vai trò) |
| Follow | Quan hệ "follower theo dõi author" — thuộc Social Graph Context |
| PostPublished | Sự kiện "một Post vừa được tạo" — trigger của fan-out |
| Fan-out | Biến 1 sự kiện thành N Notification cho N người nhận |
| FanoutPolicy | **Domain Service**: quyết định AI nhận notification NÀO từ một Post |
| FanoutExecutor | Cơ chế THỰC THI fan-out (direct/queued) — thuộc Application, không phải domain |
| FanoutJob | Một đơn vị công việc fan-out (post + danh sách người nhận) — runtime object |
| Batch | Nhóm người nhận được worker xử lý trong một lượt |
| Connection Index | Map userId → các Active Connection của user đó (in-process) |
| Online | User có ≥ 1 Active Connection |
| Selective Delivery | Giao đúng tập người nhận (đối lập với Broadcast của POC-001) |
| Delivered / Dropped | Đếm giao thành công (đã ghi ra connection) / bỏ qua vì Offline |

Thuật ngữ POC-001 giữ nguyên hiệu lực (Envelope, NotificationCreated, At-most-once...).

---

# 4. Domain Entities

## 4.1 Post

| Field | Kiểu | Mô tả |
|-------|------|-------|
| id | UUID string | Định danh Post |
| authorId | String | User đăng bài |
| content | String | Nội dung |
| createdAt | Timestamp (UTC) | Thời điểm tạo |

### Invariant (đảm bảo tại factory `NewPost`)

- `authorId` không rỗng.
- `content` không rỗng (sau trim).

### Trách nhiệm

- Là nguồn của sự kiện PostPublished. Post KHÔNG biết gì về follower hay notification.

---

## 4.2 Notification (mở rộng từ POC-001)

| Field | Kiểu | Mô tả |
|-------|------|-------|
| id | UUID string | Định danh Notification |
| **recipientId** | String | **MỚI** — người nhận đích danh |
| postId | UUID string | Post nguồn (phục vụ pull/dedup ở POC-003/005) |
| message | String | Nội dung hiển thị |
| createdAt | Timestamp (UTC) | Thời điểm tạo |

### Invariant (factory `NewNotification`)

- `recipientId` không rỗng — **không còn notification vô chủ**: broadcast thuần của POC-001 được thay bằng per-recipient.
- `message` không rỗng (kế thừa).

### Ghi chú

Vẫn KHÔNG có field `status` — không theo dõi trạng thái giao hàng (POC-005).

---

# 5. Domain Services

## FanoutPolicy — Domain Service đầu tiên của series

POC-001 đã ghi: *"Domain Service thực sự sẽ xuất hiện khi có nghiệp vụ không thuộc về Entity/Value Object nào — ví dụ Fan-out Strategy ở POC-002"*. Chính là đây.

### Vì sao là Domain Service?

Quy tắc *"khi PostPublished, MỖI follower của author nhận MỘT notification riêng"* không thuộc về Post (Post không biết follower), không thuộc về Notification (notification là kết quả). Nó là nghiệp vụ đứng giữa — đúng định nghĩa Domain Service của Evans.

### Hợp đồng

```text
FanoutPolicy.Fanout(post, followers) → []Notification
```

- Input: Post + danh sách follower (lấy từ Social Graph Context).
- Output: một Notification per follower, `recipientId` gán đúng.
- **Thuần túy, không side effect** (Side-Effect-Free Function) — không giao, không đếm, không biết Online/Offline.

### Phân tách quan trọng: Policy (cái gì) ≠ Executor (chạy thế nào)

| | FanoutPolicy | FanoutExecutor |
|--|-------------|----------------|
| Tầng | Domain | Application |
| Trả lời | Ai nhận notification nào? | Chạy đồng bộ hay qua queue+worker? |
| Thay đổi khi | Nghiệp vụ đổi (vd: mute, block) | Yêu cầu tải đổi |

`direct` / `queued` là hai **Executor** — đổi executor KHÔNG đổi nghiệp vụ. Đây là áp dụng Cohesive Mechanisms: tách cơ chế thực thi khỏi domain.

---

# 6. Application Services

- **PostService**: điều phối UC-003/004 — tạo Post (factory) → lấy followers (Social Graph interface) → gọi FanoutPolicy → giao list notification cho FanoutExecutor.
- **FanoutExecutor** (interface, 2 hiện thực):
  - `DirectExecutor`: giao tuần tự ngay trong request.
  - `QueuedExecutor`: enqueue FanoutJob; worker pool xử lý theo batch.

Cả hai cuối cùng đều đẩy từng Notification qua port **Deliverer** (một chiều, at-most-once) — tiến hóa của port Broadcaster POC-001:

```text
Deliverer.Deliver(n Notification)   // giao tới các connection của n.recipientId; Offline → drop
```

---

# 7. Quan hệ giữa các khối

```text
                    (upstream)
             +---------------------+
             | Social Graph        |
             | Followers(authorId) |
             +----------+----------+
                        │
                        ▼
POST /posts → PostService ──► NewPost ──► PostPublished
                        │
                        ▼
             FanoutPolicy.Fanout(post, followers)
                        │            (Domain Service — thuần)
                        ▼
              []Notification (per recipient)
                        │
                        ▼
             FanoutExecutor (direct | queued)     (Application)
                        │
                        ▼
             Deliverer → Connection Index → WebSocket   (Infrastructure)
```

---

# 8. Domain Rules

## Rule 1

Chỉ Follower của Author nhận Notification từ Post của Author đó. Không follow = không nhận (selective delivery).

## Rule 2

Mỗi Follower nhận **một** Notification riêng, `recipientId` của chính mình — dù user có bao nhiêu thiết bị (mọi connection của user nhận cùng notification đó).

## Rule 3

Follower Offline tại thời điểm fan-out: notification bị **drop** (at-most-once, không lưu — POC-005 thay đổi điều này). Drop được đếm, không phải lỗi.

## Rule 4

Thứ tự: một follower nhận notification theo thứ tự post của cùng một author (FIFO per connection). KHÔNG đảm bảo thứ tự giao **giữa các follower** với nhau.

---

# 9. Những gì vẫn chưa xuất hiện (đúng lộ trình)

- Aggregate/Repository: vẫn chưa cần — không có persistence, FanoutJob chỉ là runtime object. Khi POC-005 lưu notification, Notification (theo recipient) sẽ thành Aggregate thật sự.
- Feed, Push/Pull Strategy theo follower count — POC-003.
- Presence, Session, Registry đa node — POC-004.
- Replay Buffer, Sequence ID, Delivery Status — POC-005.

---

# 10. Kết luận

Domain POC-002 = POC-001 + {Post, recipientId, FanoutPolicy} + biên giới Social Graph Context.

Điểm DDD quan trọng nhất của POC này: **tách FanoutPolicy (domain, thuần) khỏi FanoutExecutor (application, cơ chế)** — nhờ đó "direct vs queued" trở thành quyết định cấu hình, không phải quyết định nghiệp vụ.
