# 09 - Implementation Plan

> **POC:** POC-001 - Notification cơ bản qua WebSocket
>
> **Project:** Push-based Notification System
>
> **Document Version:** 1.0
>
> **Status:** Draft

---

# 1. Giới thiệu

Tài liệu này mô tả kế hoạch triển khai (Implementation Plan) của POC-001.

Mục tiêu của tài liệu không phải là viết mã nguồn, mà là xác định:

- Cần xây dựng những gì.
- Thứ tự triển khai.
- Quan hệ phụ thuộc giữa các thành phần.
- Tiêu chí hoàn thành của từng bước.

Sau khi hoàn thành tài liệu này, việc triển khai source code có thể được thực hiện theo từng bước nhỏ, dễ kiểm thử và dễ mở rộng.

Tech stack đã chốt: **Go 1.26.4 / net/http / gorilla/websocket v1.5.3 (vendored) / client HTML+JS thuần** — luôn dùng bản stable mới nhất tại thời điểm implement (xem 06-architecture, Decision 7 — Accepted).

Đóng gói & chạy bằng **Docker + Docker Compose** cho mọi POC (Decision 8 — Accepted).

---

# 2. Mục tiêu triển khai

Sau khi hoàn thành POC-001, hệ thống phải cho phép:

- Client kết nối WebSocket.
- Server duy trì kết nối.
- Notification được tạo thông qua REST API.
- Notification được Push tới Client theo thời gian thực.
- Client hiển thị Notification ngay khi nhận được.

---

# 3. Phạm vi triển khai

## Bao gồm

- WebSocket Server
- REST API (kèm GET /health)
- Notification Service
- In-memory Connection Management
- Client Demo
- Dockerfile (multi-stage) + docker-compose.yml
- Manual Testing
- E2E Test Script tự động (tái sử dụng cho các POC sau)

---

## Không bao gồm

- Database
- Authentication
- Authorization
- Fan-out
- Retry
- Replay
- Redis
- Kafka
- RabbitMQ
- Queue
- Monitoring
- Logging Framework
- Kubernetes

---

# 4. Kiến trúc triển khai

```text
                +----------------------+
                |      REST API        |
                +----------+-----------+
                           |
                           ▼
                +----------------------+
                | Notification Service |
                +----------+-----------+
                           |
                           ▼
                +----------------------+
                |  WebSocket Manager   |
                +----------+-----------+
                           |
                           ▼
                +----------------------+
                | Active Connections   |
                +----------+-----------+
                           |
                     WebSocket
                           |
                           ▼
                      Demo Client
```

---

# 5. Work Breakdown Structure (WBS)

## Phase 1 - Khởi tạo dự án

### Task 1.1

Khởi tạo Project.

**Deliverable**

- Source code khởi tạo.
- Có thể chạy được.

---

### Task 1.2

Cấu hình môi trường phát triển.

**Deliverable**

- Build thành công.
- Chạy thành công.

---

## Phase 2 - WebSocket

### Task 2.1

Khởi tạo WebSocket Server.

**Deliverable**

- WebSocket Endpoint hoạt động.

---

### Task 2.2

Cho phép Client kết nối.

**Deliverable**

- Client kết nối thành công.

---

### Task 2.3

Quản lý Active Connections.

**Deliverable**

- Server lưu được Connection trong Memory.

---

## Phase 3 - Notification

### Task 3.1

Xây dựng Notification Model.

**Deliverable**

- Notification Object.

---

### Task 3.2

Xây dựng Notification Service.

**Deliverable**

- Có thể tạo Notification.

---

### Task 3.3

Push Notification.

**Deliverable**

- Notification được gửi qua WebSocket.

---

## Phase 4 - REST API

### Task 4.1

Tạo API:

```
POST /notifications
```

---

### Task 4.2

Validate Request.

---

### Task 4.3

Gọi Notification Service.

---

### Task 4.4

Tạo API:

```
GET /health
```

**Deliverable**

- Liveness endpoint trả 200.

---

## Phase 5 - Client

### Task 5.1

Kết nối WebSocket.

---

### Task 5.2

Nhận Notification.

---

### Task 5.3

Hiển thị Notification.

---

## Phase 6 - Kiểm thử

### Task 6.1

Kiểm tra WebSocket Connection.

---

### Task 6.2

Kiểm tra Push Notification.

---

### Task 6.3

Kiểm tra nhiều Notification liên tiếp.

---

### Task 6.4

Viết E2E Test Script tự động: khởi động server → connect WebSocket client → `POST /notifications` → assert client nhận đúng Envelope `{type: "notification", data}`.

**Deliverable**

- Script chạy lại được (`scripts/e2e.sh` hoặc tương đương) — tài sản regression cho các POC sau.

---

## Phase 7 - Docker hóa

### Task 7.1

Viết Dockerfile multi-stage (build với `golang:1.26.4-alpine` → runtime `alpine:3.24.1`, binary static, vendor mode).

**Deliverable**

- `docker build` thành công, container chạy được.

---

### Task 7.2

Viết docker-compose.yml: service notification-server, healthcheck dùng `GET /health`, `PORT` qua biến môi trường.

**Deliverable**

- `docker compose up` khởi động toàn hệ thống.

---

### Task 7.3

Chạy lại E2E Test Script với server chạy trong Docker.

**Deliverable**

- E2E pass trên môi trường Compose.

---

# 6. Thứ tự triển khai

```text
Khởi tạo Project

↓

WebSocket Server

↓

Client Connection

↓

Notification Model

↓

Notification Service

↓

REST API

↓

Push Notification

↓

Demo Client

↓

Docker + Compose

↓

Testing
```

Thứ tự này giúp luôn có một hệ thống chạy được sau mỗi bước.

---

# 7. Cấu trúc thư mục đề xuất

> Cấu trúc Go cụ thể (theo Decision 7), ánh xạ trực tiếp các tầng trong 04-domain-model mục 9: **domain / application / infrastructure**.

```text
POC-001-basic-notification-websocket/

├── docs/                          # 11 tài liệu thiết kế
│
├── cmd/
│   └── server/                    # main.go — composition root, wiring các tầng
│
├── internal/
│   ├── domain/                    # Tầng Domain: Notification entity + factory (invariant)
│   ├── application/               # Tầng Application: NotificationService
│   ├── infrastructure/
│   │   ├── httpapi/               # REST: POST /notifications, GET /health, serve client demo
│   │   └── websocket/             # WebSocket Server + Manager (Active Connections, broadcast)
│   └── config/                    # Đọc cấu hình từ env (PORT)
│
├── client/                        # Demo client HTML+JS thuần (được serve bởi chính server)
│
├── tests/                         # Integration tests (httptest)
│
├── scripts/                       # e2e.sh
│
├── go.mod                         # Go 1.26.4, gorilla/websocket v1.5.3
│
├── vendor/                        # Dependency vendored — build hermetic
│
├── Dockerfile                     # Multi-stage: golang:1.26.4-alpine → alpine:3.24.1
│
├── docker-compose.yml             # 1 lệnh: docker compose up (NFR-006)
│
├── .dockerignore
│
└── README.md
```

---

# 8. Milestones

## Milestone 1

Hoàn thành WebSocket Server.

Tiêu chí:

- Client kết nối được.

---

## Milestone 2

Hoàn thành Notification Service.

Tiêu chí:

- Notification được tạo.

---

## Milestone 3

Hoàn thành Push Notification.

Tiêu chí:

- Notification đến Client.

---

## Milestone 4

Hoàn thành Client Demo.

Tiêu chí:

- Notification hiển thị trên giao diện.

---

## Milestone 5

Hoàn thành toàn bộ POC.

---

# 9. Kiểm thử sau từng giai đoạn

| Giai đoạn | Kiểm thử |
|-----------|----------|
| WebSocket | Client kết nối thành công |
| Notification | Notification được tạo |
| Push | Client nhận Notification |
| API | HTTP Request hoạt động |
| Client | Notification hiển thị đúng |
| Docker | `docker compose up` khởi động, healthcheck healthy, E2E pass |

Không chuyển sang bước tiếp theo nếu bước hiện tại chưa đạt yêu cầu.

---

# 10. Rủi ro

| Rủi ro | Ảnh hưởng | Cách xử lý |
|---------|-----------|------------|
| WebSocket không kết nối được | Không thể tiếp tục | Kiểm tra Endpoint và Handshake |
| Push thất bại | Client không nhận dữ liệu | Kiểm tra Connection còn mở |
| Payload sai định dạng | Client không parse được | Chuẩn hóa JSON Contract |
| Client mất kết nối | Không nhận Notification | Ngoài phạm vi POC |

---

# 11. Tiêu chí hoàn thành

POC được xem là hoàn thành khi đáp ứng đầy đủ các điều kiện sau:

- Có WebSocket Server hoạt động.
- Có REST API tạo Notification.
- Client kết nối WebSocket thành công.
- Server Push Notification thành công.
- Client nhận Notification ngay lập tức.
- Không cần Refresh.
- Không sử dụng Polling.

---

# 12. Kết quả mong đợi

Sau khi hoàn thành POC-001, chúng ta sẽ có:

- Một hệ thống Push Notification cơ bản hoạt động end-to-end.
- Hiểu rõ cơ chế hoạt động của WebSocket.
- Hiểu cách Server chủ động gửi dữ liệu tới Client.
- Một nền tảng để mở rộng sang các bài toán phức tạp hơn.

---

# 13. Chuẩn bị cho POC tiếp theo

POC-001 chỉ chứng minh khả năng Push Notification cho một hoặc một vài Client.

Khi số lượng người nhận tăng lên hàng nghìn hoặc hàng triệu, kiến trúc hiện tại sẽ không còn phù hợp.

POC tiếp theo sẽ giải quyết bài toán:

> **Làm thế nào để gửi một Notification tới rất nhiều người dùng mà không làm quá tải hệ thống?**

Đó là phạm vi của:

> **POC-002 – Fan-out Strategy**
