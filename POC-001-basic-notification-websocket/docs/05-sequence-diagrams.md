# 05 - Sequence Diagrams

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả các **Sequence Diagram** của POC-001.

Mục tiêu là mô tả chính xác luồng tương tác giữa các thành phần trong hệ thống theo trình tự thời gian.

POC-001 chỉ tập trung vào **Happy Path**.

Các trường hợp như:

- Retry
- Replay
- Reconnect
- Multi Server
- Fan-out
- Routing
- Failure Recovery

không nằm trong phạm vi của tài liệu này.

---

# 2. Thành phần tham gia

Trong POC này có một Actor bên ngoài và bốn thành phần chính.

| Thành phần | Vai trò |
|------------|---------|
| Notification Producer | Actor bên ngoài tạo Notification (không phải User) |
| Client | Ứng dụng nhận Notification |
| Notification API | Tiếp nhận yêu cầu tạo Notification |
| Notification Service | Tạo Notification (Application Service) |
| WebSocket Server | Push Notification tới Client |

---

# 3. Sequence 1 - Thiết lập WebSocket Connection

## Mục đích

Thiết lập kết nối lâu dài giữa Client và Server.

## Sequence Diagram

```mermaid
sequenceDiagram

participant C as Client
participant WS as WebSocket Server

C->>WS: WebSocket Handshake Request

WS-->>C: HTTP 101 Switching Protocols

WS->>WS: Tạo Connection

WS-->>C: Connection Established
```

## Giải thích

1. Client gửi yêu cầu nâng cấp kết nối từ HTTP sang WebSocket.
2. Server chấp nhận kết nối.
3. Server tạo một WebSocket Connection.
4. Hai bên giữ kết nối mở.

Kết quả:

Server đã sẵn sàng Push dữ liệu đến Client.

---

# 4. Sequence 2 - Tạo Notification

## Mục đích

Tạo một Notification mới.

## Sequence Diagram

```mermaid
sequenceDiagram

participant Producer as Notification Producer
participant API as Notification API
participant Service as Notification Service

Producer->>API: POST /notifications

API->>Service: Create Notification

Service-->>API: Notification Created

API-->>Producer: HTTP 201 Created
```

## Giải thích

Notification Producer gửi yêu cầu tạo Notification.

Notification Service tạo Notification trong bộ nhớ và trả kết quả thành công.

Ở bước này Notification vẫn chưa được gửi đến Client.

**Quan trọng:** `201 Created` chỉ xác nhận Notification **đã được tạo**, không xác nhận **đã được giao**. Việc push diễn ra bất đồng bộ (fire-and-forget) sau khi tạo — xem Sequence 3.

---

# 5. Sequence 3 - Push Notification

## Mục đích

Server chủ động gửi Notification tới Client.

## Sequence Diagram

```mermaid
sequenceDiagram

participant Service as Notification Service
participant WS as WebSocket Server
participant Client

Service->>WS: Push(Notification)

WS->>Client: Notification JSON

Client-->>Client: Hiển thị Notification
```

## Giải thích

Sau khi Notification được tạo:

1. Notification Service yêu cầu WebSocket Server gửi Notification.
2. WebSocket Server broadcast qua các Connection đang mở.
3. Client nhận Notification.
4. Notification được hiển thị ngay lập tức.

Lời gọi `Push(Notification)` là **one-way (fire-and-forget)**: Notification Service không chờ và không biết kết quả giao hàng — delivery semantics **at-most-once**. Đây chính là điểm nối (seam) sẽ được thay bằng Message Broker ở POC-007 mà không đổi thiết kế (xem 06-architecture, Decision 6).

---

# 6. Sequence 4 - Happy Path

Đây là toàn bộ luồng xử lý của POC.

```mermaid
sequenceDiagram

participant User
participant Client
participant Producer as Notification Producer
participant API
participant Service
participant WS

User->>Client: Mở ứng dụng

Client->>WS: WebSocket Handshake

WS-->>Client: Connected

Producer->>API: POST /notifications

API->>Service: Create Notification

API-->>Producer: 201 Created

Service->>WS: Push Notification (async, fire-and-forget)

WS->>Client: Notification

Client-->>User: Hiển thị Notification
```

**Lưu ý:** người tạo Notification là **Notification Producer**, không phải User (xem 03-use-cases, mục 2.1 — User không trực tiếp tạo Notification). Response `201 Created` được trả **độc lập** với việc push.

---

# 7. Timeline

```text
Client
│
├─────────────── Connect WebSocket ────────────────►
│
│  (Idle)
│
│◄──────────── Notification ───────────────────────
│
│
└──────────── Hiển thị Notification ──────────────►
```

---

# 8. Trạng thái của Connection

```text
Disconnected

↓

Connecting

↓

Connected

↓

Waiting

↓

Receiving Notification

↓

Waiting

↓

Disconnected
```

POC này chỉ mô tả trạng thái bình thường.

Không xét:

- Timeout
- Broken Connection
- Reconnect

---

# 9. Luồng dữ liệu

```text
POST /notifications

↓

Notification API

↓

Notification Service

↓

Notification Object

↓

WebSocket Server

↓

JSON Message

↓

Client
```

Notification chỉ đi theo một chiều:

```
Server

↓

Client
```

Client không gửi Message qua WebSocket trong POC này.

---

# 10. Điều chưa được mô tả

Các Sequence dưới đây sẽ được bổ sung ở các POC tiếp theo.

## POC-002

- Fan-out Notification
- Push nhiều User
- Batch Delivery

---

## POC-003

- Push-on-Write
- Pull-on-Read

---

## POC-004

- Connection Registry Lookup
- Presence Update
- Routing tới nhiều WebSocket Server

---

## POC-005

- Retry Flow
- Replay Flow
- Reconnect Flow

---

## POC-006

- Queue Full
- Rate Limiting
- Backpressure

---

## POC-007

- Kafka Publish
- Redis Pub/Sub
- Distributed Routing
- Multi Node Delivery
- Failure Recovery

---

# 11. Kết luận

POC-001 chỉ có ba Sequence quan trọng:

1. Thiết lập WebSocket Connection.
2. Tạo Notification.
3. Push Notification.

Ba Sequence này ghép lại tạo thành **Happy Path** của toàn bộ hệ thống.

Tài liệu tiếp theo:

> **06-architecture.md**
