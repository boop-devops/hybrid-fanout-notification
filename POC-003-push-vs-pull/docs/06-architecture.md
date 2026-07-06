# 06 - Architecture

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Kế thừa:** Decision 1–8 (POC-001) + Decision 9–13 (POC-002) vẫn hiệu lực: Monolith một tiến trình, WebSocket + gorilla, không DB, không Broker, queue in-process cho strategy queued, Policy ≠ Executor, `?userId=` chưa xác thực, 202 cho /posts, batch trong QueuedExecutor.

---

# 1. Mục tiêu kiến trúc

- Thêm nhánh pull mà **không chạm** đường push: mọi thành phần POC-002 (Hub, executor, policy) giữ nguyên vai trò và hành vi.
- Quyết định route là **một điểm duy nhất** (RoutePolicy) đứng trước mọi chi phí O(N).
- Đường đọc (pull) và đường ghi (push) chia sẻ **cùng domain rule** dựng notification.
- Đo được: push vs pull so sánh bằng `/stats` + benchmark cùng phương pháp POC-002.

---

# 2. Kiến trúc tổng thể

```text
                 HTTP                                        WebSocket (?userId=)
                  │                                                  │
                  ▼                                                  ▼
      +------------------------+                        +------------------------+
      |  REST API              |                        |  WebSocket Server      |
      |  /posts /admin/seed    |                        |  + Connection Index    |
      |  /notifications /stats |                        |  (userId → conns)      |
      +-----+------------+-----+                        +-----------▲------------+
            │            │                                          │ Deliver(n)
   ĐƯỜNG GHI│            │ĐƯỜNG ĐỌC                                 │
            ▼            ▼                                          │
  +---------------+  +---------------+     Followees()   +----------+---------+
  | PostService   |  | PullService   | ────────────────► | Social Graph Store |
  | (Application) |  | (Application) |                   | (in-memory)        |
  +-------+-------+  +-------+-------+                   +----------▲---------+
          │                  │                                      │
          │ FollowerCount()  │                                      │
          ├─────────────────►│◄── biên giới context ────────────────┘
          ▼                  │
   RoutePolicy (domain)      │
    ┌─────┴─────┐            │
  push        pull           │
    │           │            │
    ▼           ▼            ▼
 FanoutExecutor  ──►  +----------------+
 (direct|queued)      |  Post Store    | ◄── ListAfter(followees, afterSeq)
    │      Append(post)| (ring + seq)  |
    ▼                 +----------------+
 Connection Index → WS → follower online        items → BuildNotification → client
```

Vẫn **một tiến trình**, một container. Hai "đường" chỉ là hai luồng xử lý trong cùng process.

---

# 3. Thành phần mới / thay đổi

## 3.1 RoutePolicy (Domain)

- Hàm thuần: `Decide(followerCount) → push | pull`; threshold inject từ config (invariant ≥ 1).
- Đứng TRƯỚC việc đọc follower list — PostService chỉ gọi `Followers()` sau khi route = push.

## 3.2 Post Store (Infrastructure mới)

- Package `internal/infrastructure/poststore` — hiện thực port `application.PostStore`.
- Cấu trúc: `map[authorId] → ring buffer []StoredPost` (cap `POST_STORE_CAP`); sequence toàn cục `int64` tăng dần gán khi `Append`.
- `ListAfter(authors, afterSeq, limit)`: gom post `seq > afterSeq` của các author, merge, sort theo seq tăng, cắt `limit`, trả thêm `hasMore`. RWMutex — ghi khi post, đọc khi pull (đọc nhiều hơn ghi, giống socialgraph).
- **Chỉ nhận post route pull** (Rule 4) — không phải kho lưu mọi post.

## 3.3 Social Graph Store (mở rộng)

- Thêm index ngược `followees: map[userId]set[authorId]` — cập nhật cùng lúc với chiều xuôi khi seed/Add.
- Thêm `FollowerCount(author)` (O(1) — `len(set)`) và `Followees(user)`.
- Trade-off: bộ nhớ gấp ~2 lần cho graph (08-data-model mục 5) — chấp nhận để pull không phải quét toàn bộ graph.

## 3.4 PullService (Application mới)

- `Pull(userId, afterSeq, limit)` → Followees → PostStore.ListAfter → materialize từng post bằng `domain.BuildNotification(post, userId)` → `PullResult{items, nextCursor, hasMore}`.
- Không side effect lên store; chỉ tăng counter (`pullRequests`, `pullDelivered`).

## 3.5 PostService (thay đổi)

- Thêm bước FollowerCount + Decide; trả thêm `route` cho API.
- Nhánh push giữ nguyên POC-002 từng dòng semantics (executor, stats).

## 3.6 Stats (mở rộng)

- Thêm counter: `postsPush`, `postsPull`, `pullRequests`, `pullDelivered`; gauge từ store: `storedPosts`, `latestSeq`; expose `threshold` để đọc /stats hiểu được route.

---

# 4. Quyết định kiến trúc (tiếp nối Decision 1–13)

## Decision 14

### Hybrid theo ngưỡng follower count — RoutePolicy là Domain Service

Một điểm quyết định duy nhất, thuần túy, đứng trước mọi chi phí O(N). Threshold là tham số nghiệp vụ qua env `FANOUT_THRESHOLD` (mặc định 1000 — placeholder có căn cứ: POC-002 kỳ vọng direct sụp quanh nghìn follower; giá trị thật phải rút từ benchmark POC-002/003 trên máy đo, xem 10-poc-validation mục 5). Đổi ngưỡng = đổi cấu hình, không đổi code.

**Alternative bị loại:** route theo danh sách "celebrity" cấu hình tay — cứng, không tự thích nghi khi follower tăng; đếm follower đã có sẵn O(1) trong graph.

---

## Decision 15

### Đường pull không bao giờ đọc follower list

`RoutePolicy` chỉ cần **count** (O(1)); route pull dừng ở `Append(post)`. Với author 10M follower, chỉ riêng `Followers()` đã là bulk-read phải tránh. Đây là hiện thực hóa "scale theo usage pattern": chi phí đường pull = số post lưu (O(1)/post) + số lần đọc thật.

Hệ quả kiến trúc: interface Social Graph tách `FollowerCount` khỏi `Followers` — biên giới context giờ phản ánh chi phí thật của từng câu hỏi.

---

## Decision 16

### Post Store: per-author ring buffer + sequence toàn cục, CHỈ lưu post route pull

- **Chỉ post route pull**: Post Store tồn tại để phục vụ pull-on-read, không phải persistence tổng quát (POC-005). Lưu tất cả post sẽ biến pull API thành replay API nửa vời và làm nhòe ranh giới POC.
- **Sequence toàn cục** (không per-author): client giữ MỘT cursor cho mọi followee — pull một lần lấy được post mới của tất cả celebrity đang follow, sort ổn định, không cần vector cursor. Đây là mầm của Sequence ID (POC-005).
- **Ring buffer per author** (`POST_STORE_CAP` = 100): chặn memory không giới hạn; celebrity đăng nhiều chỉ giữ 100 post gần nhất — đủ cho "notification khi mở app". Retention là giới hạn công khai (Rule 6).

---

## Decision 17

### `GET /notifications` (đổi tên từ `/feed` dự kiến) — cursor client giữ, server stateless

POC-002/07 mục 9 dự kiến `GET /feed`. Đổi thành **`GET /notifications`** vì: (a) thứ trả về là Notification đúng schema push — không phải Post feed; (b) đối xứng tự nhiên với `POST /notifications` baseline; (c) POC-005 dự kiến `GET /notifications?since=` — cùng một endpoint tiến hóa, không thêm route mới.

Server không lưu cursor per-user: client gửi `afterSeq` mỗi lần. Giữ server stateless ở đường đọc (không thêm state ngoài Post Store) — theo dõi per-recipient là đúng phạm vi POC-005. Trade-off chấp nhận: client mất cursor thì pull lại từ 0 và thấy lại notification cũ (client dedup bằng `postId` nếu cần).

---

## Decision 18

### Không push "hint" khi có post route pull — client chủ động pull

Khi celebrity đăng bài, server **không** gửi tín hiệu gì qua WS (kể cả ping "có gì mới"). Client pull khi mở app / bấm refresh / polling.

**Vì sao:** hint = một dạng fan-out tí hon — vẫn O(N follower online) mỗi post, vẫn cần tra Connection Index cho N user → tái nhập chính bài toán đang tránh, làm mờ ranh giới push/pull mà POC này phải đo tách bạch. Hint (hoặc digest theo lô) là tối ưu hợp lệ khi có Broker — ghi nhận cho POC-007.

**Trade-off chấp nhận:** độ trễ đường pull = khoảng cách giữa hai lần pull của client (benchmark đo GET latency, không đo polling interval — interval là quyết định của client).

---

# 5. Cấu hình (env — kế thừa externalized configuration)

| Biến | Mặc định | Ý nghĩa |
|------|----------|---------|
| PORT | 8080 | REST + WebSocket |
| FANOUT_STRATEGY | queued | Executor đường push: `direct` hoặc `queued` (kế thừa) |
| WORKER_COUNT | 4 | Số worker (queued — kế thừa) |
| QUEUE_SIZE | 1024 | Sức chứa queue (kế thừa) |
| BATCH_SIZE | 500 | Follower mỗi batch (kế thừa) |
| **FANOUT_THRESHOLD** | **1000** | **Follower count từ đây trở lên → route pull (Decision 14)** |
| **POST_STORE_CAP** | **100** | **Số post giữ lại per author trong Post Store (Decision 16)** |
| **PULL_LIMIT_DEFAULT** | **50** | **`limit` mặc định của GET /notifications** |
| **PULL_LIMIT_MAX** | **200** | **Trần `limit` (vượt → cắt xuống)** |
| CLIENT_DIR | client | Thư mục client demo |

docker-compose.yml expose các biến này — đổi ngưỡng/route không cần rebuild.

---

# 6. Luồng xử lý chính

```text
ĐƯỜNG GHI:
POST /posts
   ↓
PostService: NewPost → PostPublished
   ↓
SocialGraph.FollowerCount(author)          ← O(1), biên giới context
   ↓
RoutePolicy.Decide(count)                  ← domain, trước mọi chi phí O(N)
   ├─ push: Followers(author) → FanoutExecutor (direct|queued) → Deliver × N   [POC-002]
   └─ pull: PostStore.Append(post) → seq++                                     [O(1), hết]

ĐƯỜNG ĐỌC:
GET /notifications?userId=&afterSeq=&limit=
   ↓
PullService: Followees(user) → PostStore.ListAfter(followees, afterSeq, limit)
   ↓
BuildNotification(post, user) × mỗi item   ← materialize-on-read, cùng rule với push
   ↓
{items, nextCursor, hasMore} → client giữ cursor
```

---

# 7. Giới hạn kiến trúc (chấp nhận có chủ đích)

- Restart mất tất cả: graph, queue, stats, **Post Store** (không persistence — POC-005).
- Post route push không pull lại được; follower offline vẫn mất post đó (Rule 4 — POC-005 lấp).
- Retention `POST_STORE_CAP`: cursor quá cũ không thấy post đã bị đẩy khỏi ring (không báo lỗi, chỉ thiếu — replay đúng nghĩa ở POC-005).
- Pull nhiều client cùng lúc = nhiều lần tính lặp trên cùng post (không cache kết quả materialize) — chấp nhận ở quy mô POC; cache/feed materialized là tối ưu của hệ feed thật.
- Một node duy nhất (POC-004); không rate-limit đường pull (POC-006 — backpressure giờ có thêm mặt trận mới: bão pull).
- Threshold tĩnh toàn cục — không theo tải/giờ/loại user (POC-007).

---

# 8. Kiến trúc sẽ thay đổi thế nào ở POC-004

Đường push hiện dừng ở Connection Index trong MỘT tiến trình. POC-004 mở rộng ra nhiều WebSocket Server: Connection Registry chia sẻ, presence, routing message tới đúng node — RoutePolicy và Post Store của POC-003 giữ nguyên, chỉ tầng giao (Deliverer) phải học cách tìm đúng node.
