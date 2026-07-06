# 07 - API Design

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả thiết kế API của POC-001.

POC chỉ gồm hai cơ chế giao tiếp:

- REST API
- WebSocket

Trong đó:

- REST API dùng để tạo Notification.
- WebSocket dùng để Push Notification tới Client.

Đây là mô hình rất phổ biến trong các hệ thống Realtime.

```
           HTTP

Create Notification

        │

        ▼

Notification Service

        │

        ▼

     WebSocket

        │

        ▼

      Client
```

---

# 2. Design Principles

POC-001 tuân theo các nguyên tắc sau.

## Simple

API càng đơn giản càng tốt.

---

## Stateless HTTP

REST API không lưu trạng thái.

Mỗi Request hoàn toàn độc lập.

---

## Stateful WebSocket

Sau khi kết nối thành công, WebSocket sẽ giữ kết nối liên tục.

---

## JSON Only

Toàn bộ Request và Response sử dụng JSON.

---

# 3. REST API

POC có hai REST endpoint.

| Method | Endpoint | Mô tả |
|----------|----------|--------|
| POST | /notifications | Tạo Notification |
| GET | /health | Liveness check tối thiểu |
| GET | / | Serve client demo (static HTML+JS, phục vụ NFR-006: mọi thứ chạy từ một container) |

---

# 4. POST /notifications

## Mục đích

Tạo một Notification mới.

Sau khi Notification được tạo thành công, Server sẽ Push tới Client thông qua WebSocket.

---

## Request

```http
POST /notifications
Content-Type: application/json
```

### Body

```json
{
  "message": "Có bài viết mới"
}
```

---

## Validation Rules

| Field | Required | Rule |
|---------|----------|------|
| message | Yes | Không được rỗng |

---

## Response

```http
HTTP/1.1 201 Created
```

```json
{
  "id": "notification-001",
  "message": "Có bài viết mới",
  "createdAt": "2026-07-06T10:00:00Z"
}
```

**Semantics:** `201 Created` = Notification **đã được tạo**, **không** đảm bảo đã giao tới Client. Push diễn ra bất đồng bộ sau response (delivery: at-most-once).

---

# 5. Error Response

Ví dụ Request không hợp lệ.

```http
HTTP/1.1 400 Bad Request
```

```json
{
    "error": "MESSAGE_REQUIRED"
}
```

POC không xử lý thêm các lỗi khác.

---

# 5.1 GET /health

Liveness endpoint tối thiểu — xác nhận tiến trình còn sống. Được dùng làm **Docker healthcheck** trong docker-compose (xem 06-architecture, Decision 8). Đây **không phải** Monitoring (Metrics/Dashboard vẫn out of scope).

```http
HTTP/1.1 200 OK
```

```json
{ "status": "ok" }
```

---

# 6. WebSocket API

POC chỉ sử dụng WebSocket để Server Push dữ liệu.

Client không gửi Message.

Đặc tính giao tiếp: **one-way** (Server → Client), **at-most-once** (không ACK, không retry — nâng cấp ở POC-005).

---

## WebSocket Endpoint

```
ws://localhost:8080/ws
```

Port đọc từ biến môi trường (`PORT`), mặc định `8080` — externalized configuration tối thiểu.

---

## Connection Flow

```
Client

↓

HTTP Upgrade

↓

WebSocket Handshake

↓

Connection Established

↓

Waiting Notification
```

---

# 7. WebSocket Message

Mọi message trên WebSocket được bọc trong một **Envelope** với field `type` làm discriminator.

Lý do: POC-004/005 sẽ bổ sung các loại message mới (presence, ack, replay...). Có `type` ngay từ đầu giúp client không gặp breaking change — chi phí hiện tại chỉ là một field.

Ví dụ:

```json
{
    "type": "notification",
    "data": {
        "id": "notification-001",
        "message": "Có bài viết mới",
        "createdAt": "2026-07-06T10:00:00Z"
    }
}
```

POC-001 chỉ có một `type`: `notification`.

---

# 8. Message Schema

## Envelope

| Field | Type | Required | Description |
|---------|------|----------|-------------|
| type | String | Yes | Loại message. POC-001: luôn là `notification` |
| data | Object | Yes | Payload tương ứng với `type` |

## data (type = `notification`)

| Field | Type | Required | Description |
|---------|------|----------|-------------|
| id | String (UUID) | Yes | Notification ID |
| message | String | Yes | Nội dung Notification |
| createdAt | String (ISO-8601) | Yes | Thời gian tạo |

---

# 9. Message Flow

```
POST /notifications

↓

Notification API

↓

Notification Service

↓

WebSocket

↓

Client
```

---

# 10. API Sequence

## REST

```
POST /notifications

↓

201 Created
```

---

## WebSocket

```
Connect

↓

Keep Connection

↓

Receive Notification

↓

Receive Notification

↓

Receive Notification

↓

Disconnect
```

---

# 11. API Contract

## Request

```typescript
interface CreateNotificationRequest {
    message: string;
}
```

---

## Response

```typescript
interface NotificationResponse {
    id: string;
    message: string;
    createdAt: string;
}
```

---

## WebSocket Payload

```typescript
interface WebSocketEnvelope {
    type: "notification";           // POC sau: "ack" | "presence" | "replay" | ...
    data: NotificationMessage;
}

interface NotificationMessage {
    id: string;
    message: string;
    createdAt: string;
}
```

---

# 12. HTTP Status Codes

| Status | Ý nghĩa |
|----------|---------|
| 200 | /health OK |
| 201 | Notification được tạo (không đồng nghĩa đã giao) |
| 400 | Request không hợp lệ |

POC không xử lý:

- 401
- 403
- 404
- 409
- 500

---

# 13. Out of Scope

POC không hỗ trợ:

- Authentication
- Authorization
- JWT
- OAuth2
- Refresh Token
- API Versioning
- Pagination
- Batch API
- WebSocket Authentication
- Các WebSocket Event Type khác ngoài `notification` (Envelope đã sẵn sàng cho việc này — xem mục 7)
- ACK Message
- Retry
- Replay

Các nội dung này sẽ được bổ sung trong các POC tiếp theo.

---

# 14. API Evolution

Kiến trúc API sẽ được mở rộng theo từng POC.

## POC-002

REST API gần như giữ nguyên.

WebSocket bắt đầu Push cho nhiều User.

---

## POC-003

Bổ sung API phục vụ Pull Notification.

Ví dụ:

```
GET /notifications
```

---

## POC-004

Bổ sung:

- Connection API
- Presence API

---

## POC-005

Bổ sung:

- Replay API
- ACK API
- Resume API

---

## POC-006

Bổ sung:

- Rate Limit
- Queue Status

---

## POC-007

Bổ sung:

- Cluster Gateway
- Broker Event
- Internal APIs
- Admin APIs
- Monitoring APIs

---

# 15. Kết luận

POC-001 chỉ sử dụng hai phương thức giao tiếp:

**REST API**

- Tạo Notification.

**WebSocket**

- Push Notification.

Thiết kế này giúp tách biệt rõ:

- HTTP chịu trách nhiệm **tạo dữ liệu**.
- WebSocket chịu trách nhiệm **phân phối dữ liệu theo thời gian thực**.

Đây cũng là nền tảng để mở rộng dần sang các POC tiếp theo mà không cần thay đổi API hiện có.
