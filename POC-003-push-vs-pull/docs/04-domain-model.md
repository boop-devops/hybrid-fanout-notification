# 04 - Domain Model

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

POC-003 mở rộng domain model của POC-002 theo đúng những gì POC-002 đã đánh dấu "thuộc POC-003": quyết định hybrid trong FanoutPolicy, và Post phải được lưu lại để pull.

Nguyên tắc giữ nguyên: domain không phụ thuộc infrastructure; push hay pull chỉ là **thời điểm và kênh thực thi** — nghiệp vụ "follower của author nhận notification về post" không đổi.

---

# 2. Bounded Context

Giữ nguyên hai context của POC-002:

## 2.1 Notification Context (core — của chúng ta)

Thêm trách nhiệm mới: quyết định route, lưu post cho pull, tính notification lúc đọc.

## 2.2 Social Graph Context (upstream — mô phỏng)

Interface mở rộng — Notification Context giờ cần **ba** câu trả lời:

```text
FollowerCount(author) → int        (rẻ — quyết định route, KHÔNG đọc danh sách)
Followers(author)     → []userId   (đắt theo N — CHỈ đường push dùng)
Followees(user)       → []authorId (đường pull dùng — "user follow ai?")
```

Quan hệ Customer/Supplier giữ nguyên (POC-002/04, mục 2). Điểm mới đáng chú ý: **đường pull không bao giờ gọi `Followers`** — với author 10M follower, ngay cả việc *đọc danh sách* đã là thao tác phải tránh (Decision 15).

---

# 3. Ubiquitous Language (bổ sung so với POC-002)

| Thuật ngữ | Định nghĩa |
|-----------|-----------|
| Push-on-Write | Fan-out ngay khi post được tạo — chi phí trả lúc ghi, follower online nhận real-time |
| Pull-on-Read | Chỉ lưu post; notification được tính khi follower hỏi — chi phí trả lúc đọc |
| Route | Kết quả quyết định cho MỘT post: `push` hoặc `pull` |
| RoutePolicy | **Domain Service**: quyết định route từ follower count và ngưỡng |
| Threshold (Ngưỡng) | Số follower từ đó trở lên author được coi là "lớn" → route pull |
| Celebrity | Cách gọi ngắn author có follower count ≥ threshold (không phải entity riêng) |
| Post Store | Nơi lưu post route pull, chờ được đọc — per-author ring buffer |
| Sequence (Seq) | Số toàn cục tăng dần gán cho post khi vào Post Store — cơ sở của cursor |
| Cursor / afterSeq | Vị trí đọc của client: "cho tôi những gì SAU sequence này" — client giữ, server stateless |
| Pull / PullRequest | Một lần client gọi `GET /notifications` |
| Materialize-on-Read | Dựng Notification tại thời điểm đọc (thay vì lúc ghi) — cùng quy tắc message với push |
| Retention | Giới hạn số post giữ lại per author (`POST_STORE_CAP`) — quá thì mất khả năng pull |
| hasMore | Còn item sau trang vừa trả — client pull tiếp với nextCursor |

Thuật ngữ POC-001/002 giữ nguyên hiệu lực (Envelope, Fan-out, FanoutPolicy, FanoutExecutor, Connection Index, Online, Delivered/Dropped...).

---

# 4. Domain Entities

## 4.1 Post (kế thừa POC-002 — thêm vòng đời mới)

Cấu trúc không đổi (`id`, `authorId`, `content`, `createdAt` — invariant tại `NewPost`).

**Thay đổi quan trọng là vòng đời:** POC-002 tạo post rồi thả; POC-003, post route pull được **lưu lại và đọc nhiều lần**. Post trở thành dữ liệu có tuổi thọ — lần đầu trong series.

> Sequence KHÔNG phải field của Post. Nó là số thứ tự **do Post Store gán khi nhận post** (thứ tự lưu, không phải thuộc tính nghiệp vụ của bài đăng). Xem `StoredPost` — mục 6.

## 4.2 Notification (kế thừa POC-002 — không đổi cấu trúc)

`id`, `recipientId`, `postId`, `message`, `createdAt` — invariant tại `NewNotification`. Vẫn không có `status` (POC-005).

**Điểm mới là thời điểm sinh ra:**

| Đường | Notification được tạo khi | recipientId |
|-------|---------------------------|-------------|
| Push | Lúc ghi (fan-out) | từng follower trong danh sách |
| Pull | **Lúc đọc** (materialize-on-read) | user đang pull |

Hai đường dùng **chung một hàm dựng** (`BuildNotification(post, recipient)`) → message giống hệt nhau. Client không phân biệt được notification đến từ đường nào nếu chỉ nhìn nội dung — đúng chủ đích: push/pull là quyết định hạ tầng, không phải nghiệp vụ.

---

# 5. Domain Services

## 5.1 RoutePolicy — Domain Service mới

POC-002/06-architecture mục 8 đã hẹn: *"FanoutPolicy sẽ nhận thêm quyết định hybrid"*. Khi thiết kế chi tiết, quyết định này tách thành service riêng — vì nó trả lời câu hỏi **khác**:

| | RoutePolicy | FanoutPolicy |
|--|------------|--------------|
| Câu hỏi | Post này đi đường NÀO? | AI nhận notification NÀO? |
| Input | follower **count** | Post + danh sách follower |
| Chạy khi | Mọi post | Chỉ route push |

### Hợp đồng

```text
RoutePolicy(threshold).Decide(followerCount) → Route (push | pull)

Rule: followerCount ≥ threshold → pull; ngược lại → push.
```

- Thuần túy, không side effect — unit test không cần hạ tầng.
- Threshold là **tham số nghiệp vụ** (bao nhiêu follower thì được coi là "lớn"), inject từ cấu hình; invariant: threshold ≥ 1.

### Vì sao là Domain Service?

Quy tắc "author lớn thì không fan-out ngay" là **quyết định nghiệp vụ về chi phí và trải nghiệm** (follower của celebrity chấp nhận nhận chậm hơn một chút), không phải chi tiết hạ tầng. Nó không thuộc Post (post không biết follower count), không thuộc Notification. Đứng giữa — đúng chỗ của Domain Service, ngang hàng FanoutPolicy.

## 5.2 FanoutPolicy (kế thừa) + BuildNotification

`FanoutPolicy.Fanout(post, followers)` giữ nguyên hợp đồng POC-002. Refactor bên trong: quy tắc dựng MỘT notification từ (post, recipient) được tách thành hàm thuần `BuildNotification(post, recipientId)` — FanoutPolicy lặp qua followers gọi nó; **đường pull gọi thẳng nó** cho từng post khi materialize-on-read.

```text
                      BuildNotification(post, recipient)     ← nghiệp vụ chung
                     ↗                                  ↖
   FanoutPolicy.Fanout (đường push, lúc ghi)      PullService (đường pull, lúc đọc)
```

Đây là điểm DDD trung tâm của POC-003: **một quy tắc nghiệp vụ, hai thời điểm thực thi**.

---

# 6. Application Services & Ports

## 6.1 PostService (mở rộng)

Điều phối UC-003: tạo Post → hỏi `FollowerCount` → `RoutePolicy.Decide` →

- route push: `Followers(author)` → `FanoutExecutor.Execute(post, followers)` (nguyên POC-002);
- route pull: `PostStore.Append(post)` — xong.

## 6.2 PullService (mới)

Điều phối UC-006: `Followees(user)` → `PostStore.ListAfter(followees, afterSeq, limit)` → materialize từng post bằng `BuildNotification(post, user)` → trả items + nextCursor + hasMore.

## 6.3 Ports (application định nghĩa, infrastructure hiện thực)

```text
FollowerSource:  Followers(author), FollowerCount(author)     ← socialgraph
FolloweeSource:  Followees(user)                               ← socialgraph
PostStore:       Append(post) → StoredPost
                 ListAfter(authors, afterSeq, limit) → ([]StoredPost, hasMore)
                 LatestSeq(), Len()                            ← poststore (infra)
Deliverer:       Deliver(n)                                    ← Hub (kế thừa)
```

**StoredPost** = `{seq, post}` — kiểu dữ liệu của port PostStore (application layer), không phải domain entity: seq là chi tiết của việc lưu-và-đọc-lại, chưa phải khái niệm nghiệp vụ. POC-005 sẽ nâng cấp nó thành Sequence ID thực thụ per-recipient khi làm replay — lúc đó mới xem xét đưa vào domain.

> Post Store là **mầm Repository đầu tiên** của series: lần đầu một domain object được lưu và truy vấn lại. POC-002/04 mục 9 đã ghi "Repository chưa cần"; POC-003 cần một nửa (lưu + đọc theo seq); POC-005 sẽ cần đầy đủ.

---

# 7. Quan hệ giữa các khối

```text
                         (upstream)  Social Graph
              FollowerCount ┆ Followers ┆ Followees
                        │        │           │
   ĐƯỜNG GHI            │        │           │           ĐƯỜNG ĐỌC
                        ▼        │           │
POST /posts → PostService        │           ▼
        │           │            │      PullService ◄── GET /notifications?userId=&afterSeq=
        ▼           ▼            │           │                      (client giữ cursor)
     NewPost   RoutePolicy       │           │
        │      (Domain Svc)      │           │
        │       ┌───┴───┐        │           │
        │     push     pull      │           │
        │       │        │       │           │
        │       ▼        ▼       │           │
        │  FanoutPolicy  PostStore.Append    │
        │  .Fanout ◄─────┘  (seq++)          │
        │       │        │                   ▼
        │       │        └────────► PostStore.ListAfter(followees, afterSeq)
        │       ▼                            │
        │  FanoutExecutor                    ▼
        │  (direct|queued)          BuildNotification(post, user)   ← materialize-on-read
        │       │                            │
        ▼       ▼                            ▼
      Deliverer → WS → follower online     items + nextCursor + hasMore → client
```

`BuildNotification` xuất hiện ở cả hai nhánh — cùng nghiệp vụ.

---

# 8. Domain Rules

## Rule 1 (kế thừa POC-002)

Chỉ Follower của Author nhận Notification từ Post của Author đó — **trên cả hai đường**: push (selective delivery) và pull (selective-on-read: chỉ post của followee xuất hiện trong kết quả pull).

## Rule 2 (kế thừa POC-002)

Mỗi Follower nhận notification với `recipientId` của chính mình — đường pull: `recipientId` = user đang pull.

## Rule 3 — Route theo ngưỡng

`followerCount ≥ threshold` → pull; ngược lại → push. Quyết định theo **từng post** tại thời điểm đăng (author có thể đổi hạng giữa hai post nếu follower count thay đổi qua seed).

## Rule 4 — Một post, một đường

Post đi đúng MỘT route: route push không được lưu vào Post Store (pull không thấy); route pull không tạo notification lúc ghi (WS không giao). Không double-delivery giữa hai đường.

Hệ quả được chấp nhận: follower **offline** lỡ post route push là mất (at-most-once, như POC-002) — pull không cứu được vì post đó không được lưu. POC-005 (persistence + replay) mới xóa khoảng trống này. Ghi rõ để không ai lầm tưởng pull API là replay API.

## Rule 5 — Thứ tự và không trùng trên đường pull

Kết quả pull sắp theo seq tăng dần; hai lần pull với `afterSeq = nextCursor` của lần trước không bao giờ trả lại item cũ. Trong giới hạn retention (Rule 6), không bỏ sót post của followee.

## Rule 6 — Retention

Post Store chỉ giữ `POST_STORE_CAP` post gần nhất per author. Post bị đẩy ra khỏi ring buffer là không pull được nữa — giới hạn công khai của POC (POC-005 làm replay buffer đúng nghĩa).

---

# 9. Những gì vẫn chưa xuất hiện (đúng lộ trình)

- Repository đầy đủ + persistence bền vững: Post Store là in-memory, mất khi restart — POC-005.
- Delivery Status, ACK, exactly-once — POC-005.
- Presence, Session, Registry đa node — POC-004.
- Ngưỡng động (theo tải, theo giờ, theo user) — POC-007.
- Feed ranking / merge nhiều loại event — ngoài series.

---

# 10. Kết luận

Domain POC-003 = POC-002 + {RoutePolicy, Route, StoredPost/Sequence, PullService, BuildNotification tách chung}.

Hai điểm DDD quan trọng nhất:

1. **RoutePolicy là Domain Service** — "push hay pull" trước hết là quyết định nghiệp vụ theo ngưỡng, sau đó mới là chuyện hạ tầng thực thi.
2. **Một quy tắc, hai thời điểm**: `BuildNotification` dùng chung cho fan-out lúc ghi và materialize lúc đọc — bảo đảm push/pull trong suốt với người nhận.
