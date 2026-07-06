# POC-002: Chiến Lược Fan-out

## Mục Tiêu

Từ **broadcast** (POC-001) sang **selective fan-out**: một Post của Author sinh Notification cho **đúng tập Follower đang Online**, với hai chiến lược thực thi so sánh được bằng số đo.

POC này trả lời: *"Push như thế nào để hệ thống vẫn ổn định khi một người có rất nhiều Follower?"*

## Phạm Vi

### Bao gồm

✓ WebSocket kèm định danh (`/ws?userId=`), multi-device  
✓ Social Graph mô phỏng (seed 100k follower)  
✓ Notification per-recipient (`recipientId`, `postId`)  
✓ FanoutPolicy (Domain Service) tách khỏi FanoutExecutor  
✓ Hai strategy: `direct` (sync) vs `queued` (worker pool + bounded queue) — đổi qua env  
✓ `/stats` + benchmark so sánh ở 10 / 1.000 / 100.000 followers  

### KHÔNG bao gồm

✗ Pull-on-Read, hybrid theo ngưỡng (POC-003)  
✗ Connection Registry đa node, Presence (POC-004)  
✗ Persistence, Replay, giao cho user Offline (POC-005)  
✗ Backpressure policy khi queue đầy (POC-006 — chỉ ghi nhận hành vi)  
✗ Authentication (`userId` tự khai báo)  

## Kiến Trúc

```
POST /posts ──► PostService ──► SocialGraph.Followers(author)   [context mô phỏng]
                     │
                     ▼
              FanoutPolicy (domain: ai nhận gì)
                     │
                     ▼
              FanoutExecutor (env: direct | queued)
                     │                    └─ queue ──► workers (batch)
                     ▼
              Connection Index (userId → conns) ──► WebSocket ──► Follower Online
```

## Cách Chạy

```bash
docker compose up --build                          # strategy mặc định: queued
FANOUT_STRATEGY=direct docker compose up --build   # đổi strategy, không rebuild code
```

Demo nhanh (mở <http://localhost:8080> ở 2–3 tab với userId khác nhau, hoặc curl):

```bash
# seed: b, c follow celeb-01 (+100k follower giả)
curl -X POST http://localhost:8080/admin/seed \
  -H 'Content-Type: application/json' \
  -d '{"authorId":"celeb-01","followers":100000,"followerIds":["b","c"]}'

# đăng post → fan-out
curl -X POST http://localhost:8080/posts \
  -H 'Content-Type: application/json' \
  -d '{"authorId":"celeb-01","content":"Hôm nay trời đẹp"}'

curl http://localhost:8080/stats
```

Kiểm thử:

```bash
go test ./...            # unit + integration (chạy kịch bản với CẢ 2 strategy)
./scripts/e2e.sh         # E2E trên server Docker (chạy cho từng strategy)
./scripts/benchmark.sh   # bảng số direct vs queued → điền 10-poc-validation mục 4
```

## Tài Liệu

| File | Mô Tả |
|------|-------|
| [01-discovery.md](./docs/01-discovery.md) | Vì sao fan-out khó; câu hỏi phải trả lời |
| [02-requirements.md](./docs/02-requirements.md) | FR/NFR, out of scope |
| [03-use-cases.md](./docs/03-use-cases.md) | 6 use case (seed, post, fan-out, nhận, stats) |
| [04-domain-model.md](./docs/04-domain-model.md) | Post, recipientId, FanoutPolicy, 2 bounded context |
| [05-sequence-diagrams.md](./docs/05-sequence-diagrams.md) | Direct vs queued vs selective |
| [06-architecture.md](./docs/06-architecture.md) | Decision 9–13, cấu hình |
| [07-api-design.md](./docs/07-api-design.md) | /posts, /admin/seed, /stats, Envelope mở rộng |
| [08-data-model.md](./docs/08-data-model.md) | Ownership, queue, ước lượng memory |
| [09-implementation-plan.md](./docs/09-implementation-plan.md) | 8 phase, copy từ POC-001 |
| [10-poc-validation.md](./docs/10-poc-validation.md) | 12 TC + bảng benchmark |
| [11-retrospective.md](./docs/11-retrospective.md) | Template — điền sau nghiệm thu |

## Key Concepts

- **Fan-out**: 1 event → N notification. Chi phí tỉ lệ theo N.
- **Selective Delivery**: đúng follower, khác broadcast.
- **FanoutPolicy vs FanoutExecutor**: nghiệp vụ (domain) tách khỏi cách thực thi (application) — direct/queued chỉ là cấu hình.
- **Connection Index**: map userId → connections trong một tiến trình (chưa phải Connection Registry của POC-004).

## Kế Tiếp

**POC-003**: số đo của POC này (ngưỡng N làm direct sụp, giới hạn của queued) là input để thiết kế **hybrid Push-on-Write / Pull-on-Read**.

---

**Trạng Thái**: Đã implement — chờ nghiệm thu trên máy dev (`go test ./...`, `docker compose up`, e2e + benchmark → điền số vào 10-poc-validation)  
**Ngày Tạo**: 2026-07-06
