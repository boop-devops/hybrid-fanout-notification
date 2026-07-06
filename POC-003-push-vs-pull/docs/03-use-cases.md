# 03 - Use Cases

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

POC-003 chứng minh:

> Hệ thống tự chọn — theo ngưỡng follower count — giữa **fan-out ngay lúc ghi** (push, real-time) và **tính lúc đọc** (pull, chịu tải), sao cho post của celebrity không tạo bão fan-out mà follower vẫn nhận được notification khi mở app.

Ngoài phạm vi: replay per-recipient/ACK (POC-005), multi-node (POC-004), backpressure (POC-006).

---

# 2. Actors

## 2.1 Author

User đăng Post. POC-003 phân biệt theo follower count: author thường (dưới ngưỡng) và celebrity (từ ngưỡng trở lên) — **cùng một API**, hệ thống tự quyết.

## 2.2 Follower

User theo dõi Author. Nhận notification qua hai kênh: WebSocket (route push) hoặc pull API (route pull).

## 2.3 Notification Producer

Hệ thống bên ngoài gọi REST (curl, demo form) — seed graph, đăng post thay Author.

## 2.4 Client Application (secondary actor)

Web client: giữ WebSocket + **giữ cursor pull** và chủ động gọi `GET /notifications`.

---

# 3. Danh sách Use Cases

| ID | Use Case | Actor |
|----|----------|-------|
| UC-001 | Kết nối WebSocket kèm định danh | Follower |
| UC-002 | Seed Follow graph | Notification Producer |
| UC-003 | Đăng Post — quyết định route | Author (qua Producer) |
| UC-004 | Fan-out Push-on-Write | Hệ thống (trigger: PostPublished, route push) |
| UC-005 | Lưu Post cho Pull-on-Read | Hệ thống (trigger: PostPublished, route pull) |
| UC-006 | Pull Notification | Follower (qua Client Application) |
| UC-007 | Nhận Notification real-time | Follower |
| UC-008 | Xem Stats | Notification Producer |

UC-001, UC-004, UC-007 kế thừa nguyên vẹn từ POC-002 (UC-001/004/005 cũ) — dưới đây chỉ ghi phần khác biệt.

---

# UC-001 - Kết nối WebSocket kèm định danh

Kế thừa POC-002/UC-001 không thay đổi: `GET /ws?userId=`, thiếu userId → 400, multi-device.

## Ghi chú POC-003

Kết nối WebSocket chỉ phục vụ đường **push**. Đường pull không cần WebSocket — client offline hoàn toàn vẫn pull được khi quay lại (bằng HTTP).

---

# UC-002 - Seed Follow graph

Kế thừa POC-002/UC-002: `POST /admin/seed` với `authorId`, `followers` (sinh giả), `followerIds` (cụ thể).

## Khác biệt POC-003

Social Graph giờ duy trì **cả hai chiều**:

- `Followers(author)` — đường push cần (ai nhận).
- `Followees(user)` — đường pull cần (user đang follow ai để biết đọc post của ai).
- `FollowerCount(author)` — quyết định route cần (chỉ đếm, không đọc danh sách).

## Postconditions

- Seed `{authorId: "celeb-01", followers: 100000, followerIds: ["b"]}` ⇒ `Followees("b")` chứa `celeb-01`; `FollowerCount("celeb-01") = 100001`.

---

# UC-003 - Đăng Post — quyết định route

## Primary Actor

Author (qua Notification Producer)

## Preconditions

- Không bắt buộc có follower (fan-out rỗng/lưu post không ai đọc: hợp lệ).

## Trigger

```
POST /posts
```

## Main Flow

1. Producer gửi `authorId`, `content`.
2. Server tạo Post (invariant như POC-002).
3. Server hỏi Social Graph **follower count** của author (KHÔNG đọc danh sách).
4. **RoutePolicy** (Domain Service) so count với ngưỡng → `push` hoặc `pull`.
5. Route push → UC-004. Route pull → UC-005.
6. Server trả **202 Accepted** kèm post, follower count và **route đã chọn**.

## Postconditions

- Route push: fan-out đã bắt đầu (như POC-002).
- Route pull: post đã nằm trong Post Store kèm sequence.

## Ghi chú semantics

202 giữ nguyên nghĩa "đã nhận, xử lý theo route" — với pull, "xử lý" hoàn tất ngay (lưu xong), nhưng follower chỉ **thấy** khi pull.

---

# UC-004 - Fan-out Push-on-Write (route push)

Kế thừa nguyên vẹn POC-002/UC-004: FanoutPolicy → executor (direct/queued) → giao follower online, offline `dropped++`.

## Ghi chú POC-003

Chỉ được kích hoạt khi RoutePolicy chọn `push`. Mọi hành vi, cấu hình (`FANOUT_STRATEGY`, `WORKER_COUNT`, `QUEUE_SIZE`, `BATCH_SIZE`) giữ nguyên.

---

# UC-005 - Lưu Post cho Pull-on-Read (route pull)

## Primary Actor

Hệ thống (tự động — trigger: PostPublished với route `pull`)

## Main Flow

1. Post Store gán **sequence** toàn cục kế tiếp cho post.
2. Post được ghi vào buffer của author (ring buffer, giới hạn `POST_STORE_CAP`).
3. Không notification nào được tạo; không follower list nào được đọc.
4. Stats: `postsPull++`, `storedPosts`, `latestSeq` cập nhật.

## Exception Flow

- Buffer của author đầy → post **cũ nhất** của author đó bị đẩy ra (mất khả năng pull post đó — retention, FR-010).

## Postconditions

- Mọi follower của author có thể **pull** thấy post này (UC-006) — kể cả người đang offline lúc đăng (khác đường push!).

---

# UC-006 - Pull Notification

## Primary Actor

Follower (qua Client Application)

## Preconditions

- Không cần WebSocket. Không cần online lúc post được đăng.

## Trigger

Client mở app / bấm refresh / polling định kỳ:

```
GET /notifications?userId=b&afterSeq=<cursor>&limit=50
```

## Main Flow

1. Server lấy danh sách **followee** của user từ Social Graph.
2. Post Store trả các post của những followee đó có `seq > afterSeq`, sắp theo seq tăng dần, tối đa `limit`.
3. Với TỪNG post: dựng Notification **tại thời điểm đọc** (`recipientId` = user đang pull; message cùng quy tắc với đường push).
4. Trả về items (`seq` + notification), `nextCursor` = seq cuối, `hasMore`.
5. Client lưu `nextCursor` cho lần pull sau.

## Exception Flow

- Thiếu `userId` → 400 `USERID_REQUIRED`.
- `afterSeq` không phải số ≥ 0 → 400 `INVALID_AFTER_SEQ`.
- `limit` không phải số ≥ 1 → 400 `INVALID_LIMIT` (vượt `PULL_LIMIT_MAX` → cắt xuống max, không lỗi).
- User không follow ai / không có post mới → items rỗng, `hasMore: false`, `nextCursor` = `afterSeq` (hợp lệ, không phải lỗi).

## Postconditions

- Client có notification của celebrity — không tốn một lần fan-out nào phía server lúc ghi.
- Server KHÔNG ghi nhớ cursor của client (stateless — FR-008).

---

# UC-007 - Nhận Notification real-time

Kế thừa POC-002/UC-005: Envelope `{type: "notification", data}` qua WebSocket, chỉ đến từ post route **push**.

---

# UC-008 - Xem Stats

## Primary Actor

Notification Producer

## Trigger

```
GET /stats
```

## Main Flow

1. Server trả JSON: các counter POC-002 + `postsPush`, `postsPull`, `pullRequests`, `pullDelivered`, `storedPosts`, `latestSeq`, `threshold`.
2. So sánh `delivered` (công việc đường push) với `pullDelivered` (công việc đường pull) là số liệu trung tâm của 10-poc-validation.

---

# 4. Happy Path tổng hợp

```text
B, C mở WS (?userId=B, ?userId=C)          [B, C follow cả alice lẫn celeb-01]

↓

Seed: alice ← [B, C]  (2 follower — dưới ngưỡng)
Seed: celeb-01 ← [B, C] + 100.000 follower giả  (trên ngưỡng)

↓

POST /posts {authorId: alice}     → 202, route: "push"
   → B, C nhận NGAY qua WebSocket (real-time)

↓

POST /posts {authorId: celeb-01}  → 202, route: "pull"
   → KHÔNG có gì qua WebSocket; post nằm trong Post Store (seq=1)

↓

B: GET /notifications?userId=B&afterSeq=0
   → 1 item {seq: 1, notification của celeb-01}, nextCursor: 1

↓

B: GET /notifications?userId=B&afterSeq=1
   → rỗng (không trùng)

↓

D (không follow ai): GET /notifications?userId=D&afterSeq=0
   → rỗng (selective-on-read)
```

---

# 5. Kết luận

8 Use Case của POC-003 xoay quanh một mục tiêu:

> **Cùng một hành động đăng bài, hệ thống tự chọn trả chi phí lúc ghi (push, real-time) hay lúc đọc (pull, chịu tải) — follower nào cũng nhận được notification, theo cách hệ thống chịu đựng được.**

Tài liệu tiếp theo: **04-domain-model.md**
