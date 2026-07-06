# 08 - Data Model

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả mô hình dữ liệu (Data Model) của POC-001.

Mục tiêu của POC không phải là thiết kế Database mà là hiểu:

- Hệ thống đang quản lý những dữ liệu gì.
- Dữ liệu được tạo ra ở đâu.
- Dữ liệu được truyền giữa các thành phần như thế nào.
- Dữ liệu tồn tại bao lâu.

Trong POC-001, toàn bộ dữ liệu đều được lưu trong **Memory (RAM)**.

Không có Database.

Không có Cache.

Không có Message Queue.

---

# 2. Data Overview

Hệ thống chỉ quản lý hai loại dữ liệu.

| Data | Mô tả | Lưu ở đâu |
|-------|--------|-----------|
| Notification | Thông báo được tạo | Memory |
| WebSocket Connection | Kết nối đang hoạt động | Memory |

---

# 3. Data Lifecycle

## Notification

```text
HTTP Request

↓

Notification Object

↓

Serialize JSON

↓

Push WebSocket

↓

Destroyed
```

Notification chỉ tồn tại trong thời gian rất ngắn.

Sau khi gửi thành công:

- Không lưu Database.
- Không Replay.
- Không Retry.

---

## WebSocket Connection

```text
Client Connect

↓

Connection Created

↓

Waiting

↓

Push Notification

↓

Waiting

↓

Client Disconnect

↓

Connection Removed
```

Connection tồn tại cho đến khi Client ngắt kết nối.

---

# 4. Runtime Data Objects

> Notification thuộc tầng **Domain**; WebSocket Connection thuộc tầng **Infrastructure** (xem 04-domain-model, mục 9).

## 4.1 Notification

### Mô tả

Đây là dữ liệu trung tâm của POC.

### Structure

| Field | Type | Required | Description |
|---------|------|----------|-------------|
| id | String | Yes | Notification ID |
| message | String | Yes | Nội dung |
| createdAt | Timestamp | Yes | Thời gian tạo |

Ví dụ:

```json
{
    "id": "notification-001",
    "message": "Có bài viết mới",
    "createdAt": "2026-07-06T10:00:00Z"
}
```

---

## 4.2 WebSocket Connection

### Mô tả

Đại diện cho một kết nối đang mở.

### Structure

| Field | Type | Description |
|---------|------|-------------|
| connectionId | String | Định danh Connection |
| status | Enum | Connected / Closed |

Ví dụ:

```text
Connection

connectionId = ws-001

status = CONNECTED
```

---

# 5. Runtime Data

Trong POC này toàn bộ dữ liệu đều nằm trong bộ nhớ.

Ví dụ:

```text
Memory

├── Active Connections
│
│     ws-001
│
├── Notification Object
│
│     notification-001
│
└── WebSocket Server
```

Không có dữ liệu được ghi xuống ổ đĩa.

---

# 6. Data Flow

```text
POST /notifications

↓

Create Notification

↓

Notification Object

↓

Serialize JSON

↓

WebSocket

↓

Client
```

---

# 7. JSON Payload

Trên WebSocket, mọi message được bọc trong một **Envelope** có field `type` để Client phân biệt loại message (chuẩn bị cho ACK/Replay/Presence ở các POC sau, tránh breaking change):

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

POC-001 chỉ có một `type` duy nhất: `notification`.

---

# 8. Serialization

Trong POC này:

```
Notification Object

↓

Envelope JSON { type, data }

↓

WebSocket Frame

↓

Client

↓

Envelope JSON { type, data }

↓

Notification Object
```

Chỉ sử dụng JSON.

Không hỗ trợ:

- Protocol Buffers
- Avro
- MessagePack
- CBOR

---

# 9. Data Ownership

| Data | Owner |
|-------|-------|
| Notification | Notification Service |
| WebSocket Connection | WebSocket Manager |

Mỗi thành phần chỉ quản lý dữ liệu thuộc trách nhiệm của mình.

---

# 10. Data State

## Notification

```text
Created

↓

Pushed

↓

Destroyed
```

Đây là **luồng dữ liệu**, không phải state machine — Notification không có field `status` trong POC-001. Trạng thái giao hàng (Delivered/Failed) xuất hiện ở POC-005 (thống nhất với 04-domain-model, mục 10).

---

## Connection

```text
Created

↓

Connected

↓

Waiting

↓

Closed

↓

Removed
```

---

# 11. Data Validation

## Notification

| Field | Rule |
|---------|------|
| id | Không được rỗng |
| message | Không được rỗng |
| createdAt | Phải là Timestamp hợp lệ |

Các rule này là **domain invariant** — được đảm bảo tại constructor/factory khi tạo Notification, không phải chỉ validate ở tầng API (xem 04-domain-model, mục 4.2).

---

## Connection

| Field | Rule |
|---------|------|
| connectionId | Không được rỗng |
| status | Phải thuộc Enum |

---

# 12. Data Storage

POC-001 không sử dụng hệ quản trị dữ liệu.

| Thành phần | Sử dụng |
|------------|----------|
| MySQL | ❌ |
| PostgreSQL | ❌ |
| MongoDB | ❌ |
| Redis | ❌ |
| Kafka | ❌ |
| RabbitMQ | ❌ |
| File System | ❌ |

Toàn bộ dữ liệu chỉ tồn tại trong RAM.

---

# 13. Data Limitations

Mô hình dữ liệu hiện tại có nhiều hạn chế.

Ví dụ:

- Notification mất sau khi gửi.
- Restart Server sẽ mất toàn bộ dữ liệu.
- Không thể Replay.
- Không Retry.
- Không hỗ trợ Offline User.
- Không lưu lịch sử Notification.
- Không theo dõi Delivery Status.

Đây là những vấn đề sẽ được giải quyết trong các POC tiếp theo.

---

# 14. Data Evolution

Data Model sẽ phát triển theo từng POC.

## POC-002

Bổ sung:

- Followers
- Fan-out Task
- Delivery Task

---

## POC-003

Bổ sung:

- Feed
- Push Strategy
- Pull Strategy

---

## POC-004

Bổ sung:

- User Session
- Connection Registry
- Presence

---

## POC-005

Bổ sung:

- Replay Buffer
- Sequence ID
- Delivery Status

---

## POC-006

Bổ sung:

- Delivery Queue
- Rate Limit Counter
- Queue Metrics

---

## POC-007

Bổ sung:

- Event Log
- Kafka Message
- Redis Channel
- Cluster Metadata
- Monitoring Metrics

---

# 15. Kết luận

POC-001 có mô hình dữ liệu tối giản với chỉ hai đối tượng chính:

- **Notification**: dữ liệu nghiệp vụ được tạo và gửi đến Client.
- **WebSocket Connection**: trạng thái kết nối giữa Client và Server.

Tất cả dữ liệu đều chỉ tồn tại trong **Memory**, không được lưu trữ lâu dài. Điều này giúp POC tập trung vào việc hiểu luồng dữ liệu của một hệ thống Push Notification cơ bản, trước khi bổ sung các yêu cầu về lưu trữ, độ tin cậy và khả năng mở rộng trong các POC tiếp theo.
