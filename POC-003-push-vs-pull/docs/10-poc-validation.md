# 10 - POC Validation

> **POC:** POC-003 - Push-on-Write vs Pull-on-Read
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Mục tiêu kiểm chứng

POC-003 phải chứng minh **bằng số đo**:

1. **Route đúng**: dưới ngưỡng → push (real-time như POC-002); từ ngưỡng → pull (WS im lặng, post nằm trong store).
2. **Pull đúng và đủ**: đúng post của followee, sau cursor, không trùng, không rò sang người không follow.
3. **Chi phí đúng như thiết kế**: ghi route pull ~O(1) bất kể N; tổng công việc pull ~ số lần đọc thật (delivered vs pullDelivered).

---

# 2. Môi trường

| Thành phần | Giá trị |
|------------|---------|
| Server | Docker Compose (local) |
| Client test | Go test harness (gorilla dialer + http.Client) |
| Số đo | Latency phía harness; counters từ /stats |
| Lưu ý | Số tuyệt đối phụ thuộc máy — chỉ so sánh TƯƠNG ĐỐI trong cùng lần chạy |

---

# 3. Test Cases — Correctness

| ID | Test Case | Expected Result | Kết quả |
|----|-----------|-----------------|---------|
| TC-001 | Connect /ws thiếu userId | 400 USERID_REQUIRED (kế thừa) | ⬜ |
| TC-002 | Seed author thường (followerIds thật, < ngưỡng) | 200, totalFollowers đúng | ⬜ |
| TC-003 | Seed celebrity (followers giả ≥ ngưỡng + followerIds thật) | 200; Followees của user thật chứa celebrity | ⬜ |
| TC-004 | POST /posts author thường | 202, `route: "push"` | ⬜ |
| TC-005 | Follower online nhận qua WS (multi-device, selective) | Đúng Envelope, recipientId chính mình (kế thừa POC-002) | ⬜ |
| TC-006 | POST /posts celebrity | 202, `route: "pull"`, followers ≥ ngưỡng | ⬜ |
| TC-007 | Sau post pull: Post Store | storedPosts +1, latestSeq +1, postsPull +1 | ⬜ |
| TC-008 | Sau post pull: WebSocket **im lặng** | Không follower nào nhận qua WS (kiểm bằng FIFO-trick broadcast) | ⬜ |
| TC-009 | GET /notifications follower, afterSeq=0 | 200; đúng 1 item; recipientId = user pull; postId khớp; seq > 0; nextCursor = seq | ⬜ |
| TC-010 | Pull lặp với afterSeq = nextCursor | items rỗng, nextCursor không đổi, hasMore=false (không trùng) | ⬜ |
| TC-011 | Pull user KHÔNG follow celebrity | items rỗng (selective-on-read) | ⬜ |
| TC-012 | Celebrity đăng thêm → pull với cursor cũ | Chỉ item mới; thứ tự seq tăng dần | ⬜ |
| TC-013 | Pull với limit=1 khi có ≥ 2 item | 1 item + hasMore=true; pull tiếp với nextCursor lấy nốt | ⬜ |
| TC-014 | Validation pull: thiếu userId / afterSeq=abc / limit=0 | 400 USERID_REQUIRED / INVALID_AFTER_SEQ / INVALID_LIMIT | ⬜ |
| TC-015 | Boundary ngưỡng (stack threshold=3): author 2 follower → push; author 3 follower → pull | Route đổi đúng tại biên | ⬜ |
| TC-016 | /stats sau kịch bản trên | postsPush/postsPull/pullRequests/pullDelivered/delivered/dropped khớp kỳ vọng tính tay | ⬜ |
| TC-017 | Ring buffer: đăng CAP+k post pull (stack cap nhỏ) | storedPosts = CAP; pull từ 0 chỉ thấy CAP post mới nhất | ⬜ |
| TC-018 | docker compose up | Healthcheck healthy; E2E pass trên container | ⬜ |

Bộ TC-001 → TC-016 phải pass với **CẢ HAI** strategy đường push (`FANOUT_STRATEGY=direct` và `queued`) — route pull không phụ thuộc strategy, nhưng chạy cả bộ để chắc executor không ảnh hưởng nhánh pull.

---

# 4. Benchmark — Performance (điền số khi nghiệm thu)

Kịch bản: 1 author; N follower giả; 20 client online thật (trong followerIds); so **hai chế độ ép route** trên cùng N: stack ép push (threshold=∞, queued 4 worker) vs stack ép pull (threshold=1). Mỗi lần đo: 1 POST /posts, lặp 10 lần lấy p50/p95.

## 4.1 API latency của POST /posts (điều Author cảm nhận)

| N followers | push (queued) p50 | push p95 | pull p50 | pull p95 |
|-------------|-------------------|----------|----------|----------|
| 10 | ⬜ | ⬜ | ⬜ | ⬜ |
| 1.000 | ⬜ | ⬜ | ⬜ | ⬜ |
| 100.000 | ⬜ | ⬜ | ⬜ | ⬜ |

**Kỳ vọng:** pull **phẳng tuyệt đối** theo N (không đọc follower list — NFR-002: p95 < 10ms @ 100k); push-queued phẳng ở API nhưng trả giá ở nền (4.3).

## 4.2 Thời gian 20 client online "thấy" notification (điều Follower cảm nhận)

| N followers | push (queued): WS nhận đủ 20 | pull: GET sau post, p50/p95 mỗi client |
|-------------|------------------------------|----------------------------------------|
| 1.000 | ⬜ | ⬜ |
| 100.000 | ⬜ | ⬜ |

**Kỳ vọng:** push ~ms sau post (real-time); pull = latency một GET (~ms, KHÔNG phụ thuộc N — NFR-003) **tính từ lúc client hỏi**. Độ trễ thật của pull = polling interval của client — nằm ngoài server, ghi nhận là trade-off (Decision 18).

## 4.3 Tổng công việc hệ thống (delivered vs pullDelivered — cùng kịch bản)

| N followers | push: delivered + dropped sau 1 post | pull: pullDelivered sau 20 client pull | Tỉ lệ |
|-------------|--------------------------------------|----------------------------------------|-------|
| 1.000 | ⬜ (kỳ vọng ~1.000) | ⬜ (kỳ vọng 20) | ⬜ |
| 100.000 | ⬜ (kỳ vọng ~100.000) | ⬜ (kỳ vọng 20) | ⬜ |

**Kỳ vọng:** đây là bảng quan trọng nhất của POC — cùng một post, push trả chi phí theo **N**, pull theo **số reader thật** (20). Tỉ lệ 100k/20 = 5.000× là con số kể chuyện.

## 4.4 Điểm ghi nhận thêm

- Memory RSS container: sau 1 post push 100k vs sau 1 post pull 100k (docker stats): ⬜
- queueDepth max ở push 100k (kế thừa quan sát POC-002): ⬜
- Thời gian GET /notifications khi user follow 20 celebrity, mỗi celebrity 100 post trong store (worst case merge 2.000 phần tử): ⬜

---

# 5. Về ngưỡng (Lessons — điền sau nghiệm thu)

Câu hỏi cần trả lời sau khi nhìn số đo (kết nối với POC-002 mục 7):

- Trên máy đo: N bao nhiêu thì push-queued bắt đầu tạo backlog không chấp nhận được (queueDepth tăng không hồi)? → cận trên hợp lý của threshold: ⬜
- Latency pull GET có đạt NFR-003 không? Nếu pull rẻ như kỳ vọng, cận dưới threshold có thể hạ tới đâu trước khi mất quá nhiều real-time? ⬜
- Đề xuất threshold cho máy đo này (kèm căn cứ hai số trên): ⬜

> Threshold mặc định 1000 trong config là **placeholder có căn cứ định tính** — mục này mới là nơi con số được kiểm chứng. Trên hệ production, ngưỡng còn phụ thuộc tỉ lệ online, cost đường đọc, yêu cầu UX real-time — ngoài phạm vi POC.

---

# 6. Acceptance Criteria

| Tiêu chí | Kết quả |
|----------|---------|
| Route đổi đúng tại biên threshold (TC-015), cấu hình qua env | ⬜ Chưa kiểm chứng |
| Post route pull: WS im lặng tuyệt đối (TC-008) | ⬜ Chưa kiểm chứng |
| Pull đúng-đủ-không-trùng-không-rò (TC-009→013) | ⬜ Chưa kiểm chứng |
| Notification pull cùng schema/message với push (TC-009 so TC-005) | ⬜ Chưa kiểm chứng |
| Benchmark 4.1: pull phẳng theo N | ⬜ Chưa kiểm chứng |
| Benchmark 4.3: pull ~ số reader, push ~ N | ⬜ Chưa kiểm chứng |
| /stats khớp thực tế (TC-016) | ⬜ Chưa kiểm chứng |
| docker compose up một lệnh (TC-018) | ⬜ Chưa kiểm chứng |

> Bảng chỉ được tick sau khi chạy trên máy dev. Số benchmark điền vào chính tài liệu này.

---

# 7. Những gì cố ý KHÔNG kiểm chứng

- Replay/persistence khi restart, gap detection khi cursor rơi khỏi retention — POC-005.
- Bão pull (nhiều nghìn client pull đồng thời) — backpressure đường đọc, POC-006.
- Multi-node — POC-004.
- Polling interval tối ưu phía client — quyết định của client, ngoài server.
- 10M follower thật — ngoại suy từ 100k + ước lượng 08-data-model mục 5.
