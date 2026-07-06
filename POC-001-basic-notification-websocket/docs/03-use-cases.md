# 03 - Use Cases

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả các **Use Case** của POC-001.

Mục tiêu của POC là chứng minh rằng:

> Một sự kiện được tạo trên Server có thể được **Push** đến Client theo thời gian thực thông qua **WebSocket**.

Ở giai đoạn này, hệ thống chỉ tập trung vào luồng xử lý cơ bản (Happy Path).

Các trường hợp như:

- Mất kết nối
- Retry
- Replay
- Fan-out
- Multi Client
- Multi Server

không nằm trong phạm vi của POC này.

---

# 2. Actors

Trong POC-001 có hai Actor thực sự (bên ngoài hệ thống) và một thành phần hệ thống được nhắc tới trong các Use Case.

## 2.1 User

Là người sử dụng hệ thống.

Vai trò:

- Mở ứng dụng.
- Nhận Notification.

Lưu ý:

Trong POC này User không trực tiếp thao tác tạo Notification.

---

## 2.2 Notification Producer

Là thành phần tạo Notification.

Ví dụ:

- HTTP API
- Admin Tool
- Mock Service

Trong POC này, Notification Producer được mô phỏng bằng một HTTP API.

---

## 2.3 WebSocket Server (thành phần hệ thống — không phải Actor)

Là thành phần giữ kết nối với Client.

> Theo chuẩn Use Case, Actor phải nằm **ngoài** hệ thống. WebSocket Server thuộc hệ thống, được liệt kê ở đây chỉ để mô tả vai trò trong luồng xử lý.

Vai trò:

- Chấp nhận kết nối WebSocket.
- Lưu Connection.
- Push Notification.
- Đóng Connection khi cần.

---

# 3. Danh sách Use Cases

| ID | Use Case | Actor |
|----|----------|-------|
| UC-001 | Thiết lập kết nối WebSocket | User |
| UC-002 | Tạo Notification | Notification Producer |
| UC-003 | Push Notification | Hệ thống (tự động — trigger: NotificationCreated) |
| UC-004 | Nhận Notification | User |
| UC-005 | Đóng kết nối | User |

---

# UC-001 - Thiết lập kết nối WebSocket

## Mục tiêu

Thiết lập kết nối liên tục giữa Client và Server.

---

## Primary Actor

User

---

## Preconditions

- WebSocket Server đang hoạt động.
- Client có kết nối Internet.
- Client chưa kết nối WebSocket.

---

## Trigger

User mở ứng dụng.

---

## Main Flow

1. Client tạo WebSocket Connection.
2. Server nhận yêu cầu kết nối.
3. Server chấp nhận kết nối.
4. WebSocket Handshake hoàn thành.
5. Kết nối được giữ mở.
6. Client chuyển sang trạng thái Connected.

---

## Postconditions

- Một WebSocket Connection đã được thiết lập.
- Server có thể Push Notification.

---

## Alternative Flow

Không có.

---

## Exception Flow

Ngoài phạm vi POC.

Ví dụ:

- Handshake thất bại.
- Server không phản hồi.
- Timeout.

---

# UC-002 - Tạo Notification

## Mục tiêu

Tạo một Notification mới.

---

## Primary Actor

Notification Producer

---

## Preconditions

- Server đang hoạt động.

---

## Trigger

Notification Producer gửi HTTP Request.

Ví dụ:

```
POST /notifications
```

---

## Main Flow

1. HTTP Request được gửi tới Server.
2. Server nhận Request.
3. Server tạo Notification Object.
4. Notification sẵn sàng để gửi.

---

## Postconditions

- Một Notification mới được tạo trong bộ nhớ.

---

## Alternative Flow

Không có.

---

## Exception Flow

Ngoài phạm vi POC.

---

# UC-003 - Push Notification

## Mục tiêu

Server chủ động gửi Notification tới Client.

---

## Primary Actor

Hệ thống (use case tự động, không có actor bên ngoài — được kích hoạt bởi sự kiện `NotificationCreated`)

---

## Preconditions

- Đã có Notification.
- Client đang kết nối WebSocket.

---

## Trigger

Sự kiện **`NotificationCreated`** (Notification được tạo thành công).

---

## Main Flow

1. Server lấy Notification.
2. Server **broadcast** Notification tới tất cả Active Connections (POC-001 không có mapping User–Connection).
3. Client nhận Message.

---

## Postconditions

- Notification đã được gửi.

---

## Alternative Flow

Không có.

---

## Exception Flow

Không xử lý trong POC.

Ví dụ:

- Client mất kết nối.
- Gửi thất bại.

---

# UC-004 - Nhận Notification

## Mục tiêu

Client nhận Notification từ Server.

---

## Primary Actor

User

---

## Preconditions

- WebSocket đang kết nối.
- Server đã Push Notification.

---

## Trigger

Server gửi Message.

---

## Main Flow

1. Client nhận Message.
2. Client Parse JSON.
3. Client hiển thị Notification.

---

## Postconditions

Notification xuất hiện trên giao diện.

---

## Alternative Flow

Không có.

---

## Exception Flow

Không xử lý.

---

# UC-005 - Đóng kết nối

## Mục tiêu

Kết thúc WebSocket Connection.

---

## Primary Actor

User

---

## Preconditions

WebSocket đang kết nối.

---

## Trigger

User đóng ứng dụng.

Hoặc

Client chủ động Disconnect.

---

## Main Flow

1. Client gửi Close Frame.
2. Server đóng Connection.
3. Tài nguyên được giải phóng.

---

## Postconditions

Không còn WebSocket Connection.

---

## Alternative Flow

Không có.

---

## Exception Flow

Không xử lý.

---

# 4. Use Case Diagram

```text
                   +----------------+
                   |      User      |
                   +----------------+
                     |         |
                     |         |
                     |         |
         +-----------+         +------------+
         |                              |
         |                              |
         ▼                              ▼
+------------------+          +-------------------+
| UC-001           |          | UC-004            |
| Connect WS       |          | Receive           |
+------------------+          | Notification      |
                              +-------------------+
                                         ▲
                                         |
                                         |
                                 +-------------------+
                                 | UC-003            |
                                 | Push Notification |
                                 +-------------------+
                                         ▲
                                         |
                                         |
                     +-------------------+
                     |
                     |
         +------------------------+
         | Notification Producer |
         +------------------------+
                     |
                     ▼
          +----------------------+
          | UC-002               |
          | Create Notification  |
          +----------------------+

```

---

# 5. Happy Path

Toàn bộ luồng xử lý chính của POC như sau:

```text
User

↓

Mở ứng dụng

↓

Kết nối WebSocket

↓

Server giữ Connection

↓

Notification Producer

↓

POST /notifications

↓

Server tạo Notification

↓

Server Push Notification

↓

Client nhận Notification

↓

Hiển thị Notification
```

---

# 6. Những gì chưa được mô tả

Các Use Case dưới đây sẽ xuất hiện ở các POC tiếp theo:

- User Reconnect
- Retry Notification
- Replay Notification
- Fan-out Notification
- Push tới nhiều User
- Route tới nhiều WebSocket Server
- Presence Management
- Connection Registry
- Offline Notification
- Pull Notification
- Retry Strategy
- Scale Out
- Backpressure Handling

---

# 7. Kết luận

POC-001 chỉ có **5 Use Case** và tất cả đều tập trung vào mục tiêu duy nhất:

> **Chứng minh Server có thể chủ động Push Notification đến Client thông qua WebSocket.**

Các Use Case được cố ý giữ ở mức tối thiểu để dễ quan sát và dễ mở rộng ở các POC tiếp theo.

Tài liệu tiếp theo:

> **04-domain-model.md**
