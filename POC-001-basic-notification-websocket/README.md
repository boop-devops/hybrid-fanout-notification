# POC-001: Thông Báo Cơ Bản qua WebSocket

## Mục Tiêu

Thiết lập nền tảng cho một hệ thống thông báo real-time sử dụng WebSocket.

POC này tập trung vào:
- Kết nối WebSocket cơ bản giữa Client và Server
- Mô hình Publish-Subscribe đơn giản
- Gửi thông báo từ Server đến Client đang Online

## Phạm Vi POC

### Những gì bao gồm

✓ Thiết lập WebSocket Server  
✓ Client kết nối WebSocket  
✓ Mô hình Publisher-Subscriber cơ bản  
✓ Gửi thông báo real-time  
✓ Quản lý kết nối Client  

### Những gì KHÔNG bao gồm

✗ Fan-out (đưa tới nhiều người cùng lúc)  
✗ Replay/Recovery  
✗ Persistence  
✗ Routing phức tạp  
✗ Backpressure Handling  

## Kiến Trúc Cơ Bản

```
┌─────────┐
│ Client  │ (WebSocket)
└────┬────┘
     │
     ▼
┌─────────────────┐
│ WebSocket Server│
└────┬────────────┘
     │
     ▼
┌──────────────────────┐
│ Notification Service │
└──────────────────────┘
```

## Quy Trình Hoạt Động

```
1. Client mở WebSocket connection
   ↓
2. Server ghi nhận Client Online
   ↓
3. Khi có Notification
   ↓
4. Server gửi qua WebSocket
   ↓
5. Client nhận và hiển thị
```

## Cách Chạy

Yêu cầu duy nhất: Docker (NFR-006).

```bash
docker compose up --build
```

- Client demo: mở <http://localhost:8080>
- Tạo Notification (mô phỏng Producer):

```bash
curl -X POST http://localhost:8080/notifications \
  -H 'Content-Type: application/json' \
  -d '{"message":"Có bài viết mới"}'
```

Kiểm thử (cần Go — tự tải toolchain 1.26.4 nếu máy có Go ≥1.21):

```bash
go test ./...        # unit + integration (in-process, TC-001→TC-006)
./scripts/e2e.sh     # E2E trên server đang chạy (Docker) — Task 7.3
```

## Tài Liệu

Các tài liệu chi tiết được lưu trong thư mục `docs/`:

| File | Mô Tả |
|------|-------|
| [01-discovery.md](./docs/01-discovery.md) | Khám phá và phân tích bài toán |
| [02-requirements.md](./docs/02-requirements.md) | Yêu cầu chức năng và phi chức năng |
| [03-use-cases.md](./docs/03-use-cases.md) | Các trường hợp sử dụng chính |
| [04-domain-model.md](./docs/04-domain-model.md) | Mô hình miền và các Entity |
| [05-sequence-diagrams.md](./docs/05-sequence-diagrams.md) | Sơ đồ tuần tự (Sequence Diagrams) |
| [06-architecture.md](./docs/06-architecture.md) | Thiết kế kiến trúc tổng thể |
| [07-api-design.md](./docs/07-api-design.md) | Thiết kế API và Protocol |
| [08-data-model.md](./docs/08-data-model.md) | Cấu trúc dữ liệu |
| [09-implementation-plan.md](./docs/09-implementation-plan.md) | Kế hoạch thực hiện |
| [10-poc-validation.md](./docs/10-poc-validation.md) | Cách kiểm tra và xác thực |
| [11-retrospective.md](./docs/11-retrospective.md) | Đánh giá lại POC |

## Key Concepts

### WebSocket
Protocol hai chiều (bidirectional) cho phép Server và Client liên lạc real-time.

### Publish-Subscribe
Mô hình gửi tin mà không cần biết chi tiết về người nhận.

### Real-time Notification
Thông báo được gửi ngay lập tức khi có sự kiện.

## Kế Tiếp

Sau khi hoàn thành POC-001, các POC tiếp theo sẽ:
- **POC-002**: Xử lý Fan-out khi có hàng triệu Followers
- **POC-003**: Hybrid Push-Pull Strategy
- **POC-004**: Connection Management & Routing
- **POC-005**: Reliability & Replay
- **POC-006**: Backpressure Handling
- **POC-007**: Production-ready System

---

**Trạng Thái**: Đã implement — chờ nghiệm thu `docker compose up` + E2E trên máy dev (TC-007, 10-poc-validation)  
**Ngày Tạo**: 2026-07-06
