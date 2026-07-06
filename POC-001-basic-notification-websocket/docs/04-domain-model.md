# 04 - Domain Model

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Sau khi đã xác định yêu cầu (Requirements) và các Use Case, bước tiếp theo là phân tích **Domain Model**.

Mục tiêu của Domain Model là xác định:

- Hệ thống có những đối tượng (Domain Objects) nào.
- Vai trò và trách nhiệm của từng đối tượng.
- Mối quan hệ giữa các đối tượng.
- Những gì thuộc Domain và những gì thuộc Infrastructure.

Trong POC-001, Domain được giữ ở mức tối thiểu để tập trung vào cơ chế Push Notification qua WebSocket.

---

# 2. Phạm vi Domain

POC này chỉ tập trung vào bài toán:

> **Server chủ động gửi một Notification đến Client đang kết nối WebSocket.**

Do đó Domain chỉ bao gồm những khái niệm cần thiết nhất.

Không bao gồm:

- Followers
- Fan-out
- Connection Registry
- Presence
- Routing
- Message Queue
- Retry
- Replay

Các khái niệm này sẽ được bổ sung ở các POC sau.

---

# 3. Domain Concepts

Domain của POC-001 bao gồm bốn khái niệm chính.

| Concept | Mô tả | Tầng |
|----------|------|------|
| User | Người sử dụng hệ thống | Domain |
| Notification | Một thông báo được gửi tới User | Domain |
| WebSocket Connection | Kết nối giữa Client và Server | Infrastructure |
| Notification Service | Thành phần điều phối tạo và gửi Notification | Application |

---

# 3.1 Bounded Context & Ubiquitous Language

Toàn bộ POC-001 nằm trong **một Bounded Context duy nhất: Notification Context**. Các POC sau có thể tách context mới (Presence Context ở POC-004, Delivery Context ở POC-007) — khi đó Context Map sẽ được lập ở cấp dự án.

Bảng thuật ngữ chuẩn, dùng thống nhất trong **tất cả tài liệu và source code**:

| Thuật ngữ | Định nghĩa |
|-----------|-----------|
| Notification | Thông báo gửi từ hệ thống tới User. Entity, `id` là UUID string |
| User | Người nhận Notification. Trong POC-001 chưa gắn với Connection |
| Notification Producer | Actor bên ngoài tạo Notification (qua REST API) |
| Notification Service | Application Service điều phối việc tạo và gửi Notification |
| WebSocket Server | Endpoint/process tiếp nhận WebSocket Connection |
| WebSocket Manager | Component bên trong WebSocket Server: quản lý Active Connections và push |
| Active Connection | WebSocket Connection đang mở, lưu in-memory |
| NotificationCreated | Sự kiện "một Notification vừa được tạo" — trigger của việc push |
| Broadcast | Gửi một Notification tới tất cả Active Connections (cách giao duy nhất của POC-001) |
| At-most-once | Delivery semantics của POC-001: gửi tối đa một lần, không retry |

---

# 4. Domain Entities và Infrastructure Objects

## 4.1 User

### Mô tả

Đại diện cho người sử dụng hệ thống.

Trong POC này User chỉ có một vai trò duy nhất:

> Nhận Notification.

### Thuộc tính

| Field | Kiểu dữ liệu | Mô tả |
|--------|-------------|------|
| id | UUID / String | Định danh User |
| username | String | Tên hiển thị |

### Trách nhiệm

- Kết nối WebSocket.
- Nhận Notification.

### Không chịu trách nhiệm

- Gửi Notification.
- Quản lý Connection.
- Fan-out.

### Lưu ý quan trọng cho POC-001

POC-001 **không có mapping giữa User và Connection** (Connection Registry thuộc POC-004), nên hệ thống không thể nhắm tới một User cụ thể. Mọi Notification được **broadcast tới tất cả Active Connections**. User vì vậy chỉ là ngữ cảnh trong model; định danh người nhận (`recipientId`) sẽ được đưa vào Notification từ POC-002 (Fan-out).

---

## 4.2 Notification

### Mô tả

Đại diện cho một thông báo được gửi từ Server tới Client.

Notification là đối tượng trung tâm của POC này.

### Thuộc tính

| Field | Kiểu dữ liệu | Mô tả |
|--------|-------------|------|
| id | UUID | Định danh Notification |
| message | String | Nội dung thông báo |
| createdAt | Timestamp | Thời điểm tạo |

Ví dụ:

```json
{
  "id": "notification-001",
  "message": "Có bài viết mới",
  "createdAt": "2026-07-06T10:00:00Z"
}
```

### Trách nhiệm

- Chứa dữ liệu Notification.
- Được truyền giữa các thành phần của hệ thống.

### Invariant

- `message` không được rỗng.

Invariant này được đảm bảo **ngay tại thời điểm tạo** (constructor/factory): không thể tồn tại một Notification không hợp lệ trong hệ thống. Tầng API chỉ dịch lỗi vi phạm invariant thành `400 Bad Request`.

Notification **không biết**:

- Ai sẽ nhận.
- Gửi bằng giao thức nào.
- Khi nào được gửi.

---

## 4.3 WebSocket Connection (Infrastructure)

### Mô tả

Đại diện cho kết nối đang mở giữa Client và Server.

**Lưu ý:** WebSocket Connection **không phải Domain Entity** (nhất quán với mục 9). Ở góc nhìn domain, nó chỉ là một *kênh giao* (delivery channel); WebSocket là hiện thực cụ thể thuộc tầng Infrastructure. Nó được mô tả ở đây vì là đối tượng runtime quan trọng của POC.

Trong POC này chỉ có một Connection.

### Thuộc tính

| Field | Kiểu dữ liệu | Mô tả |
|--------|-------------|------|
| connectionId | String | Định danh kết nối |
| status | Enum | Connected / Closed |

### Trách nhiệm

- Duy trì kết nối.
- Gửi Message tới Client.

Connection **không biết**:

- Notification được tạo từ đâu.
- Fan-out.
- Retry.
- Replay.

---

# 5. Application Services

## Notification Service

### Mô tả

Notification Service là một **Application Service** — thành phần điều phối (Coordinator) của Use Case.

Theo DDD, đây **không phải Domain Service**: nó không chứa business logic riêng, chỉ điều phối luồng "nhận yêu cầu → tạo Notification → chuyển cho WebSocket Manager". Domain Service thực sự sẽ xuất hiện khi có nghiệp vụ không thuộc về Entity/Value Object nào — ví dụ Fan-out Strategy ở POC-002.

### Trách nhiệm

- Tạo Notification.
- Nhận yêu cầu gửi Notification.
- Chuyển Notification tới WebSocket Server.

Notification Service không lưu Notification.

Notification Service không quản lý Connection.

Notification Service không quản lý User.

---

# 6. Quan hệ giữa các Domain Objects

```text
+---------+
|  User   |
+---------+
     │
     │ nhận
     ▼
+------------------+
| Notification     |
+------------------+
          ▲
          │ tạo
          │
+----------------------+
| Notification Service |
+----------------------+
          │
          │ gửi
          ▼
+----------------------+
| WebSocket Connection |
+----------------------+
```

---

# 7. Aggregate Boundary

POC-001 chưa đủ phức tạp để cần Aggregate.

Mỗi Entity hoạt động độc lập.

Do đó:

- Không sử dụng Aggregate Root.
- Không sử dụng Repository.
- Không sử dụng Domain Events.

Các khái niệm này sẽ xuất hiện khi hệ thống bắt đầu mở rộng.

---

# 8. Domain Rules

POC này có rất ít Business Rules.

## Rule 1

Một Notification chỉ được tạo khi có một Event từ Notification Producer.

Sự kiện này được gọi tên trong Ubiquitous Language là **`NotificationCreated`**. Trong POC-001 nó được hiện thực bằng lời gọi hàm trực tiếp; các POC sau sẽ chuyển thành Domain Event thật sự trên Message Broker.

---

## Rule 2

Notification chỉ được gửi khi có WebSocket Connection đang mở.

---

## Rule 3

Nếu không có Connection thì Notification sẽ không được gửi.

Trong POC này Notification cũng sẽ không được lưu.

---

## Rule 4

Một Notification chỉ được gửi **tối đa một lần** — delivery semantics của POC-001 là **at-most-once**.

Không Retry.

Không Replay.

POC-005 sẽ nâng cấp lên **at-least-once** với ACK và Replay Buffer.

---

# 9. Domain Boundaries

## Thuộc Domain

- User
- Notification

---

## Thuộc Application

- Notification Service (điều phối Use Case, không chứa business logic riêng)

---

## Thuộc Infrastructure

- HTTP API
- WebSocket Protocol
- TCP
- JSON Serialization

Điều này rất quan trọng.

Ví dụ:

Notification là Domain.

WebSocket chỉ là cách vận chuyển Notification.

Nếu sau này thay WebSocket bằng:

- SSE
- MQTT
- gRPC Streaming

thì Domain gần như không thay đổi.

---

# 10. Domain Lifecycle

Một Notification trong POC-001 đi qua luồng sau:

```text
Created

↓

Pushed

↓

Destroyed
```

**Lưu ý:** đây là **luồng dữ liệu**, không phải state machine — Notification trong POC-001 **không có field `status`** và hệ thống không theo dõi trạng thái giao hàng (không Delivery Tracking). Trạng thái Delivered/Failed cùng field `status` sẽ xuất hiện ở POC-005 (thống nhất với 08-data-model, mục 10).

Chưa có:

- Queued
- Retried
- Buffered
- Failed
- Expired

---

# 11. Những gì chưa xuất hiện

Các Domain dưới đây sẽ được bổ sung trong các POC tiếp theo.

## POC-002

- Followers
- Fan-out Job
- Delivery Task

---

## POC-003

- Feed
- Push Strategy
- Pull Strategy

---

## POC-004

- Connection Registry
- Session
- Presence
- Routing

---

## POC-005

- Replay Buffer
- Sequence ID
- Delivery Status

---

## POC-006

- Delivery Queue
- Rate Limiter
- Backpressure Controller

---

## POC-007

- Cluster
- Broker
- Gateway
- Monitoring
- Metrics
- Health Check

---

# 12. Kết luận

POC-001 cố ý giữ Domain ở mức đơn giản nhất.

Toàn bộ Domain chỉ xoay quanh bốn khái niệm:

- User
- Notification
- WebSocket Connection
- Notification Service

Điều này giúp tập trung vào mục tiêu chính của POC:

> **Hiểu cách một Notification được tạo và được Push tới Client thông qua WebSocket.**

Mọi khái niệm liên quan đến Scalability, Reliability và Distributed System sẽ được bổ sung dần ở các POC tiếp theo, tránh đưa quá nhiều độ phức tạp ngay từ đầu.
