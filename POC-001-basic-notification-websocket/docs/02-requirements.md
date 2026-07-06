# 02 - Requirements

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả các yêu cầu của **POC-001**.

Khác với các hệ thống Production, mục tiêu của POC này không phải xây dựng một hệ thống có khả năng mở rộng lớn, mà là xây dựng một hệ thống tối thiểu (Minimum Viable System) để hiểu rõ cơ chế hoạt động của **Push-based Notification** sử dụng **WebSocket**.

Tài liệu này sẽ là cơ sở để thiết kế kiến trúc và triển khai source code ở các bước tiếp theo.

---

# 2. Business Goal

Xây dựng một hệ thống cho phép Server chủ động gửi Notification đến Client ngay khi có một sự kiện xảy ra mà Client không cần gửi Request liên tục để kiểm tra dữ liệu mới.

---

# 3. Problem Statement

Trong mô hình HTTP truyền thống, Client chỉ nhận được dữ liệu sau khi gửi Request.

Ví dụ:

```text
Client

↓

GET /notifications

↓

Server trả về dữ liệu
```

Nếu muốn biết có Notification mới hay không, Client phải liên tục gửi Request.

Ví dụ:

```text
5 giây

↓

GET /notifications

↓

Không có dữ liệu

↓

5 giây

↓

GET /notifications
```

Cách tiếp cận này có nhiều nhược điểm:

- Sinh nhiều Request không cần thiết.
- Tăng tải cho Server.
- Độ trễ phụ thuộc vào Polling Interval.
- Trải nghiệm Realtime không tốt.

POC này hướng tới mô hình:

```text
Event xảy ra

↓

Server

↓

Push Notification

↓

Client
```

---

# 4. Functional Requirements

## FR-001

Hệ thống phải cho phép Client thiết lập kết nối WebSocket với Server.

---

## FR-002

Sau khi kết nối thành công, Server phải giữ kết nối mở.

---

## FR-003

Server phải có khả năng nhận một sự kiện tạo Notification.

Ví dụ:

```text
POST /notifications
```

---

## FR-004

Sau khi Notification được tạo, Server phải chủ động gửi Notification tới Client đang kết nối.

Việc push diễn ra **bất đồng bộ sau khi tạo**: response `201 Created` xác nhận Notification **đã được tạo**, không xác nhận Client **đã nhận** (delivery semantics: at-most-once).

---

## FR-005

Client phải nhận được Notification theo thời gian thực.

Không cần Refresh.

Không cần Polling.

---

## FR-006

Client phải hiển thị nội dung Notification sau khi nhận được.

---

## FR-007

Một Notification tối thiểu bao gồm:

- Notification ID (UUID string)
- Message
- Created Time

Ví dụ:

```json
{
  "id": "notification-001",
  "message": "Có bài viết mới",
  "createdAt": "2026-07-06T10:00:00Z"
}
```

---

## FR-008

Server có thể gửi nhiều Notification liên tiếp trên cùng một kết nối WebSocket.

---

## FR-009

Client phải tiếp tục nhận được Notification cho đến khi kết nối bị đóng.

---

# 5. Non-functional Requirements

## NFR-001

Hệ thống chỉ cần hoạt động trên một Server.

---

## NFR-002

Độ trễ gửi Notification nên nhỏ hơn 1 giây.

Đây không phải yêu cầu bắt buộc.

---

## NFR-003

Server phải hỗ trợ kết nối WebSocket liên tục.

Không được đóng kết nối sau mỗi Notification.

---

## NFR-004

Source code phải đơn giản.

Ưu tiên dễ đọc hơn tối ưu hiệu năng.

---

## NFR-005

Kiến trúc phải dễ mở rộng cho các POC tiếp theo.

---

## NFR-006

Toàn bộ hệ thống phải khởi chạy được bằng một lệnh:

```
docker compose up
```

Yêu cầu này áp dụng cho **mọi POC** trong series (xem 06-architecture, Decision 8).

---

# 6. Out of Scope

POC này **không** giải quyết các yêu cầu sau.

## Scalability

Không hỗ trợ nhiều Server.

---

## High Availability

Không có Failover.

---

## Fan-out

Không gửi Notification cho nhiều User.

---

## Authentication

Không cần Login.

---

## Authorization

Không phân quyền.

---

## Persistence

Không lưu Database.

---

## Retry

Không Retry.

---

## Replay

Không Replay.

---

## Offline Message

Không lưu Notification khi Client Offline.

---

## Presence

Không theo dõi Online Status.

---

## Connection Registry

Không lưu Mapping giữa User và Connection.

---

## Message Queue

Không sử dụng Queue.

---

## Message Broker

Không sử dụng Kafka.

Không sử dụng RabbitMQ.

Không sử dụng Redis Pub/Sub.

---

## Monitoring

Không có Metrics.

Không có Dashboard.

---

## Logging

Chỉ cần Console Log.

---

# 7. Actors

POC này có ba Actor (thống nhất với 03-use-cases).

## User

Người sử dụng hệ thống. Nhận và xem Notification.

---

## Notification Producer

Actor bên ngoài tạo Notification thông qua REST API. Trong POC được mô phỏng bằng HTTP Request thủ công (curl/Postman).

---

## Client Application

Ứng dụng Web kết nối WebSocket và hiển thị Notification (secondary actor).

> **Lưu ý:** Notification Service và WebSocket Server là **thành phần bên trong hệ thống**, không phải Actor.

---

# 8. Use Cases

Danh sách Use Case chuẩn được định nghĩa tại **03-use-cases.md** (nguồn duy nhất — tránh hai danh sách lệch nhau):

| ID | Use Case |
|----|----------|
| UC-001 | Thiết lập kết nối WebSocket |
| UC-002 | Tạo Notification |
| UC-003 | Push Notification |
| UC-004 | Nhận Notification |
| UC-005 | Đóng kết nối |

---

# 9. Success Criteria

POC được xem là thành công khi đáp ứng các tiêu chí sau.

✅ Client kết nối được WebSocket.

✅ Server giữ kết nối thành công.

✅ Có thể tạo Notification bằng HTTP API.

✅ Notification được Push tới Client.

✅ Client nhận Notification ngay lập tức.

✅ Không cần Refresh.

---

# 10. Constraints

Để giữ đúng mục tiêu học tập, POC bị giới hạn bởi các điều kiện sau:

- Chỉ có một Client.
- Chỉ có một WebSocket Server.
- Chỉ có một Notification Service.
- Chỉ có một tiến trình.
- Không có Database.
- Không có Cache.
- Không có Queue.
- Không có Broker.

---

# 11. Acceptance Criteria

POC được nghiệm thu nếu có thể thực hiện đầy đủ quy trình sau:

```text
Client

↓

Kết nối WebSocket

↓

Server giữ kết nối

↓

HTTP POST /notifications

↓

Notification được tạo

↓

Server Push Notification

↓

Client nhận Notification

↓

Notification hiển thị trên giao diện
```

Toàn bộ quy trình phải diễn ra theo thời gian thực mà không cần Polling.

---

# 12. Chuẩn bị cho POC tiếp theo

POC-001 cố ý **không giải quyết** các bài toán về quy mô lớn.

Sau khi hoàn thành POC này, câu hỏi tiếp theo sẽ là:

> Điều gì xảy ra nếu một Notification cần gửi cho 10 người?

Tiếp tục mở rộng:

> Điều gì xảy ra nếu cần gửi cho 10.000 người?

Và cuối cùng:

> Điều gì xảy ra nếu cần gửi cho 10 triệu Followers?

Đó chính là phạm vi của **POC-002 - Fan-out Strategy**.
