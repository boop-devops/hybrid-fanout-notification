# 08 - Data Model

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Tổng quan

Toàn bộ dữ liệu vẫn **in-memory**. Cái mới so với POC-002: lần đầu tiên có dữ liệu **sống lâu hơn request** và được đọc lại nhiều lần — Post Store.

| Data | Chủ sở hữu | Cấu trúc | Mới/đổi |
|------|-----------|----------|---------|
| Follow graph (2 chiều) | Social Graph Store | `followers: map[author]set[user]` + `followees: map[user]set[author]` | **đổi** |
| Connection Index | Hub | `map[userId]set[*Client]` | kế thừa |
| Post (route push) | PostService | tạo rồi thả (không lưu) | kế thừa |
| **Post (route pull)** | **Post Store** | **`map[author]ring[]StoredPost` + seq toàn cục** | **MỚI** |
| Notification (push) | FanoutPolicy tạo | sống trong pipeline giao, rồi hủy | kế thừa |
| **Notification (pull)** | **PullService tạo** | **materialize lúc đọc, trả về rồi hủy — không lưu** | **MỚI** |
| FanoutJob + Queue | QueuedExecutor | `chan FanoutJob` (bounded) | kế thừa |
| Cursor (afterSeq) | **CLIENT** | client giữ; server không lưu | **MỚI** |
| Stats | Stats collector | atomic counters | mở rộng |

Không thành phần nào đọc trực tiếp dữ liệu của thành phần khác — chỉ qua interface (kế thừa).

---

# 2. Runtime Data Objects

## 2.1 Post (Domain — kế thừa cấu trúc)

Không đổi field. Lifecycle giờ **rẽ nhánh theo route**:

```text
route push:  Created → PostPublished → fan-out → Destroyed          (POC-002)
route pull:  Created → PostPublished → Append(Post Store) → được đọc 0..n lần
             → bị đẩy khỏi ring (retention) HOẶC mất khi restart
```

## 2.2 StoredPost (Application port type — KHÔNG phải domain entity)

| Field | Type | Mô tả |
|-------|------|-------|
| seq | int64 | Sequence toàn cục, gán khi Append, tăng dần, không tái sử dụng |
| post | Post | Post nguồn (nguyên vẹn) |

Seq là chi tiết của việc "lưu-và-đọc-lại-theo-thứ-tự", chưa phải khái niệm nghiệp vụ — vì vậy nằm ở application layer (04-domain-model mục 6.3). POC-005 nâng cấp thành Sequence ID per-recipient.

## 2.3 Notification (Domain — kế thừa cấu trúc)

Không đổi field. Hai thời điểm sinh:

| | Push | Pull |
|--|------|------|
| Sinh lúc | fan-out (ghi) | materialize (đọc) |
| Số bản | N follower | số item thực trả về |
| createdAt | thời điểm fan-out | thời điểm pull |
| Lưu? | Không | **Không** — tính lại mỗi lần pull |

> Pull KHÔNG lưu notification: hai client pull cùng post sẽ nhận hai Notification có `id` khác nhau nhưng `postId` giống nhau. Dedup (nếu cần) dựa trên `postId`. Đây là hệ quả trực tiếp của materialize-on-read — ghi rõ để không hiểu nhầm `id` là ổn định qua các lần pull.

## 2.4 FanoutJob (kế thừa POC-002 — chỉ route push tạo)

Không đổi.

---

# 3. Post Store

```text
Post Store (RWMutex; ghi khi post route pull, đọc khi pull)

seq (int64, toàn cục):  ...5, 6, 7 →

byAuthor:
  "celeb-01" → ring cap=POST_STORE_CAP: [ {5, post}, {7, post} ]   (seq tăng dần trong ring)
  "celeb-02" → [ {6, post} ]
```

- `Append(post)`: seq++ → đẩy vào ring của author; ring đầy → **bỏ phần tử cũ nhất** (retention, Rule 6).
- `ListAfter(authors, afterSeq, limit)`: với từng author, lấy các phần tử `seq > afterSeq` (ring đã theo thứ tự seq — cắt bằng binary search hoặc quét, cap nhỏ); merge các author; sort theo seq tăng; cắt `limit`; `hasMore` = còn dư sau khi cắt.
- `LatestSeq()`, `Len()` (tổng post đang giữ) — phục vụ /stats.

Độ phức tạp một lần pull: O(F × C) worst case (F = số followee, C = cap) trước khi cắt limit — với F ≤ 20, C = 100: tối đa 2.000 phần tử quét/merge — thoải mái cho POC (NFR-003).

---

# 4. Social Graph — hai chiều

```text
followers: "celeb-01" → { b, c, f-000001, ... }     (POC-002 — đường push + count)
followees: "b" → { alice, celeb-01 }                 (MỚI — đường pull)
```

- `Add`/`SeedGenerated` cập nhật **cả hai map trong cùng lock** — hai chiều không bao giờ lệch nhau.
- `FollowerCount(author)` = `len(followers[author])` — O(1), không copy (Decision 15).
- `Followees(user)` trả copy (an toàn cho caller — kế thừa cách làm `Followers`).

---

# 5. Ước lượng bộ nhớ (quy mô NFR-005: 100.000 followers)

| Dữ liệu | Ước lượng |
|---------|-----------|
| Follow graph chiều xuôi 100k follower (kế thừa POC-002) | ~2.4 MB |
| **Chiều ngược thêm 100k entry `f-xxxxx → {author}`** | **~4–5 MB (map overhead trội hơn data)** |
| Post Store: 1 celebrity × cap 100 post × ~300 B | ~30 KB — không đáng kể |
| Pull response 50 item × ~300 B | ~15 KB/request, sống ngắn |
| Queue + send buffer (kế thừa POC-002) | ~13 MB worst case |

Kết luận: chiều ngược của graph là khoản tốn thêm đáng kể nhất (~2×) — chấp nhận (Decision trong 06 mục 3.3). Post Store gần như miễn phí so với chi phí push: **100k notification push ~ 25–30 MB envelope tạm thời + 100k lần ghi WS; 1 post pull = ~300 bytes lưu một lần**. Chênh lệch này chính là điều benchmark phải cho thấy.

Ngoại suy 10M follower: graph 2 chiều ~500 MB (giới hạn đã ghi ở POC-002 — cần Social Graph service thật, POC-007); Post Store **không đổi** (~30 KB) — bằng chứng số học cho "pull scale theo usage".

---

# 6. Stats counters

Kế thừa POC-002 (delivered, dropped, queueDepth, jobsDone, postsTotal, activeConnections) + mới:

| Counter | Kiểu | Tăng/cập nhật khi |
|---------|------|-------------------|
| postsPush | atomic counter | RoutePolicy chọn push |
| postsPull | atomic counter | RoutePolicy chọn pull |
| pullRequests | atomic counter | GET /notifications hợp lệ (kể cả kết quả rỗng) |
| pullDelivered | atomic counter | mỗi notification materialize và trả về trong response pull |
| storedPosts | gauge (từ store) | `PostStore.Len()` — sau retention |
| latestSeq | gauge (từ store) | `PostStore.LatestSeq()` |

Ngữ nghĩa so sánh: `delivered` = công việc đường push (theo lần ghi connection); `pullDelivered` = công việc đường pull (theo item trả về). Cùng đơn vị "notification đến tay client" → so được tổng chi phí hai mô hình trên cùng kịch bản (10-poc-validation mục 4.3).

---

# 7. Data Validation (domain invariant + API)

| Object | Rule |
|--------|------|
| Post | authorId, content không rỗng (kế thừa) |
| Notification | recipientId, message không rỗng (kế thừa) |
| RoutePolicy | threshold ≥ 1 (config fallback về mặc định nếu vi phạm) |
| Pull params | userId không rỗng; afterSeq ≥ 0; limit ≥ 1 (vượt max → cắt) |
| Seed | followers ≥ 0 (kế thừa) |

---

# 8. Data Limitations

- Restart mất tất cả — gồm cả Post Store: celebrity post biến mất, cursor client trỏ vào khoảng trống (pull trả rỗng, không lỗi). POC-005 giải quyết.
- Retention: cursor cũ hơn ring không phát hiện được "gap" — thiếu âm thầm (ghi nhận, POC-005).
- Post route push không đọc lại được (Rule 4) — pull API không phải replay API.
- Notification pull không có id ổn định giữa các lần pull (mục 2.3) — dedup theo postId.
- Sequence toàn cục là điểm tranh chấp (atomic) — một node thì không sao; đa node (POC-004+) sẽ phải xem lại cách phát seq.

---

# 9. Data Evolution (POC-004/005 preview)

- POC-004: Connection Registry chia sẻ (userId → node) — dữ liệu presence đầu tiên ngoài tiến trình.
- POC-005: Notification per-recipient được **lưu** (inbox), Sequence ID per-recipient, delivery status, replay buffer — Post Store của POC-003 là bản nháp per-author của ý tưởng đó.
