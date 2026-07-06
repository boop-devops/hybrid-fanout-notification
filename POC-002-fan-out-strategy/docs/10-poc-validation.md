# 10 - POC Validation

> **POC:** POC-002 - Fan-out Strategy
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Mục tiêu kiểm chứng

POC-002 phải chứng minh **bằng số đo**:

1. **Đúng người**: selective delivery chính xác tuyệt đối (không thiếu follower online, không thừa người lạ).
2. **Chịu tải theo chiến lược**: direct sụp theo N, queued giữ API latency phẳng.
3. **Quan sát được**: /stats phản ánh đúng những gì xảy ra.

---

# 2. Môi trường

| Thành phần | Giá trị |
|------------|---------|
| Server | Docker Compose (local) |
| Client test | Go test harness (gorilla dialer) |
| Số đo | Latency đo phía harness; delivered/dropped từ /stats |
| Lưu ý | Số tuyệt đối phụ thuộc máy — chỉ so sánh TƯƠNG ĐỐI trong cùng lần chạy |

---

# 3. Test Cases — Correctness

| ID | Test Case | Expected Result | Kết quả |
|----|-----------|-----------------|---------|
| TC-001 | Connect /ws thiếu userId | 400 USERID_REQUIRED | ⬜ |
| TC-002 | Connect /ws?userId=b | 101, active connections +1 | ⬜ |
| TC-003 | POST /admin/seed (2 follower thật + N giả) | 200, totalFollowers đúng | ⬜ |
| TC-004 | POST /posts hợp lệ | 202 + post + followers + strategy | ⬜ |
| TC-005 | Follower online (B, C) | Nhận đúng Envelope, recipientId của chính mình, postId khớp | ⬜ |
| TC-006 | User online KHÔNG follow (D) | KHÔNG nhận gì (chờ 2s) | ⬜ |
| TC-007 | Multi-device (user B mở 2 connection) | Cả 2 connection đều nhận | ⬜ |
| TC-008 | Follower offline | Không lỗi; dropped tăng đúng số offline | ⬜ |
| TC-009 | POST /posts content rỗng | 400 CONTENT_REQUIRED | ⬜ |
| TC-010 | Baseline POST /notifications | Mọi connection nhận (broadcast, kế thừa POC-001) | ⬜ |
| TC-011 | docker compose up | Healthcheck healthy; E2E pass trên container | ⬜ |
| TC-012 | /stats sau kịch bản trên | delivered/dropped/postsTotal khớp kỳ vọng tính tay | ⬜ |

Cả bộ TC-001→TC-010 phải pass với **CẢ HAI** strategy (`FANOUT_STRATEGY=direct` và `queued`).

---

# 4. Benchmark — Performance (điền số khi nghiệm thu)

Kịch bản: 1 author; follower giả N; 20 client online thật (trong followerIds); mỗi lần đo: 1 POST /posts, lặp 10 lần lấy p50/p95.

## 4.1 API latency của POST /posts (điều Author cảm nhận)

| N followers | direct p50 | direct p95 | queued p50 | queued p95 |
|-------------|-----------|-----------|-----------|-----------|
| 10 | ⬜ | ⬜ | ⬜ | ⬜ |
| 1.000 | ⬜ | ⬜ | ⬜ | ⬜ |
| 100.000 | ⬜ | ⬜ | ⬜ | ⬜ |

**Kỳ vọng:** direct tăng ~tuyến tính theo N; queued gần phẳng (NFR-002: p95 < 50ms @ 100k).

## 4.2 Thời gian giao đủ cho 20 client online (điều Follower cảm nhận)

| N followers | direct | queued (4 worker) | queued (8 worker) |
|-------------|--------|-------------------|-------------------|
| 1.000 | ⬜ | ⬜ | ⬜ |
| 100.000 | ⬜ | ⬜ | ⬜ |

**Kỳ vọng:** queued trả API nhanh nhưng tổng thời gian giao ~ direct (cùng khối lượng); tăng worker giảm thời gian giao. Ghi cả queueDepth max quan sát được.

## 4.3 Điểm ghi nhận thêm

- Hành vi khi queue đầy (giảm QUEUE_SIZE xuống 2, bắn 10 post 100k): POST /posts block bao lâu? (dữ kiện cho POC-006) ⬜
- Memory RSS của container ở 100k (docker stats): ⬜

---

# 5. Acceptance Criteria

| Tiêu chí | Kết quả |
|----------|---------|
| Selective delivery đúng tuyệt đối (TC-005/006/007) | ⬜ Chưa kiểm chứng |
| Hai strategy đổi qua env, cùng pass correctness | ⬜ Chưa kiểm chứng |
| Benchmark 4.1 cho thấy direct ~N, queued phẳng | ⬜ Chưa kiểm chứng |
| Offline không gây lỗi, dropped đếm đúng | ⬜ Chưa kiểm chứng |
| /stats khớp thực tế | ⬜ Chưa kiểm chứng |
| docker compose up một lệnh | ⬜ Chưa kiểm chứng |

> Bảng chỉ được tick sau khi chạy trên máy dev. Số benchmark điền vào chính tài liệu này.

---

# 6. Những gì cố ý KHÔNG kiểm chứng

- Reliability khi client mất kết nối giữa chừng (POC-005).
- Nhiều node WebSocket (POC-004).
- Chính sách khi queue đầy (POC-006 — ở đây chỉ ghi nhận hành vi).
- 10 triệu follower thật (ước lượng bằng ngoại suy từ 100k + số liệu memory ở 08-data-model mục 5).

---

# 7. Lessons Learned (điền sau nghiệm thu)

Câu hỏi cần trả lời được sau khi nhìn số đo:

- Với N bao nhiêu thì direct bắt đầu không chấp nhận được (ngưỡng cụ thể trên máy đo)?
- Nếu author có 10M follower thì queued có cứu được không, hay cần cách tiếp cận khác hoàn toàn? → dẫn vào POC-003.
