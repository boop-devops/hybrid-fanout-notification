# Push-Based Notification System: Từ Ý tưởng đến Kiến trúc Production

## Giới thiệu

Trong các buổi phỏng vấn **System Design**, bài toán thiết kế một **Notification System** phục vụ hàng chục hoặc hàng trăm triệu người dùng xuất hiện rất thường xuyên.

Một cách tiếp cận đơn giản thường được mô tả như sau:

```
User tạo sự kiện
        │
        ▼
Notification Service
        │
        ▼
WebSocket Server
        │
        ▼
Online Users
```

Ví dụ:

```
Người dùng đăng bài
        │
        ▼
Notification Service tạo Notification
        │
        ▼
WebSocket gửi Notification đến các User đang Online
```

Mô hình này rất trực quan và hoạt động tốt ở quy mô nhỏ.

Tuy nhiên, khi hệ thống mở rộng lên hàng triệu người dùng, kiến trúc bắt đầu xuất hiện nhiều vấn đề cần giải quyết.

---

# Vấn đề 1: Fan-out

## Mô tả

Giả sử một người dùng có:

- 10 triệu Followers

Người đó vừa đăng một bài viết mới.

Nếu hệ thống ngay lập tức gửi Notification tới toàn bộ Followers thì điều gì sẽ xảy ra?

```
          1 Event
             │
             ▼
     Notification Service
             │
             ▼
      10,000,000 Notifications
```

Lúc này hệ thống có thể gặp các vấn đề:

- Message Broker quá tải
- WebSocket Server bị nghẽn
- Network Throughput tăng đột biến
- Notification Pipeline mất ổn định

Fan-out vì vậy trở thành một trong những bài toán khó nhất của Push-based System.

---

# Vấn đề 2: Push hay Pull?

Push và Pull không nên được xem là hai lựa chọn đối lập.

Một hệ thống Production thường kết hợp cả hai.

## Push-on-Write

Đối với các tài khoản có số lượng Followers nhỏ hoặc trung bình:

```
User đăng bài
        │
        ▼
Fan-out ngay lập tức
        │
        ▼
Push Notification
```

Ưu điểm:

- Độ trễ thấp
- Trải nghiệm Realtime tốt
- Đơn giản

Phù hợp với:

- Người dùng thông thường
- Nhóm nhỏ
- Community nhỏ

---

## Pull-on-Read

Đối với các tài khoản có hàng triệu Followers:

```
User đăng bài

↓

Chỉ lưu Event

↓

Follower mở ứng dụng

↓

Tính toán Feed / Notification

↓

Hiển thị cho User
```

Ưu điểm:

- Tránh Traffic Spike
- Giảm áp lực lên hệ thống
- Scale theo hành vi sử dụng thực tế

Ý tưởng quan trọng:

> Hệ thống không nên Scale theo số lượng Followers, mà nên Scale theo Usage Pattern.

---

# Vấn đề 3: Stateful Architecture

Sau khi lựa chọn Push-based Communication, hệ thống bắt đầu phải quản lý trạng thái của các kết nối.

Các câu hỏi cần trả lời:

- User nào đang Online?
- User đang kết nối tới WebSocket Server nào?
- Một User có bao nhiêu Connection?
- Message cần được Route đến Node nào?
- Khi Scale Out thì Routing thay đổi như thế nào?
- Khi một Node bị lỗi thì xử lý ra sao?

Đây là bài toán Connection Management.

---

# Các thành phần thường xuất hiện

Để giải quyết bài toán Stateful Architecture, hệ thống thường cần thêm các thành phần như:

- Connection Registry
- Message Broker
- Redis Pub/Sub
- Internal Routing
- Connection Mapping

Mục tiêu:

```
Message

↓

Tìm đúng Connection

↓

Tìm đúng WebSocket Server

↓

Push tới Client
```

---

# Vấn đề 4: Reliability

Notification được Publish không đồng nghĩa với việc Client đã nhận được.

Có rất nhiều tình huống có thể xảy ra.

Ví dụ:

- Client mất kết nối vài giây
- Mobile App chuyển sang Background
- WebSocket bị ngắt
- Notification đã Publish nhưng Client chưa nhận

Các câu hỏi đặt ra:

- Có cần gửi lại Notification không?
- Gửi lại khi nào?
- Làm sao biết Client đã nhận?

---

# Vấn đề 5: Replay

Nếu Client bị Offline trong một khoảng thời gian.

```
Client Offline

↓

Notification vẫn tiếp tục được tạo

↓

Client Online trở lại
```

Làm sao để Client biết mình đã bỏ lỡ những Notification nào?

Thông thường hệ thống sẽ cần:

- Sequence ID
- Replay Buffer
- Retry Strategy
- Reconnect Flow

Sau khi Reconnect, Client sẽ Pull lại các Event còn thiếu.

---

# Vấn đề 6: Backpressure

Traffic không phải lúc nào cũng ổn định.

Ví dụ:

Một người nổi tiếng vừa Livestream.

Hệ thống nhận hàng triệu Notification chỉ trong vài giây.

Nếu không kiểm soát tốt:

- Queue sẽ đầy
- Broker sẽ nghẽn
- Network bão hòa
- WebSocket Server quá tải

Hệ thống cần có cơ chế xử lý Backpressure để tránh sụp đổ toàn bộ Pipeline.

---

# Kiến trúc Production

Một Push-based System trong môi trường Production thường bao gồm:

- Push Delivery
- Pull Fallback
- Fan-out Strategy
- Message Broker
- Connection Routing
- Replay Buffer
- Backpressure Handling
- Monitoring
- Failure Recovery

Đây không còn là bài toán "gửi Notification".

Đây là bài toán xây dựng một hạ tầng phân phối Notification có khả năng mở rộng và chịu lỗi.

---

# Tư duy thiết kế

Sự khác biệt giữa một bản thiết kế cơ bản và một bản thiết kế Production nằm ở việc:

Không chỉ mô tả được Happy Path.

Mà còn phải trả lời được:

- Hệ thống sẽ gãy ở đâu?
- Thành phần nào trở thành Bottleneck?
- Điều gì xảy ra khi Traffic tăng đột biến?
- Điều gì xảy ra khi một Node bị lỗi?
- Hệ thống sẽ phục hồi như thế nào?

---

# Kết luận

Một hệ thống Push-based quy mô lớn không đơn giản chỉ là:

```
WebSocket

↓

Send Message
```

Một kiến trúc Production cần biết:

- Khi nào nên Push
- Khi nào nên Pull
- Khi nào nên Fan-out
- Khi nào cần Degrade Gracefully
- Làm sao hệ thống vẫn hoạt động ổn định trong những tình huống bất thường
