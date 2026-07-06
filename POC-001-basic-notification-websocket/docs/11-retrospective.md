# 11 - Retrospective

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft — template, chờ hoàn thành implementation

---

# 1. Giới thiệu

Tài liệu này tổng kết những gì đã đạt được sau khi hoàn thành **POC-001**.

Khác với các tài liệu trước tập trung vào **phân tích**, **thiết kế** và **triển khai**, tài liệu Retrospective nhằm đánh giá:

- Mục tiêu ban đầu đã đạt được hay chưa.
- Chúng ta đã học được những gì.
- Kiến trúc hiện tại còn những hạn chế nào.
- Những câu hỏi mới nào được đặt ra.
- Vì sao cần thực hiện POC tiếp theo.

> **Lưu ý:** Tài liệu này được soạn trước như **khung sườn (template)**. Các mục dưới đây là kết quả **dự kiến** — chỉ được xác nhận và điều chỉnh sau khi implementation hoàn tất và 10-poc-validation đạt toàn bộ tiêu chí. POC-001 hiện chưa bắt đầu implement.

---

# 2. Mục tiêu ban đầu

Khi bắt đầu POC-001, chúng ta đặt ra mục tiêu rất đơn giản:

> Xây dựng một hệ thống tối thiểu để hiểu cách Server chủ động gửi Notification đến Client thông qua WebSocket.

Đây là nền tảng của mọi hệ thống Push-based Notification.

---

# 3. Checklist hoàn thành (cập nhật sau implementation)

POC-001 cần hoàn thành các mục tiêu sau:

⬜ Xây dựng WebSocket Server.

⬜ Thiết lập kết nối lâu dài giữa Client và Server.

⬜ Xây dựng REST API tạo Notification.

⬜ Xây dựng Notification Service.

⬜ Push Notification đến Client theo thời gian thực.

⬜ Client nhận và hiển thị Notification.

⬜ Không cần sử dụng Polling.

---

# 4. Kiến thức kỳ vọng đạt được

Sau POC này, chúng ta cần hiểu rõ các khái niệm nền tảng.

## 4.1 Push-based Communication

Server không cần chờ Client gửi Request.

Khi có sự kiện mới, Server có thể chủ động gửi dữ liệu đến Client.

---

## 4.2 WebSocket

Hiểu được vòng đời của một kết nối WebSocket:

```text
Handshake

↓

Connection Established

↓

Keep Alive

↓

Push Message

↓

Disconnect
```

---

## 4.3 HTTP và WebSocket

Hiểu rõ vai trò của từng giao thức.

### HTTP

- Tạo Notification.
- Request/Response.
- Stateless.

### WebSocket

- Push Notification.
- Realtime.
- Stateful.

---

## 4.4 Notification Flow

Đã hiểu toàn bộ luồng xử lý:

```text
HTTP Request

↓

Notification Service

↓

Notification Object

↓

WebSocket

↓

Client
```

---

## 4.5 Trách nhiệm của từng thành phần

Đã phân tách rõ:

| Thành phần | Trách nhiệm |
|------------|-------------|
| REST API | Tiếp nhận yêu cầu |
| Notification Service | Tạo Notification |
| WebSocket Manager | Push Notification |
| Client | Nhận và hiển thị |

---

# 5. Những gì chưa giải quyết

POC-001 chỉ chứng minh khả năng Push Notification.

Nó chưa giải quyết các bài toán thực tế.

Ví dụ:

## Fan-out

Nếu có:

- 10 User

thì hệ thống hoạt động tốt.

Nhưng nếu có:

- 10 triệu User

thì sao?

---

## Scalability

Nếu số lượng Client tăng lên:

- 100
- 1.000
- 100.000

thì một WebSocket Server có còn đủ khả năng xử lý không?

---

## Stateful Architecture

Nếu có nhiều WebSocket Server:

```text
WS-1

WS-2

WS-3
```

Làm sao biết Client đang kết nối với Server nào?

---

## Reliability

Nếu Client mất kết nối:

- Notification có bị mất không?
- Có cần gửi lại không?

---

## Offline User

Nếu Client không Online:

Notification sẽ đi đâu?

---

## Monitoring

Làm sao biết:

- Có bao nhiêu Connection?
- Có bao nhiêu Notification đang được gửi?
- Có Connection nào bị lỗi không?

---

# 6. Những giả định cần loại bỏ

Trong POC-001, chúng ta đã đưa ra nhiều giả định để giảm độ phức tạp.

Ví dụ:

- Chỉ có một Server.
- Chỉ có một Client.
- Không có Database.
- Không có Queue.
- Không có Retry.
- Không có Replay.
- Không có Authentication.

Ở các POC tiếp theo, từng giả định này sẽ được loại bỏ dần.

---

# 7. Hạn chế của kiến trúc hiện tại

Kiến trúc hiện tại chỉ phù hợp cho mục đích học tập hoặc Demo.

Một số hạn chế chính:

| Hạn chế | Ảnh hưởng |
|----------|-----------|
| Single Server | Không Scale Out được |
| In-memory Data | Mất dữ liệu khi Restart |
| Không Fan-out | Không gửi được cho nhiều User |
| Không Replay | Mất Notification khi Client Offline |
| Không Retry | Không đảm bảo Delivery |
| Không Monitoring | Khó quan sát hệ thống |

---

# 8. Những câu hỏi mới

Sau khi hoàn thành POC-001, chúng ta bắt đầu đối mặt với những câu hỏi quan trọng hơn.

Ví dụ:

- Làm sao gửi Notification cho 1.000 User?
- Làm sao gửi Notification cho 1 triệu User?
- Có nên gửi ngay cho tất cả User không?
- Có nên chia nhỏ việc gửi?
- Có cần Queue không?
- Có cần Batch không?
- Có cần Message Broker không?

Đây đều là những bài toán mà POC-001 chưa giải quyết.

---

# 9. Chuẩn bị cho POC-002

POC tiếp theo sẽ tập trung vào vấn đề đầu tiên khi hệ thống bắt đầu mở rộng:

> **Fan-out Strategy**

Bài toán đặt ra là:

```text
User A

↓

Đăng bài

↓

1.000.000 Followers

↓

Làm sao gửi Notification?
```

Nếu Server gửi trực tiếp tới toàn bộ User:

- CPU tăng đột biến.
- Memory tăng cao.
- Network quá tải.
- WebSocket Server bị nghẽn.

Như vậy, bài toán không còn là:

> **"Có Push được Notification không?"**

Mà trở thành:

> **"Push như thế nào để hệ thống vẫn ổn định?"**

---

# 10. Roadmap

Sau khi hoàn thành POC-001, lộ trình học tập sẽ tiếp tục như sau:

```text
POC-001
Notification cơ bản qua WebSocket

        │

        ▼

POC-002
Fan-out Strategy

        │

        ▼

POC-003
Push-on-Write vs Pull-on-Read

        │

        ▼

POC-004
Connection Management &
Stateful Architecture

        │

        ▼

POC-005
Reliability & Replay

        │

        ▼

POC-006
Backpressure Handling

        │

        ▼

POC-007
Production-ready Push-based Notification System
```

---

# 11. Kết luận

POC-001 đã hoàn thành mục tiêu quan trọng nhất:

> **Hiểu bản chất của Push-based Notification thông qua WebSocket.**

Đây là nền móng của toàn bộ hệ thống.

Tuy nhiên, một hệ thống thực tế không chỉ cần **Push được Notification**, mà còn phải:

- Push đúng người.
- Push đúng thời điểm.
- Push với độ trễ thấp.
- Push ổn định khi tải tăng cao.
- Push mà không làm quá tải hệ thống.

Những bài toán này sẽ được giải quyết tuần tự trong các POC tiếp theo.

POC-001 vì vậy không phải là đích đến, mà là **viên gạch đầu tiên** để xây dựng một **Production-ready Push-based Notification System**.
