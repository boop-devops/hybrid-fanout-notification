# 11 - Retrospective

> **POC:** POC-002 - Fan-out Strategy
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

> Từ broadcast (POC-001) sang **selective fan-out**: đúng người, theo chiến lược chịu được tải, có số đo chứng minh direct vs queued.

---

# 3. Checklist hoàn thành (cập nhật sau implementation)

⬜ Connection Index: connection gắn userId, multi-device.

⬜ Social Graph Context mô phỏng, seed được 100k follower.

⬜ Domain: Post + Notification(recipientId, postId) + FanoutPolicy (Domain Service thuần).

⬜ DirectExecutor và QueuedExecutor (worker pool + bounded queue), đổi qua env.

⬜ Selective delivery đúng tuyệt đối (không thiếu, không thừa).

⬜ /stats + bảng benchmark có số thật trong 10-poc-validation.

⬜ docker compose up + E2E pass.

---

# 4. Kiến thức kỳ vọng đạt được

## 4.1 Chi phí thật của fan-out

1 event → N công việc. Nhìn thấy bằng số: latency direct tăng theo N, RSS memory, queueDepth.

## 4.2 Policy ≠ Executor

Nghiệp vụ "ai nhận gì" tách khỏi "chạy thế nào" → đổi chiến lược là đổi cấu hình. Đây là seam sẽ nhận Message Broker ở POC-007.

## 4.3 Giới hạn của fan-out-on-write

Queued cứu được API latency nhưng KHÔNG giảm tổng khối lượng công việc: 10M follower vẫn là 10M notification — chỉ là trả chậm. Backlog trong queue = độ trễ giao tăng vô hạn khi producer nhanh hơn worker.

## 4.4 Online << Followers

dropped/delivered từ /stats cho thấy phần lớn công sức fan-out bị vứt đi khi user offline (không persistence) → gợi mở trực tiếp: đừng đẩy cho người không đọc — để họ kéo khi mở app.

---

# 5. Những gì chưa giải quyết (điền thêm sau nghiệm thu)

- Celebrity 10M followers: queued chỉ hoãn cái chết, không tránh được → **POC-003: Push-on-Write vs Pull-on-Read, hybrid theo ngưỡng**.
- Offline là mất: chưa có persistence/replay → POC-005.
- Queue đầy block producer: chưa có chính sách → POC-006.
- Một node duy nhất → POC-004.

---

# 6. Câu hỏi mới (dự kiến — xác nhận bằng số đo)

- Ngưỡng follower count bao nhiêu thì nên ngừng push-on-write? (số cụ thể từ benchmark 4.1)
- Worker bao nhiêu là đủ? Tăng worker có làm nghẽn Hub event-loop không?
- Nếu lưu Post lại thì pull-on-read đắt cỡ nào so với push? → POC-003 đo tiếp.

---

# 7. Kết luận (dự kiến)

POC-002 chuyển hệ thống từ "push được" sang "push đúng người, có chiến lược". Quan trọng nhất: nó phải để lại **con số ngưỡng** — dữ kiện khách quan để POC-003 thiết kế hybrid push/pull thay vì quyết định cảm tính.
