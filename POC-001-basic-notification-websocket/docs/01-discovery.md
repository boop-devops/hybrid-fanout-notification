# 01 - Discovery

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Discovery

---

# 1. Giới thiệu

Tài liệu này là bước đầu tiên trong quá trình xây dựng **Push-based Notification System**.

Mục tiêu của giai đoạn Discovery là làm rõ bài toán cần giải quyết trước khi bắt đầu thiết kế kiến trúc hoặc viết mã nguồn.

POC-001 là phiên bản đơn giản nhất của toàn bộ hệ thống. Chúng ta **chưa quan tâm đến khả năng mở rộng (Scalability), tính sẵn sàng (Availability), hay độ tin cậy (Reliability)**. Thay vào đó, chỉ tập trung vào việc hiểu cơ chế hoạt động của một hệ thống Push Notification cơ bản.

---

# 2. Bối cảnh

Trong nhiều hệ thống hiện đại như:

- Mạng xã hội
- Ứng dụng Chat
- Hệ thống quản trị doanh nghiệp
- Dashboard giám sát
- Hệ thống giao dịch

người dùng mong muốn nhận được thông báo gần như ngay lập tức khi có một sự kiện xảy ra.

Ví dụ:

- Có người gửi tin nhắn.
- Có người bình luận bài viết.
- Có người thích bài viết.
- Có đơn hàng mới.
- Có cảnh báo hệ thống.

Thay vì liên tục hỏi máy chủ xem có dữ liệu mới hay không (Polling), hệ thống sẽ chủ động gửi dữ liệu đến Client ngay khi sự kiện xảy ra.

Đây được gọi là **Push-based Communication**.

---

# 3. Mô tả bài toán

Giả sử tồn tại một hệ thống mạng xã hội đơn giản.

Người dùng A vừa đăng một bài viết.

Ngay sau khi bài viết được tạo thành công, hệ thống cần gửi Notification đến những người đang theo dõi A và hiện đang Online.

Luồng xử lý mong muốn:

```text
User A

↓

Đăng bài

↓

Notification Service

↓

WebSocket Server

↓

Follower Online
```

Mục tiêu của POC này là hiện thực hóa luồng xử lý trên ở mức đơn giản nhất.

---

# 4. Mục tiêu của POC

POC-001 chỉ nhằm chứng minh rằng:

> Một sự kiện phát sinh trên Server có thể được đẩy (Push) đến Client theo thời gian thực thông qua WebSocket.

Sau khi hoàn thành POC này, chúng ta cần hiểu rõ:

- WebSocket hoạt động như thế nào.
- Server giữ kết nối với Client ra sao.
- Server gửi Message cho Client như thế nào.
- Client nhận Notification như thế nào.
- Chu kỳ sống (Lifecycle) của một kết nối WebSocket.

---

# 5. Phạm vi

## Bao gồm

POC này sẽ triển khai:

- Một WebSocket Server.
- Một Client kết nối WebSocket.
- Một API mô phỏng việc tạo Notification.
- Server chủ động gửi Notification cho Client.
- Hiển thị Notification theo thời gian thực.

---

## Không bao gồm

POC này **không giải quyết** các vấn đề sau:

- Fan-out.
- Push-on-Write.
- Pull-on-Read.
- Retry.
- Replay.
- Message Queue.
- Message Broker.
- Redis.
- Kafka.
- Connection Registry.
- Presence.
- Routing.
- Scale Out.
- Multi Server.
- Backpressure.
- Authentication.
- Authorization.
- Persistence.
- Monitoring.

Những nội dung này sẽ được thực hiện trong các POC tiếp theo.

---

# 6. Giả định

Để tập trung vào mục tiêu học tập, đưa ra các giả định sau:

- Chỉ có một WebSocket Server.
- Chỉ có một tiến trình Server.
- Chỉ có một Notification Service.
- Client luôn kết nối thành công.
- Không xét trường hợp mất mạng.
- Không xét trường hợp Server bị lỗi.
- Không cần lưu Notification xuống Database.
- Không cần xác thực người dùng.
- Không cần xử lý nhiều thiết bị.

Các giả định này sẽ dần được loại bỏ ở các POC sau.

---

# 7. Vấn đề cần giải quyết

POC-001 tập trung trả lời các câu hỏi sau.

## 7.1 Push Notification là gì?

- Push khác Polling như thế nào?
- Khi nào nên sử dụng Push?

---

## 7.2 Vì sao chọn WebSocket?

- HTTP có hạn chế gì?
- Vì sao HTTP Request/Response không phù hợp?
- Vì sao WebSocket phù hợp cho Realtime?

---

## 7.3 WebSocket hoạt động như thế nào?

- WebSocket Handshake.
- Persistent Connection.
- Full-duplex Communication.
- Connection Lifecycle.

---

## 7.4 Server làm gì?

Server cần:

- Chấp nhận kết nối.
- Lưu kết nối.
- Nhận Event.
- Gửi Notification.

---

## 7.5 Client làm gì?

Client cần:

- Kết nối WebSocket.
- Lắng nghe Notification.
- Hiển thị Notification.

---

# 8. Kiến trúc mong muốn

Ở giai đoạn này, kiến trúc chỉ cần đơn giản.

```text
                HTTP

         Create Notification
                 │
                 ▼
        Notification API
                 │
                 ▼
        WebSocket Server
                 │
     Push Notification
                 │
                 ▼
              Client
```

Chưa có bất kỳ thành phần trung gian nào.

---

# 9. Tiêu chí hoàn thành

POC được xem là hoàn thành khi:

- Client kết nối thành công tới WebSocket Server.
- Server giữ kết nối thành công.
- Một HTTP Request tạo Notification.
- Notification được Push tới Client.
- Client hiển thị Notification ngay lập tức.
- Không cần Refresh trang.

---

# 10. Những gì chưa giải quyết

Sau khi hoàn thành POC này, hệ thống vẫn còn rất nhiều hạn chế.

Ví dụ:

Nếu có:

- 100 User.
- 1.000 User.
- 100.000 User.

Liệu Server hiện tại có hoạt động được không?

Nếu một người có:

- 10 triệu Followers

thì Notification sẽ được gửi như thế nào?

Nếu Client mất kết nối thì sao?

Nếu Server có nhiều Node thì sao?

Nếu Notification bị mất thì sao?

POC này chưa trả lời bất kỳ câu hỏi nào ở trên.

---

# 11. Đầu ra mong đợi

Sau khi hoàn thành POC-001, chúng ta sẽ có:

- Hiểu rõ mô hình Push-based Communication.
- Hiểu cơ chế hoạt động của WebSocket.
- Xây dựng thành công một hệ thống Push Notification cơ bản.
- Có nền tảng để tiếp tục triển khai các POC tiếp theo.

POC tiếp theo sẽ tập trung vào bài toán đầu tiên khi hệ thống bắt đầu mở rộng:

> **POC-002 - Fan-out Strategy**
