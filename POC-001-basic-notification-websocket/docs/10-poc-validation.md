# 10 - POC Validation

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả cách kiểm chứng (Validation) POC-001.

Mục tiêu của Validation không phải là kiểm thử toàn bộ hệ thống như một sản phẩm Production, mà là xác nhận rằng POC đã chứng minh được các giả thuyết ban đầu trong giai đoạn Discovery.

POC chỉ được xem là thành công khi toàn bộ các tiêu chí kiểm chứng đều đạt.

---

# 2. Mục tiêu kiểm chứng

POC-001 cần chứng minh được rằng:

- WebSocket có thể duy trì kết nối lâu dài giữa Client và Server.
- Server có thể chủ động gửi dữ liệu đến Client.
- Client nhận được Notification theo thời gian thực.
- Không cần sử dụng Polling.
- Luồng xử lý hoạt động ổn định trong điều kiện bình thường.

---

# 3. Phạm vi kiểm chứng

## Bao gồm

- WebSocket Connection
- REST API
- Notification Service
- Push Notification
- Client Demo

---

## Không bao gồm

- Performance Test
- Load Test
- Stress Test
- Security Test
- Scalability Test
- High Availability
- Reliability
- Replay
- Retry

---

# 4. Môi trường kiểm thử

| Thành phần | Giá trị |
|------------|----------|
| Notification Server | Local — chạy qua Docker Compose |
| Runtime | Docker container (Go 1.26.4, binary static) |
| Client | Browser |
| WebSocket | Local |
| REST API | Local |
| Database | Không sử dụng |

---

# 5. Test Scenarios

## Scenario 1 - Client kết nối WebSocket

### Mục tiêu

Kiểm tra Client có thể thiết lập kết nối thành công.

### Preconditions

- Server đang chạy.

### Steps

1. Khởi động Client.
2. Thực hiện kết nối WebSocket.

### Expected Result

- Kết nối thành công.
- Không có lỗi.
- Connection được giữ mở.

### Pass Criteria

- Client ở trạng thái **Connected**.

---

## Scenario 2 - Tạo Notification

### Mục tiêu

Kiểm tra REST API tạo Notification.

### Preconditions

- Server đang chạy.

### Steps

Gửi Request:

```http
POST /notifications
```

Body:

```json
{
    "message": "Hello WebSocket"
}
```

### Expected Result

```http
201 Created
```

Notification được tạo thành công.

---

## Scenario 3 - Push Notification

### Mục tiêu

Kiểm tra Notification được Push tới Client.

### Preconditions

- Client đã kết nối.

### Steps

1. Gửi HTTP Request.
2. Quan sát Client.

### Expected Result

Client nhận được message Envelope `{ "type": "notification", "data": {...} }` ngay lập tức.

---

## Scenario 4 - Nhiều Notification liên tiếp

### Mục tiêu

Kiểm tra Server có thể gửi nhiều Notification trên cùng một Connection.

### Steps

Gửi liên tiếp nhiều Request:

```text
POST /notifications

POST /notifications

POST /notifications
```

### Expected Result

Client nhận đầy đủ tất cả Notification.

Không cần kết nối lại.

---

## Scenario 5 - Đóng kết nối

### Mục tiêu

Kiểm tra Connection được giải phóng đúng cách.

### Steps

1. Client đóng WebSocket.
2. Quan sát Server.

### Expected Result

- Connection được đóng.
- Không còn Active Connection.

---

# 6. Test Cases

| ID | Test Case | Expected Result |
|----|-----------|-----------------|
| TC-001 | Kết nối WebSocket | Thành công |
| TC-002 | POST Notification | 201 Created |
| TC-003 | Push Notification | Client nhận đúng Envelope (type = notification) |
| TC-004 | Push nhiều Notification | Nhận đủ tất cả |
| TC-005 | Đóng Connection | Connection được giải phóng |
| TC-006 | GET /health | 200 OK |
| TC-007 | docker compose up | Hệ thống khởi động, healthcheck healthy |

---

# 7. Acceptance Criteria

POC chỉ được nghiệm thu khi đáp ứng đầy đủ các điều kiện sau.

| Tiêu chí | Kết quả |
|----------|---------|
| WebSocket hoạt động | ⬜ Chưa kiểm chứng |
| REST API hoạt động | ⬜ Chưa kiểm chứng |
| Notification được tạo | ⬜ Chưa kiểm chứng |
| Notification được Push | ⬜ Chưa kiểm chứng |
| Client nhận Notification | ⬜ Chưa kiểm chứng |
| Không cần Polling | ⬜ Chưa kiểm chứng |

> Bảng này chỉ được tick sau khi chạy kiểm chứng thực tế trên implementation.

Nếu thiếu một trong các tiêu chí trên thì POC chưa hoàn thành.

---

# 8. Những gì chưa được kiểm chứng

POC-001 không kiểm chứng các nội dung sau.

## Scalability

Ví dụ:

- 1.000 Client
- 100.000 Client
- 10 triệu Client

---

## Reliability

Ví dụ:

- Client mất mạng.
- Retry.
- Replay.

---

## Fan-out

Ví dụ:

Một Notification gửi tới hàng triệu User.

---

## High Availability

Ví dụ:

- Server bị lỗi.
- Server Restart.
- Failover.

---

## Distributed System

Ví dụ:

- Nhiều WebSocket Server.
- Routing.
- Load Balancer.

---

# 9. Known Limitations

Các hạn chế đã biết của POC.

- Chỉ hỗ trợ một Server.
- Chỉ lưu dữ liệu trong Memory.
- Không có Database.
- Không Retry.
- Không Replay.
- Không Authentication.
- Không Fan-out.
- Không Offline Message.
- Không Delivery Tracking.

Đây là những giới hạn được chấp nhận để giữ POC đơn giản.

---

# 10. Lessons Learned

Sau khi hoàn thành Validation, nhóm phát triển cần xác nhận đã hiểu rõ:

- Sự khác biệt giữa HTTP và WebSocket.
- Cách Server chủ động Push dữ liệu.
- Cách Client duy trì kết nối.
- Luồng dữ liệu của một hệ thống Push Notification cơ bản.
- Giới hạn của kiến trúc hiện tại.

---

# 11. Kết luận

POC-001 được xem là thành công khi chứng minh được giả thuyết ban đầu:

> **Server có thể chủ động gửi Notification tới Client thông qua WebSocket theo thời gian thực mà không cần Client liên tục gửi Request (Polling).**

Sau khi đạt được mục tiêu này, chúng ta đã có nền tảng để chuyển sang bài toán tiếp theo:

> **POC-002 – Fan-out Strategy**

Từ đây, trọng tâm sẽ chuyển từ việc **"Push được Notification"** sang **"Push Notification hiệu quả khi số lượng người nhận tăng lên rất lớn"**.
