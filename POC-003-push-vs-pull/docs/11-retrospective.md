# 11 - Retrospective

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft — template, chờ hoàn thành implementation

---

# 1. Giới thiệu

> **Lưu ý:** Tài liệu này được soạn trước như **khung sườn (template)**. Các mục dưới đây là kết quả **dự kiến** — chỉ được xác nhận và điều chỉnh sau khi implementation hoàn tất và 10-poc-validation đạt toàn bộ tiêu chí (kèm số benchmark thật).

---

# 2. Mục tiêu ban đầu

> Từ push thuần (POC-002) sang **hybrid**: hệ thống tự chọn push-on-write hay pull-on-read theo ngưỡng follower count — celebrity không tạo bão fan-out, follower vẫn nhận đủ, chi phí trả theo usage. Có số đo chứng minh.

---

# 3. Checklist hoàn thành (cập nhật sau implementation)

⬜ RoutePolicy (Domain Service) — quyết định tại một điểm, trước mọi chi phí O(N); boundary test tại ngưỡng.

⬜ Social Graph hai chiều (followers/followees) + FollowerCount O(1).

⬜ Post Store: seq toàn cục + ring buffer per author + retention.

⬜ PullService + `GET /notifications` (cursor, limit, hasMore) — selective-on-read, không trùng.

⬜ BuildNotification dùng chung hai đường — notification pull cùng schema/message với push.

⬜ Route pull: WS im lặng tuyệt đối; `POST /posts` O(1) theo N.

⬜ /stats nhóm pull + bảng benchmark có số thật trong 10-poc-validation.

⬜ docker compose up + E2E pass.

---

# 4. Kiến thức kỳ vọng đạt được

## 4.1 Push và Pull không phải hai phe

Cùng một nghiệp vụ (follower nhận notification về post), khác nhau ở **thời điểm trả chi phí**: lúc ghi (push — O(N), real-time) hay lúc đọc (pull — O(usage), trễ theo lần hỏi). Hybrid = chọn đúng thời điểm cho đúng loại author.

## 4.2 Ngưỡng là quyết định nghiệp vụ, cơ chế là hạ tầng

RoutePolicy đứng ở domain: "bao nhiêu follower thì được coi là lớn" là câu hỏi về chi phí/trải nghiệm, không phải chi tiết kỹ thuật. Đổi ngưỡng = đổi cấu hình. (Nối tiếp bài học Policy ≠ Executor của POC-002.)

## 4.3 Điều đắt nhất không phải giao notification — mà là đọc follower list

Decision 15: đường pull không bao giờ gọi `Followers()`. Với author 10M, chỉ riêng bulk-read danh sách đã đủ chết. Interface Social Graph tách `FollowerCount` khỏi `Followers` — biên giới context phản ánh chi phí thật.

## 4.4 Materialize-on-read giữ nghiệp vụ nguyên vẹn

`BuildNotification` chung cho hai đường → client không phân biệt được notification đến từ đâu. Push/pull là quyết định hạ tầng trong suốt với người nhận — đúng tinh thần "một quy tắc, hai thời điểm thực thi".

## 4.5 Sequence + cursor là bản nháp của Replay

Client giữ cursor, hỏi "sau seq X" — chính là cơ chế POC-005 cần cho replay, chỉ khác phạm vi (per-author store vs per-recipient inbox). POC-003 gieo mầm, POC-005 gặt.

---

# 5. Những gì chưa giải quyết (điền thêm sau nghiệm thu)

- Follower offline lỡ post route push vẫn mất (Rule 4) — pull không phải replay → **POC-005: Reliability & Replay** (persistence, ACK, per-recipient).
- Restart mất Post Store; cursor rơi khỏi retention thiếu âm thầm → POC-005.
- Push vẫn một node duy nhất → POC-004: Connection Registry, presence, routing.
- Bão pull (nhiều nghìn client cùng hỏi) chưa có phòng vệ → POC-006 (backpressure giờ có hai mặt trận).
- Client không biết **khi nào** nên pull (polling mù) — hint/digest cần Broker → POC-007.

---

# 6. Câu hỏi mới (dự kiến — xác nhận bằng số đo)

- Threshold bao nhiêu trên máy đo? (10-poc-validation mục 5 — cận trên từ backlog push, cận dưới từ chi phí pull)
- Pull có nên trả cả post route push gần đây không (mở rộng store cho mọi post) — hay đó chính là ranh giới đúng giữa POC-003 và POC-005?
- Nếu user follow hàng trăm celebrity, một lần pull merge bao nhiêu là quá đắt? (worst case đo ở 4.4)
- Sequence toàn cục sẽ phát thế nào khi có nhiều node (POC-004+)?

---

# 7. Kết luận (dự kiến)

POC-003 hoàn thành mảnh ghép thứ hai của PROBLEM.md (Vấn đề 2: Push hay Pull): **không chọn phe — chọn ngưỡng**. Hệ thống giờ biết từ chối fan-out khi fan-out là tự sát, mà không hy sinh real-time cho phần còn lại. Số đo (4.3: delivered ~ N vs pullDelivered ~ reader) là bằng chứng cho nguyên tắc *scale theo usage pattern, không scale theo follower count*.

Nền tảng đã sẵn cho POC-004: khi đường push cần nhiều node, ai nhớ user đang ở đâu?
