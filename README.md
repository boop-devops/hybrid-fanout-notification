# Hệ Thống Thông Báo Hybrid Fanout - Chuỗi POC

Thư mục này chứa một chuỗi Proof of Concepts (POCs) để xây dựng một hệ thống thông báo dựa trên push mạnh mẽ và sẵn sàng cho production.

## Lộ Trình POC

### [POC-001: Thông Báo Cơ Bản qua WebSocket](./POC-001-basic-notification-websocket/)
**Mục Tiêu**: Thiết lập nền tảng với thông báo thực tế dựa trên WebSocket đơn giản
- Thiết lập kết nối WebSocket cơ bản
- Mô hình publish-subscribe đơn giản
- Kết nối client và gửi tin nhắn

### [POC-002: Chiến Lược Fan-out](./POC-002-fan-out-strategy/)
**Mục Tiêu**: Khám phá các mô hình fan-out khác nhau để mở rộng quy mô
- Định tuyến thông báo một-với-nhiều
- Broadcast vs gửi chọn lọc
- Đặc điểm hiệu suất của các chiến lược khác nhau

### [POC-003: Push-on-Write vs Pull-on-Read](./POC-003-push-vs-pull/)
**Mục Tiêu**: So sánh các mô hình thông báo dựa trên push và pull
- Mô hình push: Server chủ động gửi thông báo
- Mô hình pull: Client yêu cầu cập nhật
- Tiếp cận hybrid và đánh đổi lợi nhuận

### [POC-004: Quản Lý Kết Nối & Kiến Trúc Có Trạng Thái](./POC-004-connection-management/)
**Mục Tiêu**: Xây dựng xử lý kết nối mạnh mẽ và quản lý trạng thái
- Quản lý pooling kết nối và vòng đời
- Theo dõi trạng thái phiên client
- Chiến lược tái kết nối và phục hồi

### [POC-005: Độ Tin Cậy & Replay](./POC-005-reliability-replay/)
**Mục Tiêu**: Đảm bảo bảo đảm gửi tin nhắn và khôi phục
- Tính bền vững và lưu trữ tin nhắn
- Cơ chế replay cho các tin nhắn bị mất
- At-least-once và exactly-once semantics

### [POC-006: Xử Lý Backpressure](./POC-006-backpressure-handling/)
**Mục Tiêu**: Xử lý các trường hợp client không theo kịp
- Quản lý hàng đợi và xử lý tràn
- Chiến lược giảm thoái nhẹ nhàng
- Giới hạn tốc độ và điều chỉnh

### [POC-007: Hệ Thống Thông Báo Push Sẵn Sàng Cho Production](./POC-007-production-ready/)
**Mục Tiêu**: Tích hợp học hỏi từ tất cả POCs vào hệ thống production
- Triển khai hoàn chỉnh với tất cả tính năng
- Tối ưu hóa hiệu suất và giám sát
- Cân nhắc triển khai và mở rộng quy mô

---

**Dự Án**: Hệ Thống Thông Báo Hybrid Fanout  
**Được Tạo**: 2026-07-06
