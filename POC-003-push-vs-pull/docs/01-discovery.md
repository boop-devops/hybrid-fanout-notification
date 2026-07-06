# 01. Discovery

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft
>
> **Kế thừa:** Discovery cấp dự án nằm ở POC-001/docs/01-discovery.md; bài toán fan-out ở POC-002/docs/01-discovery.md. Tài liệu này chỉ phân tích riêng bài toán **Push hay Pull**.

---

# 1. Bối cảnh sau POC-002

POC-002 đã chứng minh: selective fan-out hoạt động, và strategy `queued` giữ được API latency phẳng dù author có 100.000 follower.

Nhưng POC-002 cũng phơi bày một sự thật quan trọng (11-retrospective, mục 4.3):

> **Queued không giảm tổng khối lượng công việc — chỉ trả chậm.** 10 triệu follower vẫn là 10 triệu notification phải tạo và giao. Backlog trong queue = độ trễ giao tăng vô hạn khi producer nhanh hơn worker.

Và một quan sát thứ hai (11-retrospective, mục 4.4):

> **Online << Followers.** Phần lớn công sức fan-out bị vứt đi (`dropped`) vì recipient offline. Đẩy notification cho người không có mặt là lãng phí thuần túy.

Hai sự thật này dẫn tới câu hỏi trung tâm của PROBLEM.md (Vấn đề 2):

```
Push hay Pull?
```

---

# 2. Problem Statement

Với author có lượng follower **lớn** (celebrity), fan-out-on-write không còn hợp lý:

1. Chi phí ghi tỉ lệ theo N follower — trong khi số người **thực sự đọc** nhỏ hơn nhiều.
2. Chi phí đó phải trả **ngay tại thời điểm đăng** — tạo traffic spike đúng lúc hệ thống nhạy cảm nhất.
3. Chỉ riêng việc **đọc danh sách** 10M follower từ Social Graph đã là một thao tác đắt.

Hướng ngược lại — pull-on-read — đảo chi phí về phía **người đọc**:

```
User đăng bài  →  CHỈ lưu Post (O(1))
Follower mở app  →  tính Notification tại thời điểm đọc  →  hiển thị
```

Nhưng pull thuần túy cũng có giá: mất real-time (phải chờ client hỏi), và mỗi lần đọc phải tính lại.

**POC-003 phải chứng minh:** hai mô hình không đối lập — hệ thống production kết hợp cả hai, chọn theo **ngưỡng follower count**:

| Author | Route |
|--------|-------|
| Follower ít / trung bình | **Push-on-Write** (như POC-002) |
| Follower vượt ngưỡng | **Pull-on-Read** (chỉ lưu post) |

---

# 3. Vì sao hybrid?

## 3.1 Chi phí ghi vs chi phí đọc

| | Push-on-Write | Pull-on-Read |
|--|---------------|--------------|
| Chi phí lúc đăng | O(N follower) | **O(1)** — chỉ lưu post |
| Chi phí lúc đọc | O(1) — đã nằm sẵn ở client | O(số followee × số post mới) |
| Độ trễ follower thấy | ms (real-time) | đến lần pull kế tiếp |
| Lãng phí cho user offline | Toàn bộ phần dropped | **Không** — không đọc thì không tính |

Không mô hình nào thắng tuyệt đối. Biến quyết định là **N follower**:

- N nhỏ: push rẻ (N notification không đáng kể) và cho trải nghiệm real-time — push thắng.
- N khổng lồ: chi phí ghi O(N) không thể chấp nhận; số reader thật << N — pull thắng.

## 3.2 Nguyên tắc từ PROBLEM.md

> Hệ thống không nên Scale theo số lượng Followers, mà nên Scale theo Usage Pattern.

Pull-on-Read hiện thực hóa nguyên tắc này: chi phí phát sinh theo **hành vi đọc thật** (bao nhiêu người mở app, hỏi bao nhiêu lần), không theo con số follower trên giấy.

## 3.3 Điều POC-002 chưa làm được — và POC-003 lấp

POC-002/08-data-model, mục 2.1 đã đánh dấu:

> Post **không được lưu** sau khi fan-out — POC-003 sẽ phải lưu (pull-on-read đọc lại post), đây là thay đổi lớn kế tiếp.

Pull-on-read kéo theo hạ tầng mới đầu tiên của series: **Post Store** — nơi post của celebrity nằm chờ được đọc, kèm **Sequence** tăng dần để client hỏi "từ chỗ tôi đã đọc trở đi" (mầm của Sequence ID / Replay — POC-005).

---

# 4. Câu hỏi POC-003 phải trả lời

- Quyết định push/pull đặt **ở đâu** trong domain — và dựa trên dữ kiện gì? (follower count vs ngưỡng)
- Pull-on-read cần lưu **cái gì**? (post — KHÔNG phải N notification per-recipient)
- Client pull **như thế nào**? (cursor theo sequence, phân trang, giới hạn)
- Notification "tính tại thời điểm đọc" có giữ được **cùng nghiệp vụ** với notification push không? (cùng message, cùng schema)
- Đánh đổi cụ thể bằng số đo: latency đăng bài, thời gian follower thấy, tổng công việc hệ thống — push vs pull ở 10 / 1.000 / 100.000 follower?
- Ngưỡng bao nhiêu là hợp lý? (khung suy luận + số đo trên máy dev; POC-002 benchmark là input)

---

# 5. Phạm vi

## Bao gồm

- **RoutePolicy** (Domain Service): follower count ≥ ngưỡng → pull; ngược lại → push. Ngưỡng cấu hình qua env (`FANOUT_THRESHOLD`).
- Đường push giữ nguyên POC-002 (direct/queued qua env — mặc định queued).
- **Post Store** in-memory: lưu post của author đi route pull, gắn sequence toàn cục tăng dần, ring buffer giới hạn theo author.
- **`GET /notifications?userId=&afterSeq=&limit=`**: pull-on-read — tính notification tại thời điểm đọc từ post của các followee, sau cursor.
- Client demo: nhận push real-time + nút pull (kèm cursor).
- `/stats` mở rộng + benchmark so sánh push vs pull ở 10 / 1.000 / 100.000 follower.

## Không bao gồm (thuộc POC sau)

- Connection Registry đa node, Presence — POC-004.
- Persistence bền vững, Replay per-recipient, ACK, exactly-once — POC-005 (Post Store ở đây là in-memory, mất khi restart).
- Backpressure policy — POC-006.
- Feed system đầy đủ (ranking, merge nhiều loại event) — ngoài series.
- Authentication (`userId` tự khai báo — kế thừa Decision 11).
- Ngưỡng động / theo từng user (adaptive) — ghi nhận cho POC-007.

---

# 6. Giả định

- Một tiến trình, một WebSocket Server (như POC-001/002).
- Follow graph mô phỏng, seed qua API; giờ cần thêm chiều ngược: **followee của một user** (pull phải biết user đang follow ai).
- Post của author đi route push **không được lưu** — user offline lỡ post đó vẫn mất (at-most-once, kế thừa). Chỉ post đi route pull nằm trong Post Store. Hệ quả nghiệp vụ này được ghi nhận rõ (04-domain-model, Rule mới) — persistence đầy đủ là chuyện của POC-005.
- Quy mô mô phỏng tối đa trên máy dev: 100.000 follower/author, ≤ 200 WebSocket connection thật (kế thừa NFR POC-002).

---

# 7. Kết quả mong đợi của Discovery

Sau POC-003, chúng ta phải **chỉ ra được bằng số đo**:

1. Route pull: latency `POST /posts` ~O(1), **không phụ thuộc N** — kể cả 100.000 follower (không đọc danh sách follower, không tạo notification nào lúc ghi).
2. Route push (kế thừa POC-002): real-time cho follower online, chi phí O(N) lúc ghi.
3. Pull trả **đúng và đủ**: đúng post của followee, sau cursor, không trùng khi pull lặp, người không follow không thấy gì (selective-on-read).
4. Tổng công việc hệ thống ở kịch bản celebrity: pull ~ theo số lần đọc thật, push ~ theo N — nhìn thấy qua `/stats` (`delivered` vs `pullDelivered`).

Bốn kết quả này là tiền đề cho POC-004 (khi push cần nhiều node thì quản lý kết nối thế nào) và POC-005 (pull cursor tiến hóa thành replay đầy đủ).
