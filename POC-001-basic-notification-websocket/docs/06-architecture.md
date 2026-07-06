# 06 - Architecture

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả kiến trúc (Architecture) của POC-001.

Đây là phiên bản kiến trúc đơn giản nhất của toàn bộ series.

Mục tiêu không phải xây dựng một hệ thống có khả năng mở rộng lớn, mà là xây dựng một kiến trúc tối thiểu để hiểu được:

- Notification được tạo ở đâu.
- Notification được gửi như thế nào.
- WebSocket đóng vai trò gì.
- Server Push Notification tới Client bằng cách nào.

---

# 2. Mục tiêu kiến trúc

Kiến trúc của POC này phải đáp ứng các mục tiêu sau:

- Đơn giản.
- Dễ hiểu.
- Ít thành phần.
- Dễ triển khai.
- Dễ mở rộng cho các POC tiếp theo.

Không tối ưu cho:

- Hiệu năng.
- Khả năng mở rộng.
- High Availability.
- Fault Tolerance.

---

# 3. Kiến trúc tổng thể

Toàn bộ hệ thống chỉ bao gồm bốn thành phần.

```text
                HTTP
                 │
                 ▼
      +-----------------------+
      | Notification API      |
      +-----------------------+
                 │
                 ▼
      +-----------------------+
      | Notification Service  |
      +-----------------------+
                 │
                 ▼
      +-----------------------+
      | WebSocket Server      |
      +-----------------------+
                 │
        WebSocket Connection
                 │
                 ▼
              Client
```

---

# 4. Context Diagram

```text
                   +-------------------+
                   | Notification      |
                   | Producer          |
                   +---------+---------+
                             |
                         HTTP Request
                             |
                             ▼
+------------------------------------------------------+
|                                                      |
|          Push Notification System (POC-001)          |
|                                                      |
|  +----------------+    +--------------------------+  |
|  | Notification   | -> | Notification Service     |  |
|  | API            |    +------------+-------------+  |
|  +----------------+                 |                |
|                                     |                |
|                          Push Notification           |
|                                     |                |
|                          +----------v-----------+    |
|                          | WebSocket Server     |    |
|                          +----------+-----------+    |
|                                     |                |
+-------------------------------------|----------------+
                                      |
                                 WebSocket
                                      |
                                      ▼
                               +-------------+
                               |   Client    |
                               +-------------+
```

---

# 5. Container View

Trong POC này toàn bộ hệ thống chạy trên **một tiến trình (Single Process).**

```text
+------------------------------------------------------+
|                  Notification Server                 |
|                                                      |
|  +-------------------------------+                   |
|  | REST API                      |                   |
|  +-------------------------------+                   |
|                                                      |
|  +-------------------------------+                   |
|  | Notification Service          |                   |
|  +-------------------------------+                   |
|                                                      |
|  +-------------------------------+                   |
|  | WebSocket Server              |                   |
|  +-------------------------------+                   |
|                                                      |
+------------------------------------------------------+

                    ▲

                    │ WebSocket

                    ▼

             Browser / Client
```

Toàn bộ tiến trình được đóng gói trong **một Docker container**, khởi chạy bằng **Docker Compose** (xem Decision 8).

Chưa có:

- Nhiều application container
- Microservices
- Kubernetes
- Load Balancer

---

# 6. Component Diagram

```text
+------------------------------------------------+

              Notification Server

+------------------------------------------------+

      +-----------------------------+
      | Notification API            |
      +-------------+---------------+
                    |
                    |
                    ▼
      +-----------------------------+
      | Notification Service        |
      +-------------+---------------+
                    |
                    |
                    ▼
      +-----------------------------+
      | WebSocket Manager           |
      +-------------+---------------+
                    |
                    |
                    ▼
      +-----------------------------+
      | Active Connection           |
      +-----------------------------+

```

---

# 7. Thành phần kiến trúc

## 7.1 Notification API

### Trách nhiệm

- Nhận HTTP Request.
- Validate Request.
- Gọi Notification Service.

### Không chịu trách nhiệm

- Push Notification.
- Quản lý WebSocket.
- Lưu Connection.

---

## 7.2 Notification Service (Application Service)

### Trách nhiệm

- Tạo Notification (đảm bảo domain invariant khi tạo).
- Điều phối quá trình gửi Notification.

### Không chịu trách nhiệm

- Quản lý WebSocket.
- Quản lý Connection.
- Serialize JSON.

---

## 7.3 WebSocket Manager

### Trách nhiệm

- Quản lý Connection.
- Push Notification.
- Đóng Connection.

### Không chịu trách nhiệm

- Sinh Notification.
- Xử lý Business Logic.

---

## 7.4 Active Connection

Đại diện cho Connection đang mở.

Trong POC này:

```
1 User

↓

1 Connection
```

Đây chỉ là một Collection nằm trong bộ nhớ (In-memory).

---

# 8. Luồng xử lý

```text
POST /notifications

↓

Notification API

↓

Notification Service

↓

WebSocket Manager

↓

WebSocket Connection

↓

Client
```

Notification chỉ đi theo một chiều.

```
Server

↓

Client
```

Lời gọi Notification Service → WebSocket Manager là **one-way, fire-and-forget** (xem Decision 6).

---

# 9. Thiết kế dữ liệu

POC này không sử dụng Database.

Notification được tạo trong bộ nhớ.

```text
HTTP Request

↓

Notification Object

↓

JSON

↓

WebSocket

↓

Client
```

---

# 10. Quyết định kiến trúc

## Decision 1

### Chọn Monolith

Lý do:

- Đơn giản.
- Dễ Debug.
- Phù hợp POC.

---

## Decision 2

### Chọn WebSocket

Lý do:

- Kết nối liên tục.
- Server chủ động Push.
- Độ trễ thấp.

---

## Decision 3

### Không dùng Database

Lý do:

Database không liên quan tới mục tiêu của POC.

Mục tiêu là:

> Hiểu cơ chế Push Notification.

---

## Decision 4

### Không dùng Message Broker

Không sử dụng:

- Kafka
- RabbitMQ
- Redis Pub/Sub

Lý do:

Chỉ có một Server.

Không có Fan-out.

---

## Decision 5

### Không dùng Queue

Notification được gửi ngay sau khi được tạo.

Không có hàng đợi trung gian.

---

## Decision 6

### Giao tiếp nội bộ một chiều (Fire-and-forget)

Interface giữa Notification Service và WebSocket Manager là **one-way**: Service yêu cầu push và không chờ kết quả giao hàng.

Lý do:

- Định nghĩa rõ delivery semantics của POC-001: **at-most-once**.
- `201 Created` không phụ thuộc kết quả push (tạo ≠ giao).
- Đây là seam để POC-007 thay lời gọi in-process bằng Message Broker mà không đổi thiết kế.

---

## Decision 7

### Tech Stack (Accepted — 2026-07-06)

| Thành phần | Lựa chọn | Lý do |
|------------|----------|-------|
| Ngôn ngữ | **Go 1.26.4** (stable mới nhất) | Goroutine phù hợp bài toán connection-heavy; single binary; dùng chung cho cả series |
| REST API | **net/http** (stdlib) | Method routing có sẵn từ 1.22; không thêm framework — khớp NFR-004 (đơn giản, dễ đọc) |
| WebSocket | **gorilla/websocket v1.5.3** (release mới nhất) | Phổ biến nhất, nhiều tài liệu; đủ cho mọi POC |
| Client Demo | HTML + JavaScript thuần | Chỉ cần `new WebSocket()` + render, không cần build tool |
| Testing | `go test` + script bash (E2E) | Xem 09-implementation-plan, Task 6.4 |
| Đóng gói & chạy | **Docker + Docker Compose** | Chuẩn hóa môi trường cho mọi POC — xem Decision 8 |

**Chính sách version:** luôn dùng bản **stable mới nhất** tại thời điểm implement từng POC — kiểm tra lại trước mỗi POC, pin version cụ thể trong `go.mod`. Đã xác nhận ngày 2026-07-06: Go 1.26.4 (tags chính thức của golang/go — lưu ý endpoint go.dev/VERSION trả cache cũ 1.26.2), gorilla/websocket v1.5.3 (GitHub releases).

**Vendoring:** dependency được vendor vào `vendor/` (tương đương `go mod vendor`) → build hermetic, tái lập 100%, Docker build không cần network/proxy. `go.sum` sẽ được sinh khi chạy `go mod tidy` (không bắt buộc ở vendor mode).

**Trạng thái:** Accepted. Các lựa chọn thay thế đã cân nhắc: Node.js + TypeScript, Python (FastAPI), Java (Spring Boot) — bị loại vì hiệu năng connection-heavy hoặc độ phức tạp không cần thiết cho POC; coder/websocket, Gin — bị loại để giữ dependency tối thiểu.

---

## Decision 8

### Docker + Docker Compose cho mọi POC (Accepted — 2026-07-06)

Mọi POC (001 → 007) đều được đóng gói bằng **Docker** và khởi chạy bằng **Docker Compose**.

Lý do:

- Môi trường chạy đồng nhất, tái lập được xuyên suốt series.
- POC sau thêm thành phần (Redis, Kafka, nhiều WebSocket Server...) chỉ là thêm service vào Compose file — cách vận hành không đổi.
- `GET /health` (07-api-design, mục 5.1) được dùng làm Docker healthcheck ngay từ POC-001.

Quy ước:

- **Dockerfile multi-stage**: stage build dùng image `golang` bản mới nhất (hiện tại 1.26.4-alpine), stage runtime dùng base image tối giản (alpine:3.24.1), binary static.
- **docker-compose.yml** đặt ở gốc mỗi POC; cấu hình qua biến môi trường (`PORT`...).
- Version image pin cụ thể tại thời điểm implement (theo chính sách version ở Decision 7).

Kubernetes vẫn ngoài phạm vi cho tới POC-007.

---

# 11. Giới hạn kiến trúc

Kiến trúc này chỉ phù hợp để học.

Không phù hợp Production.

Các hạn chế bao gồm:

- Chỉ có một Server.
- Chỉ có một Process.
- Không Scale Out.
- Không Retry.
- Không Replay.
- Không Persistence.
- Không Routing.
- Không Fan-out.
- Không Fault Tolerance.

---

# 12. Kiến trúc sẽ thay đổi như thế nào?

Trong các POC tiếp theo, kiến trúc sẽ mở rộng dần.

## POC-002

Thêm:

- Fan-out Engine

---

## POC-003

Thêm:

- Push Strategy
- Pull Strategy

---

## POC-004

Thêm:

- Connection Registry
- Presence Service
- Connection Routing

---

## POC-005

Thêm:

- Replay Buffer
- Retry Handler

---

## POC-006

Thêm:

- Delivery Queue
- Backpressure Controller

---

## POC-007

Hoàn thiện kiến trúc Production:

- Message Broker
- Redis Pub/Sub
- Distributed WebSocket Gateway
- Monitoring
- Metrics
- Health Check
- Failure Recovery
- Horizontal Scaling

---

# 13. Kết luận

Kiến trúc của POC-001 được thiết kế theo nguyên tắc:

> **Đơn giản nhất nhưng vẫn phản ánh đúng bản chất của Push-based Notification.**

Chỉ với bốn thành phần:

- Notification API
- Notification Service
- WebSocket Manager
- Client

chúng ta đã có thể xây dựng một hệ thống Push Notification hoạt động theo thời gian thực.

Các thành phần phức tạp như Fan-out, Routing, Message Broker và Reliability sẽ được bổ sung dần ở các POC tiếp theo để tránh làm tăng độ phức tạp quá sớm.
